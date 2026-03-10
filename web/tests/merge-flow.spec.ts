import { expect, test } from "@playwright/test";
import { PDFDocument } from "pdf-lib";
import { mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

const createPdf = async (path: string, label: string) => {
  const document = await PDFDocument.create();
  const page = document.addPage([320, 200]);

  page.drawText(label, { x: 24, y: 120, size: 24 });
  await writeFile(path, await document.save());
};

test("merged local PDFs and exposes a download link", async ({ page }) => {
  const tempDir = await mkdtemp(join(tmpdir(), "pdfzus-merge-"));
  const first = join(tempDir, "eins.pdf");
  const second = join(tempDir, "zwei.pdf");

  await createPdf(first, "Erstes Dokument");
  await createPdf(second, "Zweites Dokument");

  await page.goto("/");
  await page.setInputFiles("#pdf-input", [first, second]);

  await expect(page.locator("[data-role='status']")).toContainText("2 Datei");
  await expect(page.locator(".file-row")).toHaveCount(2);

  await page.getByRole("button", { name: "PDF jetzt zusammenfügen" }).click();

  await expect(page.locator("[data-role='status']")).toContainText("Fertig");
  await expect(page.locator("[data-role='download']")).toBeVisible();

  const download = page.waitForEvent("download");
  await page.getByRole("link", { name: "Zusammengeführte Datei laden" }).click();
  const file = await download;
  expect(file.suggestedFilename()).toContain("pdfzus-merge-");
});
