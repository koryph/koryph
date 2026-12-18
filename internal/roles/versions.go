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

// version is a version in npm's order; pre holds its pre-release identifiers, none for a release.
type version struct {
	major, minor, patch int
	pre                 []string
}

// compare orders a and b as npm does: by major, minor and patch, a pre-release below its release, and two
// pre-releases of one version identifier by identifier, a shorter list below a longer one it begins.
func compare(a, b version) int {
	if c := cmp.Or(cmp.Compare(a.major, b.major), cmp.Compare(a.minor, b.minor), cmp.Compare(a.patch, b.patch)); c != 0 {
		return c
	}
	if len(a.pre) == 0 || len(b.pre) == 0 {
		// A release, with no pre-release, sorts above every pre-release of its version.
		return cmp.Compare(len(b.pre), len(a.pre))
	}
	for i := range min(len(a.pre), len(b.pre)) {
		if c := compareIdentifier(a.pre[i], b.pre[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a.pre), len(b.pre))
}

// compareIdentifier orders two pre-release identifiers: numeric ones as numbers and below alphanumeric ones,
// alphanumeric ones in ASCII order.
func compareIdentifier(a, b string) int {
	numeric := func(s string) bool { return strings.Trim(s, "0123456789") == "" }
	switch {
	case numeric(a) && numeric(b):
		return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
	case numeric(a):
		return -1
	case numeric(b):
		return 1
	}
	return strings.Compare(a, b)
}

// versionText is a version in npm's grammar: an optional v, a major, then optionally a minor and a patch, each
// digits or a wildcard, and after a patch a pre-release and build metadata.
var versionText = regexp.MustCompile(`^v?(\d+)(?:\.(\d+|[xX*])(?:\.(\d+|[xX*])` +
	`(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?)?)?$`)

// parseVersion reads text as a version; parts is the count of its leading parts given as digits, the major, minor
// and patch, fewer than 3 for a partial version such as 5 or 5.x, whose other parts are 0.
func parseVersion(text string) (v version, parts int, ok bool) {
	m := versionText.FindStringSubmatch(text)
	if m == nil {
		return version{}, 0, false
	}
	for i, part := range []*int{&v.major, &v.minor, &v.patch} {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			// A wildcard or a missing part ends the parts given; a major too large to read reads as none.
			break
		}
		*part, parts = n, parts+1
	}
	if parts == 3 && m[4] != "" {
		v.pre = strings.Split(m[4], ".")
	}
	return v, parts, parts > 0
}

// raised is v with its part i, 0 the major to 2 the patch, one higher, the parts after it 0 and no pre-release.
func raised(v version, i int) version {
	parts := [3]int{v.major, v.minor, v.patch}
	parts[i]++
	for j := i + 1; j < 3; j++ {
		parts[j] = 0
	}
	return version{major: parts[0], minor: parts[1], patch: parts[2]}
}

// lowestOf is the lowest pre-release of v's version, as npm writes an upper bound that leaves out the next
// version's pre-releases: 6.0.0-0 for 6.0.0.
func lowestOf(v version) version {
	return version{major: v.major, minor: v.minor, patch: v.patch, pre: []string{"0"}}
}

// above is the lowest version above the full version v: the next patch's lowest pre-release for a release, and v
// with .0 appended to its pre-release for a pre-release.
func above(v version) version {
	if len(v.pre) == 0 {
		return lowestOf(raised(v, 2))
	}
	return version{major: v.major, minor: v.minor, patch: v.patch, pre: append(slices.Clone(v.pre), "0")}
}

// spanEnd is the exclusive upper bound of the span a version names: past v itself for a full version, past the
// last part given for a partial one, so 5 and 5.x end at 6.0.0-0 and 5.1 at 5.2.0-0.
func spanEnd(v version, parts int) version {
	if parts == 3 {
		return above(v)
	}
	return lowestOf(raised(v, parts-1))
}

// operator is a comparator's operator, longest first.
var operator = regexp.MustCompile(`^(<=|>=|<|>|=|\^|~)?`)

// bounds is the versions one set of a range admits: from lo, inclusive, to hi, exclusive, where hasHi; pre is each
// version its comparators name with a pre-release. ok is false for text outside npm's grammar.
func bounds(set string) (lo, hi version, hasHi bool, pre []version, ok bool) {
	bottom := lowestOf(version{})
	lo = bottom
	// within narrows the bounds to those of one comparator.
	within := func(l version, h *version) {
		if compare(l, lo) > 0 {
			lo = l
		}
		if h != nil && (!hasHi || compare(*h, hi) < 0) {
			hi, hasHi = *h, true
		}
	}
	fields := strings.Fields(set)
	if len(fields) == 3 && fields[1] == "-" {
		// A hyphen range includes its full upper version, or all the span of a partial one.
		from, _, okFrom := parseVersion(fields[0])
		to, toParts, okTo := parseVersion(fields[2])
		if !okFrom || !okTo {
			return lo, hi, false, nil, false
		}
		end := spanEnd(to, toParts)
		within(from, &end)
		for _, v := range []version{from, to} {
			if len(v.pre) > 0 {
				pre = append(pre, v)
			}
		}
		return lo, hi, hasHi, pre, true
	}
	if len(fields) == 0 {
		return lo, hi, false, nil, false
	}
	for _, f := range fields {
		op := operator.FindString(f)
		v, parts, ok := parseVersion(strings.TrimPrefix(f, op))
		if !ok {
			return lo, hi, false, nil, false
		}
		if len(v.pre) > 0 {
			pre = append(pre, v)
		}
		end := spanEnd(v, parts)
		switch op {
		case "", "=":
			within(v, &end)
		case ">=":
			within(v, nil)
		case ">":
			// Above a partial version is above all its span: >5 is >=6.0.0.
			if parts < 3 {
				within(raised(v, parts-1), nil)
			} else {
				within(above(v), nil)
			}
		case "<":
			// Below a partial version is below all its span's pre-releases too: <5 is <5.0.0-0.
			h := v
			if parts < 3 {
				h = lowestOf(v)
			}
			within(bottom, &h)
		case "<=":
			within(bottom, &end)
		case "~":
			// Up to the next minor, or the next major for a version with no minor.
			h := lowestOf(raised(v, min(parts-1, 1)))
			within(v, &h)
		case "^":
			// Up to the next of the first part that is not 0, or of the last part given when all are 0.
			i := slices.IndexFunc([]int{v.major, v.minor, v.patch}[:parts], func(n int) bool { return n != 0 })
			if i < 0 {
				i = parts - 1
			}
			h := lowestOf(raised(v, i))
			within(v, &h)
		}
	}
	return lo, hi, hasHi, pre, true
}

// admitted is the sorted majors value admits, read as an npm range of sets joined by ||: a set admits each major one
// of whose release versions lies in it, and the major of each version its comparators name with a pre-release where a
// pre-release of that version lies in it. An open upper end runs up to the cap, and every major above max(newest,
// the lowest admitted) is dropped. It is false for a value outside the grammar, with no digit major, or admitting no
// version.
func admitted(value string, newest int) ([]int, bool) {
	// span is the majors from first to last, or from first up without end where open.
	type span struct {
		first, last int
		open        bool
	}
	var spans []span
	for _, set := range strings.Split(value, "||") {
		lo, hi, hasHi, pre, ok := bounds(set)
		if !ok {
			return nil, false
		}
		in := func(v version) bool { return compare(lo, v) <= 0 && (!hasHi || compare(v, hi) < 0) }
		// The lowest release at or above lo is lo's own version, so its major is the first a set's releases admit.
		if first := (version{major: lo.major, minor: lo.minor, patch: lo.patch}); in(first) {
			last := hi.major
			if hi.minor == 0 && hi.patch == 0 {
				// hi is at or below its major's first release, so no release of that major is below it.
				last--
			}
			spans = append(spans, span{first.major, last, !hasHi})
		}
		for _, p := range pre {
			// npm admits a pre-release only of a version a comparator names with one: the lowest such pre-release in
			// the set is the version's first pre-release, or lo where lo is a higher one.
			lowest := lowestOf(p)
			if compare(lo, lowest) > 0 {
				lowest = lo
			}
			if len(lowest.pre) > 0 && lowest.major == p.major && lowest.minor == p.minor && lowest.patch == p.patch &&
				in(lowest) {
				spans = append(spans, span{p.major, p.major, false})
			}
		}
	}
	if spans == nil {
		return nil, false
	}
	lowest := slices.MinFunc(spans, func(a, b span) int { return cmp.Compare(a.first, b.first) }).first
	limit := max(newest, lowest)
	var majors []int
	for _, s := range spans {
		last := s.last
		if s.open || last > limit {
			last = limit
		}
		for m := s.first; m <= last; m++ {
			majors = append(majors, m)
		}
	}
	slices.Sort(majors)
	return slices.Compact(majors), true
}

// declaration is what file, read on main, declares for src, its majors capped by newest: holds is false where it
// holds none of src's fields. unusable holds a warning for each field whose value is no readable range, or one for a
// file that does not parse in the format its name gives, which counts as holding a field; then it declares no major
// and the search for src stops at it. guide names the guide in the warnings.
func declaration(
	r *git.Repo,
	file, guide string,
	src source,
	newest int,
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
		found, ok := admitted(text, newest)
		if !isText || !ok {
			if !isText {
				b, _ := json.Marshal(value)
				text = string(b)
			}
			unusable = append(unusable, fmt.Sprintf("%s gives %s as %q, which the %s guide cannot read as a version range; "+
				"no page of %s applies", file, field, text, guide, src.Name))
		}
		majors = append(majors, found...)
	}
	if unusable != nil {
		return nil, true, unusable, nil
	}
	slices.Sort(majors)
	return slices.Compact(majors), holds, nil, nil
}

// newest is the newest major a page of g lists for the source src, or -1 where none does.
func (g Guide) newest(src string) int {
	n := -1
	for _, p := range g.pages {
		for _, l := range p.lists {
			if l.source == src {
				n = max(n, l.major)
			}
		}
	}
	return n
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
							majors, holds, _, err := declaration(r, file, g.Name, src, g.newest(src.Name))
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
				majors, _, unusable, err := declaration(r, file, g.Name, src, g.newest(src.Name))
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
