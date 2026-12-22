import { expect, it } from "vitest";
import { formatInput, limitFor, parseInput } from "./dates";

it.each([
  "31/04/2027 14:07",
  "29/02/2027 12:00",
  "01/01/2027 24:00",
  "01/01/2027 23:60",
  "1/2/27",
  "",
])("recusa entrada inválida %s", (text) => {
  expect(parseInput({ text, language: "pt-BR" })).toBeUndefined();
});

it("interpreta o horário local em inglês e preserva o dia bissexto", () => {
  const date = parseInput({ text: "02/29/2028 00:05", language: "en" });
  expect(date).toEqual(new Date(2028, 1, 29, 0, 5));
  expect(formatInput(date!, "pt-BR")).toBe("29/02/2028 00:05");
});

it("limita dois anos a partir de 29 de fevereiro como a API em UTC", () => {
  expect(limitFor(new Date("2028-02-29T23:59:00Z")).toISOString()).toBe(
    "2030-02-28T23:59:00.000Z",
  );
});
