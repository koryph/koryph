// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// The documentation is read where it lives in the repository; each folder is a section of the site.
import { readdirSync, readFileSync } from 'node:fs';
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
// A folder's README.md is its section's index page.
export function route(file) {
  if (!file.endsWith('.md')) return undefined;
  const folder = posix.dirname(file) + '/';
  const key = file in sections ? file : folder in sections ? folder : undefined;
  if (key === undefined) return undefined;
  const name = file.slice(key.length).replace(/(README)?\.md$/, '').toLowerCase();
  return [sections[key], name].filter(Boolean).join('/');
}

// group is a sidebar group of the pages in the given folders and files, so a new page needs no change
// to the site; a folder's index sorts first.
export function group(label, ...keys) {
  const files = keys.flatMap((key) => (key.endsWith('/') ? readdirSync(root + key).map((name) => key + name) : key));
  return { label, items: files.map(route).filter(Boolean).sort() };
}

// The pages carry no front matter: the title is the first heading, and the slug is set so the link
// validator files each page's headings under its route.
export const pages = glob({
  base: root,
  pattern: Object.keys(sections).map((key) => (key.endsWith('/') ? key + '*.md' : key)),
  generateId({ entry, data }) {
    const id = route(entry);
    data.title ??= readFileSync(root + entry, 'utf8').match(/^# (.+)$/m)[1];
    data.slug = id;
    return id;
  },
});

// pagesPlugin replaces the first heading, which the page header shows as the title, with an anchor
// that keeps links to it working, and points each relative link at the page on the site or, for a
// file the site does not hold, at the repository.
export function pagesPlugin({ fileURL }) {
  const file = fileURL && relative(root, fileURLToPath(fileURL));
  if (!file || route(file) === undefined) return;
  let titled = false;
  return {
    name: 'koryph-pages',
    heading(node, ctx) {
      if (node.depth === 1 && !titled) {
        titled = true;
        ctx.replaceNode(node, { type: 'html', value: `<span id="${slug(ctx.data.astro.frontmatter.title)}"></span>` });
      }
    },
    link(node, ctx) {
      if (/^([a-z]+:|#|\/)/i.test(node.url)) return;
      const [path, hash] = node.url.split('#');
      const target = posix.join(posix.dirname(file), path);
      const page = route(target);
      const url = page === undefined ? repository + target : `/${page}/`;
      ctx.setProperty(node, 'url', hash === undefined ? url : `${url}#${hash}`);
    },
  };
}
