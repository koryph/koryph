// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// The documentation is read where it lives in the repository; each folder is a section of the site.
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { posix, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import { glob } from 'astro/loaders';
import { slug } from 'github-slugger';

const root = fileURLToPath(new URL('..', import.meta.url));
const repository = 'https://github.com/koryph/koryph/blob/main/';
const sections = {
  'docs/user/': 'user',
  'docs/dev/': 'dev',
  'assets/docs/': 'workflow',
  'assets/roles/': 'workflow/roles',
  'assets/AGENTS.md': 'workflow/agents',
};

// route gives the site path of a repository file, or undefined when the site does not hold it.
// A folder's README.md is that folder's index page.
export function route(file) {
  const key = Object.keys(sections).find((k) => file === k || (k.endsWith('/') && file.startsWith(k)));
  if (key === undefined || !file.endsWith('.md')) return undefined;
  const name = file.slice(key.length).replace(/(^|\/)README\.md$/, '').replace(/\.md$/, '').toLowerCase();
  return [sections[key], name].filter(Boolean).join('/');
}

// group is a sidebar group of the pages under the given folders and files, so a new page needs no
// change to the site; a folder's index sorts first.
export function group(label, ...keys) {
  const files = keys.flatMap((key) =>
    key.endsWith('/') ? readdirSync(root + key, { recursive: true }).map((name) => key + name) : key,
  );
  return { label, items: files.map(route).filter(Boolean).sort() };
}

// The pages carry no front matter: the title is the first heading, and the slug is set so the link
// validator files each page's headings under its route.
export const pages = glob({
  base: root,
  pattern: Object.keys(sections).map((key) => (key.endsWith('/') ? key + '**/*.md' : key)),
  generateId({ entry, data }) {
    const id = route(entry);
    data.title ??= readFileSync(root + entry, 'utf8').match(/^# (.+)$/m)[1];
    data.slug = id;
    return id;
  },
});

// rewrite points a relative link of the page file at the page on the site, which the link validator
// checks, or else at the repository, where the file or folder must exist.
function rewrite(file, url) {
  if (/^([a-z]+:|#|\/)/i.test(url)) return url;
  const [path, hash] = url.split('#');
  let target = posix.join(posix.dirname(file), path);
  if (existsSync(root + target + '/README.md')) target = posix.join(target, 'README.md');
  const page = route(target);
  if (page === undefined && !existsSync(root + target)) throw new Error(`${file} links to missing ${url}`);
  const address = page === undefined ? repository + target : `/${page}/`;
  return hash === undefined ? address : `${address}#${hash}`;
}

// pagesPlugin replaces the first heading, which the page header shows as the title, with an anchor
// that keeps links to it working, and rewrites each link and link definition.
export function pagesPlugin({ fileURL }) {
  const file = fileURL && relative(root, fileURLToPath(fileURL));
  if (!file || route(file) === undefined) return;
  let titled = false;
  const link = (node, ctx) => ctx.setProperty(node, 'url', rewrite(file, node.url));
  return {
    name: 'koryph-pages',
    heading(node, ctx) {
      if (node.depth === 1 && !titled) {
        titled = true;
        ctx.replaceNode(node, { type: 'html', value: `<span id="${slug(ctx.data.astro.frontmatter.title)}"></span>` });
      }
    },
    link,
    definition: link,
  };
}
