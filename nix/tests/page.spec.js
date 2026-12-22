// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

const { test, expect } = require('@playwright/test');
test('a page is driven', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'It runs' })).toBeVisible();
  await page.getByRole('button', { name: 'Press' }).click();
  await expect(page.getByRole('button', { name: 'Pressed' })).toBeVisible();
});
test('nothing outside is reached', async ({ page }) => {
  test.skip(!process.env.OUTSIDE);
  await expect(page.goto(process.env.OUTSIDE, { timeout: 5000 })).rejects.toThrow();
});
test('a failure leaves its files', async ({ page }) => {
  test.skip(!process.env.FAIL);
  await page.goto('/');
  expect(await page.title()).toBe('another');
});
