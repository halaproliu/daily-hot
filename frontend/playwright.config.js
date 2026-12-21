import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests",
  testMatch: "**/*.spec.js",
  workers: 1,
  use: {
    baseURL: process.env.RELANG_E2E_URL || "http://127.0.0.1:3000",
    launchOptions: process.env.RELANG_CHROME ? { executablePath: process.env.RELANG_CHROME } : {},
    viewport: { width: 1440, height: 963 },
  },
});
