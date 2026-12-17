// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

// A release's tag: v and its number without leading zeros, as VersionNumber in internal/release/outdated.go.
const releaseTag = /^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/;

function byNumber(a, b) {
  const [x, y] = [a, b].map((tag) => tag.match(releaseTag).slice(1).map(BigInt));
  return Number(x[0] - y[0] || x[1] - y[1] || x[2] - y[2]);
}

// lastRelease returns the newest release's tag among tags; any other name is passed over.
export function lastRelease(tags) {
  const releases = tags.filter((tag) => releaseTag.test(tag)).sort(byNumber);
  if (releases.length === 0) throw new Error('no release tag v<MAJOR.MINOR.PATCH> in this clone: fetch the tags');
  return releases.at(-1);
}
