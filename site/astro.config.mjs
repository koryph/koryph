// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

import { satteri } from '@astrojs/markdown-satteri';
import starlight from '@astrojs/starlight';
import { defineConfig } from 'astro/config';
import mermaid from 'astro-mermaid';
import starlightLinksValidator from 'starlight-links-validator';
import { group, pagesPlugin } from './docs.mjs';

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
      sidebar: [
        group('User guides', 'docs/user/'),
        group('Workflow', 'assets/AGENTS.md', 'assets/docs/'),
        group('Roles', 'assets/roles/'),
        group('Developer docs', 'docs/dev/'),
      ],
      plugins: [starlightLinksValidator()],
    }),
  ],
});
