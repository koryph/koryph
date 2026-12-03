// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package assets embeds every file koryph installs into a project.
package assets

import "embed"

//go:embed AGENTS.md docs harness roles koryph.mk
var FS embed.FS
