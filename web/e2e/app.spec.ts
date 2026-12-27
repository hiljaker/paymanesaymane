import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

const wcagTags = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];

async function expectNoSeriousAxe(page: Page) {
  const results = await new AxeBuilder({ page }).withTags(wcagTags).analyze();
  const serious = results.violations.filter((item) => item.impact === "critical" || item.impact === "serious");
  expect(serious, JSON.stringify(serious.map((item) => ({ id: item.id, help: item.help })))).toEqual([]);
}

async function clickButton(page: Page, name: string, scope?: string) {
  const root = scope ? page.locator(scope) : page;
  await root.getByRole("button", { name, exact: true }).first().click();
}

async function expectNoHorizontalOverflow(page: Page, label = "") {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  expect(overflow, `horizontal overflow ${overflow}px${label ? ` at ${label}` : ""}`).toBeLessThanOrEqual(1);
}

const LEGACY_JARGON = /\b(occurrence|expense|reserve|commit|batch|undo|mapping|quiet hours|exception|skip)\b/i;

async function expectNoLegacyJargon(page: Page, label = "") {
  const text = await page.locator("body").innerText();
  expect(text, `jargon Inggris ditemukan di ${label}`).not.toMatch(LEGACY_JARGON);
}

test("halaman publik bebas pelanggaran axe critical/serious", async ({ page }) => {
  await page.goto("/", { waitUntil: "networkidle" });
  const fonts = await page.evaluate(async () => {
    await document.fonts.ready;
    const root = getComputedStyle(document.documentElement);
    return {
      sans: root.getPropertyValue("--font-plus-jakarta").trim(),
      mono: root.getPropertyValue("--font-jetbrains-mono").trim(),
      sansLoaded: document.fonts.check('700 16px "plusJakarta"'),
      monoLoaded: document.fonts.check('700 16px "jetBrainsMono"'),
    };
  });
  expect(fonts.sans.startsWith('"plusJakarta"'), `var font sans: ${fonts.sans}`).toBe(true);
  expect(fonts.mono.startsWith('"jetBrainsMono"'), `var font mono: ${fonts.mono}`).toBe(true);
  expect(fonts.sansLoaded).toBe(true);
  expect(fonts.monoLoaded).toBe(true);

  for (const route of ["/", "/auth/login", "/auth/register", "/privacy"]) {
    await page.goto(route, { waitUntil: "networkidle" });
    await expect(page.locator("main")).toBeVisible();
    await expectNoSeriousAxe(page);
    await expectNoLegacyJargon(page, route);
  }
});

test("landing menjelaskan alur dengan bukti dan demo contoh", async ({ page }) => {
  await page.goto("/", { waitUntil: "networkidle" });
  expect(await page.locator("main section").count()).toBeGreaterThanOrEqual(8);
  await expect(page.getByText("Contoh · Hari ke-3 dari 7 · data sintetis")).toBeVisible();
  await page.getByRole("button", { name: "Rp 200.000" }).click();
  await expect(page.getByText(/^Pengeluaran ini melewati jatah hari ini/)).toBeVisible();
  await expect(page.getByText(/defisit Rp 80.000 dibawa ke hari berikutnya/)).toBeVisible();
});

test("alur inti register, budget, quick-add, tutup buku, pengaturan, dan axe halaman utama", async ({ page }) => {
  const stamp = Date.now();
  const email = `e2e-browser-${stamp}@example.test`;
  await page.goto("/auth/register", { waitUntil: "networkidle" });
  await page.getByLabel(/Email/).fill(email);
  await page.getByLabel("Kata sandi", { exact: true }).fill("password-e2e-123");
  await page.getByLabel("Ulangi kata sandi").fill("password-e2e-123");
  await Promise.all([
    page.waitForURL("**/dashboard"),
    page.getByRole("button", { name: "Daftar", exact: true }).click(),
  ]);

  await expect(page.getByRole("heading", { name: "Buat anggaran pertamamu." })).toBeVisible();
  await clickButton(page, "Buat Anggaran Pertama");
  await page.getByLabel("Nama anggaran").fill("Anggaran E2E");
  await page.getByRole("button", { name: /Tanggal mulai/ }).click();
  const rangePicker = page.getByRole("dialog", { name: /Desember 2026/ });
  await expect(rangePicker.getByRole("button", { name: "30 hari" })).toBeVisible();
  await rangePicker.getByRole("button", { name: "30 hari" }).click();
  await expect(page.getByRole("button", { name: /Tanggal mulai/ })).toHaveAccessibleName(/30 hari|Des 2026/);
  await page.getByRole("dialog").getByRole("button", { name: "Buat Anggaran", exact: true }).click();
  await expect(page.getByTestId("safe-to-spend")).toBeVisible();
  await expect(page.getByText("Rp 3.000.000").first()).toBeVisible();

  await page.keyboard.press("n");
  await page.getByLabel(/^Nominal/).fill("25000");
  await page.getByRole("dialog").getByRole("button", { name: "Simpan Pengeluaran" }).click();
  await expect(page.getByText("Tersimpan. Ini dampaknya.")).toBeVisible();
  await page.getByRole("dialog").getByRole("button", { name: "Tutup", exact: true }).last().click();
  await expect(page.getByText("Rp 25.000").first()).toBeVisible();

  await page.getByRole("button", { name: "Tutup Buku", exact: true }).click();
  await expect(page.getByText("Hari ini tertutup", { exact: true })).toBeVisible();

  // Axe untuk semua halaman utama terautentikasi.
  for (const route of ["/dashboard", "/commitments", "/goals", "/import", "/settings"]) {
    await page.goto(route, { waitUntil: "networkidle" });
    await expect(page.locator("main")).toBeVisible();
    await expectNoSeriousAxe(page);
    await expectNoLegacyJargon(page, route);
  }

  // Halaman utama tidak boleh melebar horizontal dan bebas pelanggaran axe di viewport mobile.
  await page.setViewportSize({ width: 390, height: 844 });
  for (const route of ["/dashboard", "/commitments", "/goals", "/import", "/settings"]) {
    await page.goto(route, { waitUntil: "networkidle" });
    await expect(page.locator("main")).toBeVisible();
    await expectNoHorizontalOverflow(page, route);
    await expectNoSeriousAxe(page);
    await expectNoLegacyJargon(page, `${route} mobile`);
  }

  // Date range picker masuk ke alur (inline di mobile) tanpa overflow.
  await page.goto("/dashboard", { waitUntil: "networkidle" });
  await clickButton(page, "Kelola");
  await page.getByRole("menuitem", { name: "Ubah" }).click();
  await page.getByRole("button", { name: /Tanggal mulai/ }).click();
  await expect(page.getByRole("grid")).toBeVisible();
  await expectNoHorizontalOverflow(page, "range picker inline");
  await page.getByRole("dialog", { name: /Desember 2026/ }).getByRole("button", { name: "Tutup" }).click();
  await page.keyboard.press("Escape");
});
