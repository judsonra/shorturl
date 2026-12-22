import type { Language } from "./i18n";

const pad = (n: number) => String(n).padStart(2, "0");
export const dateError = "Escolha uma data futura de até 2 anos.";

export function formatDate(date: Date, language: Language) {
  const day = pad(date.getDate());
  const month = pad(date.getMonth() + 1);
  const year = String(date.getFullYear()).padStart(4, "0");
  return language === "en"
    ? `${month}/${day}/${year}`
    : `${day}/${month}/${year}`;
}

export function formatDateTime(date: Date, language: Language) {
  const time = date.toLocaleTimeString(language === "en" ? "en-US" : language, {
    timeStyle: "short",
  });
  return `${formatDate(date, language)}, ${time}`;
}

export function formatInput(date: Date, language: Language) {
  return `${formatDate(date, language)} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export type Draft = { text: string; language: Language };

export function inputText(draft: Draft, language: Language) {
  if (draft.language === language) return draft.text;
  return draft.text.replace(/^(\d{2})\/(\d{2})(?=\/|$)/, "$2/$1");
}

export function parseInput({ text, language }: Draft) {
  const match = /^(\d{2})\/(\d{2})\/(\d{4}) (\d{2}):(\d{2})$/.exec(text);
  if (!match) return;
  const [, first, second, year, hour, minute] = match.map(Number);
  const [day, month] = language === "en" ? [second, first] : [first, second];
  const date = new Date(year, month - 1, day, hour, minute);
  // O construtor normaliza datas impossíveis e horas puladas pelo horário de verão.
  if (formatInput(date, language) === text) return date;
}

export function limitFor(now: Date) {
  const limit = new Date(now);
  limit.setUTCFullYear(now.getUTCFullYear() + 2);
  if (limit.getUTCMonth() !== now.getUTCMonth()) limit.setUTCDate(0);
  return limit;
}
