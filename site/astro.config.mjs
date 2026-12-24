// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

import { satteri } from '@astrojs/markdown-satteri';
import starlight from '@astrojs/starlight';
import { defineConfig } from 'astro/config';
import mermaid from 'astro-mermaid';
import starlightLinksValidator from 'starlight-links-validator';
import { pagesPlugin, sidebar } from './docs.mjs';

export default defineConfig({
  site: 'https://koryph.build',
  markdown: { processor: satteri({ mdastPlugins: [pagesPlugin] }) },
  integrations: [
    // astro-mermaid must come before Starlight, which would otherwise highlight the diagrams as code.
    // A wide diagram keeps its natural size and scrolls sideways (site.css) instead of shrinking.
    mermaid({ mermaidConfig: { flowchart: { useMaxWidth: false } } }),
    starlight({
      title: 'koryph',
      customCss: ['./src/site.css'],
      head: [{ tag: 'script', attrs: { src: '/diagram-overlay.js', type: 'module' } }],
      components: {
        PageSidebar: './src/components/PageSidebar.astro',
        TwoColumnContent: './src/components/TwoColumnContent.astro',
      },
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/koryph/koryph' }],
      markdown: { processedDirs: ['../docs', '../assets'] },
      // Reading order, by who reads a page and when (specs/site.md F1). A new page takes a line here.
      sidebar: sidebar([
        {
          label: 'Using koryph',
          items: ['user', 'user/install', 'user/review', 'user/skills', 'user/orca', 'user/verify'],
        },
        {
          label: 'Reference',
          items: ['user/config', 'user/jobs', 'workflow/compute', 'workflow/credentials', 'user/troubleshooting'],
        },
        {
          label: 'Workflow',
          items: [
            'workflow/agents',
            'workflow/workflow',
            'workflow/specs',
            'workflow/plans',
            'workflow/review',
            'workflow/rebase',
            'workflow/testing',
            'workflow/containers',
            'workflow/test-tiers',
          ],
        },
        {
          label: 'Roles',
          collapsed: true,
          items: [
            'steward',
            'onboarder',
            'designer',
            'planner',
            'supervisor',
            'implementer',
            'reviewer',
            'auditor',
          ].map((role) => 'workflow/roles/' + role),
        },
        {
          label: 'Cockpit hosts',
          collapsed: true,
          items: ['workflow/terminal', 'workflow/rex', 'workflow/orca', 'workflow/orca-steward'],
        },
        {
          label: 'Language and SDK guides',
          collapsed: true,
          items: [
            { label: 'About the guides', link: '/guides/' },
            'guides/bash',
            'guides/go',
            'guides/rust',
            'guides/typescript',
            {
              label: 'Svelte',
              items: ['', '/svelte-4', '/svelte-5', '/kit-2', '/kit-3'].map((page) => 'guides/svelte' + page),
            },
          ],
        },
        {
          label: 'Maintaining koryph',
          collapsed: true,
          items: ['dev', 'dev/architecture', 'dev/context', 'dev/testing', 'dev/security'],
        },
      ]),
      plugins: [starlightLinksValidator()],
    }),
  ],
});
