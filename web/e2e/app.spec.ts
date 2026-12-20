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

async function expectNoHorizontalOverflow(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  expect(overflow, `horizontal overflow ${overflow}px`).toBeLessThanOrEqual(1);
}

test("halaman publik bebas pelanggaran axe critical/serious", async ({ page }) => {
  for (const route of ["/", "/auth/login", "/auth/register", "/privacy"]) {
    await page.goto(route, { waitUntil: "networkidle" });
    await expect(page.locator("main")).toBeVisible();
    await expectNoSeriousAxe(page);
  }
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
  }

  await page.goto("/settings", { waitUntil: "networkidle" });
  await expect(page.getByRole("heading", { name: "Notifikasi & pengingat" })).toBeVisible();
  await clickButton(page, "Simpan Preferensi Notifikasi");
  await expect(page.getByText("Preferensi notifikasi tersimpan.")).toBeVisible();

  // Halaman utama tidak boleh melebar horizontal dan bebas pelanggaran axe di viewport mobile.
  await page.setViewportSize({ width: 390, height: 844 });
  for (const route of ["/dashboard", "/commitments", "/goals", "/import", "/settings"]) {
    await page.goto(route, { waitUntil: "networkidle" });
    await expect(page.locator("main")).toBeVisible();
    await expectNoHorizontalOverflow(page);
    await expectNoSeriousAxe(page);
  }
});
