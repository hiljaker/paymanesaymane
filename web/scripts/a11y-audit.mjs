/* eslint-disable no-console */
import { existsSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";

import puppeteer from "puppeteer-core";

const require = createRequire(import.meta.url);
const axePath = path.join(path.dirname(require.resolve("axe-core")), "axe.min.js");
const axeSource = readFileSync(axePath, "utf8");

const baseUrl = (process.env.A11Y_BASE_URL ?? "http://localhost:3000").replace(/\/$/, "");
const email = process.env.A11Y_EMAIL;
const password = process.env.A11Y_PASSWORD;

const chromeCandidates = [
  process.env.CHROME_PATH,
  "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
  "/usr/bin/google-chrome",
  "/usr/bin/google-chrome-stable",
  "/usr/bin/chromium",
  "/usr/bin/chromium-browser",
].filter(Boolean);
const chromePath = chromeCandidates.find((candidate) => existsSync(candidate));
if (!chromePath) {
  console.error("Chrome/Chromium tidak ditemukan. Set CHROME_PATH.");
  process.exit(2);
}

const publicRoutes = ["/", "/auth/login", "/auth/register", "/auth/forgot-password", "/privacy"];
const authRoutes = ["/dashboard", "/commitments", "/goals", "/import", "/settings"];
const viewports = [
  { name: "desktop", width: 1280, height: 900, isMobile: false, hasTouch: false },
  { name: "mobile", width: 390, height: 844, isMobile: true, hasTouch: true },
];
const themes = ["light", "dark"];

/** @type {Array<{route:string, viewport:string, theme:string, violations: Array<{id:string, impact:string, help:string, targets:string[]}>}>} */
const reports = [];

function axeTags() {
  return ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];
}

async function login(page) {
  await page.goto(`${baseUrl}/auth/login`, { waitUntil: "networkidle2", timeout: 30000 });
  await page.type('input[name="email"]', email);
  await page.type('input[name="password"]', password);
  await Promise.all([
    page.waitForFunction(() => window.location.pathname === "/dashboard", { timeout: 15000 }),
    page.click('button[type="submit"]'),
  ]);
  await page.waitForNetworkIdle({ idleTime: 500, timeout: 15000 }).catch(() => undefined);
}

async function scan(page, route, viewportName, theme) {
  await page.goto(`${baseUrl}${route}`, { waitUntil: "networkidle2", timeout: 30000 });
  await page.evaluate(axeSource);
  const result = await page.evaluate(async (tags) => {
    return await window.axe.run(document, {
      runOnly: { type: "tag", values: tags },
    });
  }, axeTags());
  const violations = result.violations.map((violation) => ({
    id: violation.id,
    impact: violation.impact ?? "minor",
    help: violation.help,
    targets: violation.nodes.slice(0, 3).map((node) => node.target.join(" ")),
  }));
  reports.push({ route, viewport: viewportName, theme, violations });
  const serious = violations.filter((item) => item.impact === "critical" || item.impact === "serious").length;
  console.log(
    `${route} [${viewportName}/${theme}] → violations=${violations.length} critical/serious=${serious}`,
  );
  for (const violation of violations) {
    console.log(`  - [${violation.impact}] ${violation.id}: ${violation.help} (${violation.targets.join(", ")})`);
  }
}

const browser = await puppeteer.launch({
  executablePath: chromePath,
  headless: true,
  args: ["--no-sandbox", "--disable-dev-shm-usage"],
});

try {
  const page = await browser.newPage();
  page.setDefaultTimeout(15000);
  if (email && password) {
    await page.setViewport({ width: 1280, height: 900 });
    await login(page);
  }

  const routes = email && password ? [...publicRoutes, ...authRoutes] : publicRoutes;
  for (const viewport of viewports) {
    await page.setViewport({
      width: viewport.width,
      height: viewport.height,
      isMobile: viewport.isMobile,
      hasTouch: viewport.hasTouch,
    });
    for (const theme of themes) {
      await page.evaluateOnNewDocument((selectedTheme) => {
        try {
          window.localStorage.setItem("pmsm_theme", selectedTheme);
        } catch {
          // ignore storage errors on opaque origins
        }
      }, theme);
      for (const route of routes) {
        await scan(page, route, viewport.name, theme);
      }
    }
  }
} finally {
  await browser.close();
}

const seriousTotal = reports.reduce(
  (count, report) =>
    count + report.violations.filter((item) => item.impact === "critical" || item.impact === "serious").length,
  0,
);
const totalViolations = reports.reduce((count, report) => count + report.violations.length, 0);
console.log(`\nRingkasan: ${reports.length} scan, ${totalViolations} pelanggaran, ${seriousTotal} critical/serious.`);
if (seriousTotal > 0) {
  process.exit(1);
}
