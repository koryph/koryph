// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// Package assets embeds every file koryph installs into a project.
package assets

import "embed"

// FS holds the whole directory, dot files included.
//
//go:embed all:*
var FS embed.FS
