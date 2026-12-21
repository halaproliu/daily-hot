import { expect, test } from "@playwright/test";

test("Next.js renders the MySQL sample, navigates rankings and dates, and persists favorites", async ({ page, request }, testInfo) => {
  const response = await request.get("/api/snapshots");
  expect(response.ok()).toBeTruthy();
  const data = await response.json();
  expect(data.snapshots).toHaveLength(6);
  expect(data.snapshots.every(snapshot => snapshot.sample)).toBe(true);

  await page.goto("/");
  await expect(page.getByRole("heading", { name: "今日热点", exact: true })).toBeVisible();
  await expect(page.locator(".platform-card")).toHaveCount(6);
  await expect(page.locator(".platform-card .topic-row")).toHaveCount(24);
  await expect(page.getByText("示例数据", { exact: true })).toBeVisible();
  await page.screenshot({ path: testInfo.outputPath("desktop.png") });

  for (const name of ["抖音", "Google Trends", "TikTok", "小红书", "微博", "Instagram Reels"]) {
    await page.getByRole("button", { name: `查看${name}榜单` }).click();
    await expect(page.getByRole("heading", { name, exact: true })).toBeVisible();
    await expect(page.locator(".expanded")).toHaveCount(6);
    await page.getByRole("button", { name: "全部平台" }).click();
  }

  await page.getByRole("searchbox", { name: "搜索热点" }).fill("Geminid");
  await expect(page.locator(".topic-row")).toHaveCount(1);
  await page.getByRole("button", { name: /The Geminid meteor shower/ }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await dialog.getByRole("button", { name: "收藏话题" }).click();
  await expect(dialog.getByRole("button", { name: "已收藏" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);

  await page.reload();
  await page.getByRole("button", { name: "我的收藏" }).click();
  await expect(page.locator(".topic-row")).toContainText("The Geminid meteor shower");
  await page.getByRole("button", { name: "历史榜单" }).click();
  await page.getByRole("button", { name: /12月18日/ }).click();
  await expect(page.getByRole("heading", { name: "12月18日热点" })).toBeVisible();
  await expect(page.getByRole("combobox", { name: "选择榜单日期" })).toHaveValue("2026-12-18");
});

test("mobile website remains operable without horizontal overflow", async ({ page }, testInfo) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/");
  await expect(page.getByRole("searchbox", { name: "搜索热点" })).toBeVisible();
  await expect(page.getByRole("combobox", { name: "选择榜单日期" })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
  await page.screenshot({ path: testInfo.outputPath("mobile.png") });
  await page.getByRole("button", { name: "查看Google Trends榜单" }).click();
  await expect(page.getByRole("heading", { name: "Google Trends", exact: true })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
});

test("missing snapshot has a recovery action", async ({ page }) => {
  await page.goto("/?date=2001-01-01");
  await expect(page.getByText("该日期没有榜单。")).toBeVisible();
  await page.getByRole("button", { name: "重试" }).click();
  await expect(page.locator(".platform-card")).toHaveCount(6);
});
