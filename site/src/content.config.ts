// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

import { defineCollection } from 'astro:content';
import { z } from 'astro/zod';
import { docsSchema } from '@astrojs/starlight/schema';
import { pages } from '../docs.mjs';

// A guide's front matter says which files load it; the guides' index shows that.
const guide = z.object({ covers: z.array(z.string()).optional() });

export const collections = { docs: defineCollection({ loader: pages, schema: docsSchema({ extend: guide }) }) };
