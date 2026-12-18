// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

package roles

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/koryph/koryph/internal/git"
	"github.com/koryph/koryph/internal/settings"
)

// source is an entry of a guide's versions:: its name, the base name of the file that declares it, and the fields
// of that file that do, each a path of keys joined by dots.
type source struct {
	Name, File string
	Fields     []string
}

// versionPage is a version page's installed path and the majors its versions: lists.
type versionPage struct {
	path  string
	lists []listed
}

// listed is one entry of a version page's versions:, such as svelte 5.
type listed struct {
	source string
	major  int
}

// versionText is a version in npm's grammar, alone or after ^, ~ or =, each of which stays within its major: an
// optional v, the major, then optionally a minor and a patch, each digits or a wildcard, and after a patch a
// pre-release and build metadata. It captures the major.
var versionText = regexp.MustCompile(`^[~^=]?v?(\d+)(?:\.(?:\d+|[xX*])(?:\.(?:\d+|[xX*])` +
	`(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?)?)?$`)

// declaredMajors is the major of each of value's alternatives, which || separates. It is false where one is not a
// version of one major, as versionText reads it: a range such as >=4 can span majors.
func declaredMajors(value string) ([]int, bool) {
	var majors []int
	for _, alternative := range strings.Split(value, "||") {
		m := versionText.FindStringSubmatch(strings.TrimSpace(alternative))
		if m == nil {
			return nil, false
		}
		major, err := strconv.Atoi(m[1])
		if err != nil {
			// The major is too large for an int.
			return nil, false
		}
		majors = append(majors, major)
	}
	return majors, true
}

// declaration is what file, read on main, declares for src: holds is false where it holds none of src's fields.
// unusable holds a warning for each field whose value declaredMajors cannot read, or one for a file that does not
// parse in the format its name gives, which counts as holding a field; then it declares no major and the search for
// src stops at it. guide names the guide in the warnings.
func declaration(
	r *git.Repo,
	file, guide string,
	src source,
) (majors []int, holds bool, unusable []string, err error) {
	text, _, err := r.OnMain(file)
	if err != nil {
		return nil, false, nil, err
	}
	var doc map[string]any
	format, parsed := "JSON", error(nil)
	if path.Ext(file) == ".toml" {
		format, parsed = "TOML", toml.Unmarshal([]byte(text), &doc)
	} else {
		parsed = json.Unmarshal([]byte(text), &doc)
	}
	if parsed != nil {
		return nil, true, []string{file + " does not parse as " + format + ", so the " + guide +
			" guide reads no version from it"}, nil
	}
	for _, field := range src.Fields {
		// A field present with any value, null included, holds it.
		value, present := any(doc), true
		for _, key := range strings.Split(field, ".") {
			table, _ := value.(map[string]any)
			if value, present = table[key]; !present {
				break
			}
		}
		if !present {
			continue
		}
		holds = true
		text, isText := value.(string)
		found, ok := declaredMajors(text)
		if !isText || !ok {
			if !isText {
				b, _ := json.Marshal(value)
				text = string(b)
			}
			unusable = append(unusable, fmt.Sprintf("%s gives %s as %q, which the %s guide cannot read as versions "+
				"of one major each; no page of %s applies", file, field, text, guide, src.Name))
		}
		majors = append(majors, found...)
	}
	if unusable != nil {
		return nil, true, unusable, nil
	}
	slices.Sort(majors)
	return slices.Compact(majors), holds, nil, nil
}

// applies is the page of g that applies to the major of src: the one that lists it, exact; else the one that lists
// src's nearest older major; else none.
func applies(g Guide, src string, major int) (page string, exact bool) {
	nearest := -1
	for _, p := range g.pages {
		for _, l := range p.lists {
			switch {
			case l.source != src || l.major > major:
			case l.major == major:
				return p.path, true
			case l.major > nearest:
				page, nearest = p.path, l.major
			}
		}
	}
	return page, false
}

// startDirs are the directories from which the files: entry's search for declaring files starts (F26): an entry
// without a wildcard, its own directory where g covers it; one with a wildcard, the directory of each file in
// tracked that it matches and g covers, or, where it matches no tracked file and g covers it read as a path, its
// literal prefix: the segments before the first one that holds a wildcard, . for none.
func startDirs(g Guide, entry string, tracked []string) []string {
	if !strings.ContainsAny(entry, "*?") {
		if settings.Matches(entry, g.covers) {
			return []string{path.Dir(entry)}
		}
		return nil
	}
	var dirs []string
	matched := false
	for _, f := range tracked {
		if settings.Matches(f, []string{entry}) {
			matched = true
			if settings.Matches(f, g.covers) {
				dirs = append(dirs, path.Dir(f))
			}
		}
	}
	if matched || !settings.Matches(entry, g.covers) {
		return dirs
	}
	segments := strings.Split(entry, "/")
	wild := slices.IndexFunc(segments, func(s string) bool { return strings.ContainsAny(s, "*?") })
	return []string{cmp.Or(strings.Join(segments[:wild], "/"), ".")}
}

// planVersions are the installed paths of g's version pages that apply to the plan's files, each once, by the place
// of their source in g's versions:, then by major. For each start directory and source the search goes up to the top
// of the checkout and ends at the first file of the source's name, tracked in tracked, that holds one of its fields
// or does not parse: a usable one declares its majors, an unusable one none.
func planVersions(r *git.Repo, g Guide, files, tracked []string) ([]string, error) {
	onMain := map[string]bool{}
	for _, f := range tracked {
		onMain[f] = true
	}
	// Each file's declaration for a source is read once; an unusable one declares no major.
	type found struct {
		majors []int
		holds  bool
	}
	read := map[[2]string]found{}
	declared := make([][]int, len(g.sources))
	for _, entry := range files {
		for _, dir := range startDirs(g, entry, tracked) {
			for i, src := range g.sources {
				for d := dir; ; d = path.Dir(d) {
					file := path.Join(d, src.File)
					if onMain[file] {
						key := [2]string{file, src.Name}
						f, seen := read[key]
						if !seen {
							majors, holds, _, err := declaration(r, file, g.Name, src)
							if err != nil {
								return nil, err
							}
							f = found{majors, holds}
							read[key] = f
						}
						if f.holds {
							declared[i] = append(declared[i], f.majors...)
							break
						}
					}
					if d == "." {
						break
					}
				}
			}
		}
	}
	var pages []string
	for i, src := range g.sources {
		slices.Sort(declared[i])
		for _, major := range slices.Compact(declared[i]) {
			if page, _ := applies(g, src.Name, major); page != "" && !slices.Contains(pages, page) {
				pages = append(pages, page)
			}
		}
	}
	return pages, nil
}

// VersionGaps are doctor's warnings on the version pages of each installed guide that off does not name (F16): for
// each file tracked on main that a source of the guide names, each field it cannot read, once a file that does not
// parse, and each run of declared majors that no page lists and to which the same page, or none, applies.
func VersionGaps(r *git.Repo, assets fs.FS, off []string) ([]string, error) {
	tracked, err := trackedOnMain(r)
	if err != nil {
		return nil, err
	}
	installed, err := InstalledGuides(assets)
	if err != nil {
		return nil, err
	}
	var gaps []string
	for _, g := range installed {
		if slices.Contains(off, g.Name) || g.pages == nil {
			continue
		}
		for _, src := range g.sources {
			for _, file := range tracked {
				if path.Base(file) != src.File {
					continue
				}
				majors, _, unusable, err := declaration(r, file, g.Name, src)
				if err != nil {
					return nil, err
				}
				for _, w := range unusable {
					// A file that does not parse is one warning for the guide, whichever of its sources name it.
					if !slices.Contains(gaps, w) {
						gaps = append(gaps, w)
					}
				}
				gaps = append(gaps, majorGaps(g, file, src.Name, majors)...)
			}
		}
	}
	return gaps, nil
}

// majorGaps are the warnings for the majors file declares for src that no page of g lists, one for each run of
// consecutive such majors to which the same page, or none, applies.
func majorGaps(g Guide, file, src string, majors []int) []string {
	var gaps []string
	for i := 0; i < len(majors); {
		page, exact := applies(g, src, majors[i])
		j := i + 1
		for ; !exact && j < len(majors) && majors[j] == majors[j-1]+1; j++ {
			if next, nextExact := applies(g, src, majors[j]); next != page || nextExact {
				break
			}
		}
		if !exact {
			declares := fmt.Sprintf("major %d", majors[i])
			if j-i > 1 {
				declares = fmt.Sprintf("majors %d to %d", majors[i], majors[j-1])
			}
			instead := "; no page applies"
			if page != "" {
				instead = "; " + page + " applies in its place"
			}
			gaps = append(gaps, file+" declares "+src+" "+declares+", which no page of the "+g.Name+" guide lists"+instead)
		}
		i = j
	}
	return gaps
}
