// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

import { defineCollection } from 'astro:content';
import { docsSchema } from '@astrojs/starlight/schema';
import { pages } from '../docs.mjs';

export const collections = { docs: defineCollection({ loader: pages, schema: docsSchema() }) };
