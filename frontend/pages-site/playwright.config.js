import { defineConfig } from "@playwright/test";
import config from "./next.config.mjs";
import shared from "../playwright.config.js";

const baseURL = "http://127.0.0.1:4173" + config.basePath + "/";
export default defineConfig({
  ...shared,
  testDir: ".",
  testMatch: "site.spec.js",
  use: { ...shared.use, baseURL },
  webServer: { command: "node serve.mjs", url: baseURL, timeout: 15000 },
});
