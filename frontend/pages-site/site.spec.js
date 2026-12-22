import { test, expect } from "@playwright/test";

test("Pages loads local assets and supports platform search, details and persisted favorites", async ({ page, request, baseURL }) => {
  const latest = await request.get("snapshots/latest.json");
  expect(latest.ok()).toBeTruthy();
  const board = await latest.json();
  const snapshot = board.snapshots[0];
  const platform = board.platforms.find(item => item.id === snapshot.platform);
  const topic = snapshot.topics[0];
  const errors = [];
  page.on("pageerror", error => errors.push(error.message));
  page.on("request", req => { if (!req.url().startsWith(baseURL)) errors.push(req.url()); });
  page.on("response", response => { if (!response.ok()) errors.push(response.url()); });
  await page.goto("./");
  await expect(page.locator(".platform-card")).toHaveCount(6);
  await expect(page.locator(".hero-date")).toContainText(board.date.replaceAll("-", "."));
  if (board.snapshots.every(item => item.sample)) {
    await expect(page.getByText("示例数据", { exact: true })).toBeVisible();
  }
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => [...document.fonts].some(font => font.status === "loaded"))).toBe(true);
  await page.getByRole("button", { name: "查看" + platform.name + "榜单" }).click();
  await expect(page.locator(".expanded")).toHaveCount(snapshot.topics.length);
  await page.getByRole("searchbox").fill(topic.title);
  await page.locator(".topic-button").filter({ hasText: topic.title }).first().click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText(topic.title);
  await dialog.getByRole("button", { name: "收藏话题" }).click();
  await page.goto("./?view=saved");
  await expect(page.locator(".topic-row")).toContainText(topic.title);
  await page.reload();
  await expect(page.locator(".topic-row")).toHaveCount(1);
  expect(errors).toEqual([]);
});

test("Pages supports mobile history, direct links and missing dates", async ({ page, request }) => {
  const { dates, platforms } = await (await request.get("snapshots/latest.json")).json();
  const day = dates.at(-1);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("./?view=history");
  await page.locator(".history-row").filter({ hasText: day }).click();
  await expect(page.getByRole("combobox")).toHaveValue(day);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
  await page.goto("./?date=" + day + "&source=" + platforms[0].id);
  await expect(page.getByRole("heading", { name: platforms[0].name, exact: true })).toBeVisible();
  await expect(page.getByRole("combobox")).toHaveValue(day);
  await page.goto("./?date=1900-01-01");
  await expect(page.getByText("该日期没有榜单。")).toBeVisible();
  await page.getByRole("button", { name: "重试" }).click();
  await expect(page.getByRole("combobox")).toHaveValue(dates[0]);
});
