import { existsSync } from "node:fs";

import { defineConfig } from "@playwright/test";

const localChrome = process.env.PLAYWRIGHT_CHROME_PATH ||
  (existsSync("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
    ? "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    : undefined);

export default defineConfig({
  testDir: "./e2e",
  timeout: 90_000,
  expect: { timeout: 15_000 },
  workers: 1,
  reporter: [["list"]],
  use: {
    baseURL: process.env.E2E_WEB_URL ?? "http://localhost:3000",
    viewport: { width: 1280, height: 900 },
    headless: true,
    launchOptions: localChrome ? { executablePath: localChrome, args: ["--no-sandbox"] } : undefined,
  },
});
