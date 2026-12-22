import { createBdd } from "playwright-bdd";
import { expect, type Page } from "@playwright/test";

const { Given, When, Then } = createBdd();
const year = async (page: Page) =>
  page.evaluate(() => new Date().getFullYear() + 1);
const english = (page: Page) =>
  page.getByRole("button", { name: "English" }).click();

Given("escolhi a validade personalizada", async ({ page }) => {
  await page.getByLabel("URL original").fill("https://example.org");
  await page.getByLabel("Validade").selectOption("custom");
});
When(
  "digito o vencimento de 5 de março do próximo ano às 14h07 e escolho inglês",
  async ({ page }) => {
    const field = page.getByLabel("Data e hora");
    await expect(field).toHaveAttribute("placeholder", "dd/mm/aaaa hh:mm");
    await field.fill(`05/03/${await year(page)} 14:07`);
    await english(page);
  },
);
Then(
  "o campo mostra o mês antes do dia e o ano com quatro dígitos",
  async ({ page }) => {
    await expect(page.getByLabel("Date and time")).toHaveValue(
      `03/05/${await year(page)} 14:07`,
    );
  },
);
Then(
  "ao criar o link vejo esse vencimento em inglês e depois em português",
  async ({ page }) => {
    const y = await year(page);
    await page.getByRole("button", { name: "Shorten link" }).click();
    await expect(
      page.getByText(`Valid until 03/05/${y}, 2:07 PM`),
    ).toBeVisible();
    await page.getByRole("button", { name: "Português" }).click();
    await expect(page.getByText(`Válido até 05/03/${y}, 14:07`)).toBeVisible();
  },
);
When("tento criar um link para 31 de fevereiro", async ({ page }) => {
  await page.getByLabel("Data e hora").fill(`31/02/${await year(page)} 12:00`);
  await page.getByRole("button", { name: "Encurtar link" }).click();
});
When("mudo o formulário para inglês", async ({ page }) => english(page));
When(
  "escolho 5 de março do próximo ano às 14h07 pelo seletor no tema escuro",
  async ({ page }) => {
    await page.getByRole("button", { name: "Alternar tema" }).click();
    await page.getByRole("button", { name: "Abrir seletor" }).press("Enter");
    for (const [name, value] of Object.entries({
      Ano: String(await year(page)),
      Mês: "3",
      Dia: "5",
      Hora: "14",
      Minuto: "7",
    }))
      await page
        .getByRole("combobox", { name, exact: true })
        .selectOption(value);
  },
);
Then(
  "o campo mostra o dia antes do mês e não há rolagem horizontal",
  async ({ page }) => {
    await expect(page.getByLabel("Data e hora")).toHaveValue(
      `05/03/${await year(page)} 14:07`,
    );
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
  },
);
