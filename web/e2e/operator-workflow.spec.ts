import { expect, test } from "@playwright/test";

test("an operator can monitor, control, recover, and queue a fab run", async ({ page }) => {
  await page.goto("/");

  await expect(
    page.getByRole("heading", { name: "A calm surface for a complex fab." })
  ).toBeVisible();
  await expect(page.locator(".connection-state")).toHaveText("live", { timeout: 15_000 });
  await expect(page.locator(".tool-card")).toHaveCount(5);

  const selectedEquipment = page.locator(".telemetry-panel");
  await expect(selectedEquipment.getByRole("heading", { name: "Orion Stepper" })).toBeVisible();
  await expect(selectedEquipment.locator(".status-pill")).toHaveText("running");

  await selectedEquipment.getByRole("button", { name: "Pause" }).click();
  await expect(page.locator(".toast")).toContainText("LITHO-01: paused");
  await expect(selectedEquipment.locator(".status-pill")).toHaveText("paused");
  await page.locator(".toast").click();

  await selectedEquipment.getByRole("button", { name: "Inject demo fault" }).click();
  await expect(page.locator(".toast")).toContainText("demo interlock opened");
  await expect(selectedEquipment.locator(".status-pill")).toHaveText("fault");
  await expect(
    selectedEquipment.getByRole("button", { name: "Validate + reset" })
  ).toBeVisible();
  await page.locator(".toast").click();

  await selectedEquipment.getByRole("button", { name: "Validate + reset" }).click();
  await expect(page.locator(".toast")).toContainText("LITHO-01: idle");
  await expect(selectedEquipment.locator(".status-pill")).toHaveText("idle");
  await page.locator(".toast").click();

  await page.getByRole("button", { name: "Compose run" }).click();
  const composer = page.getByRole("dialog", { name: "Compose experiment" });
  await expect(composer).toBeVisible();
  await composer.getByLabel("Experiment name").fill("Contact resistance validation");
  await composer.getByLabel("Recipe").fill("contact_chain_e2e_v1");
  await composer.getByLabel("Owner").fill("Process Integration");
  await composer.getByLabel("Priority").selectOption("high");
  await composer.locator(".tool-selector label").filter({ hasText: "Atlas Metrology" }).click();
  await composer.getByRole("button", { name: "Queue experiment" }).click();

  await expect(page.locator(".toast")).toContainText("entered the run queue");
  await expect(
    page.locator(".experiment-row").filter({ hasText: "Contact resistance validation" })
  ).toBeVisible();
  await expect(page.locator(".activity-feed")).toContainText("tool / clear_fault");
  await expect(page.locator(".system-banner")).toHaveCount(0);
});
