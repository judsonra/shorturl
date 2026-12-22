import { CalendarClock } from "lucide-react";
import { useId, useState } from "react";
import { formatInput, inputText, parseInput, type Draft } from "./dates";
import { useLocale } from "./i18n";

type Props = {
  value: Draft;
  invalid: boolean;
  onChange: (value: Draft) => void;
};

export function CustomExpiry({ value, invalid, onChange }: Props) {
  const { language, t } = useLocale();
  const [open, setOpen] = useState(false);
  const id = useId();
  const hint = t("dd/mm/aaaa hh:mm");
  const update = (text: string) => onChange({ text, language });
  const selected = parseInput(value);
  const now = new Date();
  const date =
    selected &&
    selected.getFullYear() >= now.getFullYear() &&
    selected.getFullYear() <= now.getFullYear() + 2
      ? selected
      : new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1, 12);
  const parts = {
    Dia: date.getDate(),
    Mês: date.getMonth() + 1,
    Ano: date.getFullYear(),
    Hora: date.getHours(),
    Minuto: date.getMinutes(),
  };
  type Part = keyof typeof parts;
  function select(name: Part, first: number, count: number) {
    return (
      <label key={name}>
        <span>{t(name)}</span>
        <select
          className="px-1 sm:px-2"
          value={parts[name]}
          onChange={(event) => {
            const next = { ...parts, [name]: Number(event.target.value) };
            const last = new Date(next.Ano, next.Mês, 0).getDate();
            const chosen = new Date(
              next.Ano,
              next.Mês - 1,
              Math.min(next.Dia, last),
              next.Hora,
              next.Minuto,
            );
            update(formatInput(chosen, language));
          }}
        >
          {Array.from({ length: count }, (_, i) => first + i).map((n) => (
            <option key={n} value={n}>
              {String(n).padStart(2, "0")}
            </option>
          ))}
        </select>
      </label>
    );
  }
  const day = select("Dia", 1, new Date(parts.Ano, parts.Mês, 0).getDate());
  const month = select("Mês", 1, 12);
  return (
    <>
      <div>
        <div className="flex flex-wrap gap-x-2 items-baseline mb-2">
          <label htmlFor={id}>{t("Data e hora")}</label>
          <span id={id + "-hint"} className="text-xs text-(--muted)">
            {hint}
          </span>
        </div>
        <div className="flex gap-2">
          <input
            id={id}
            type="text"
            placeholder={hint}
            required
            aria-invalid={invalid}
            aria-describedby={id + "-hint" + (invalid ? " create-error" : "")}
            value={inputText(value, language)}
            onChange={(e) => update(e.target.value)}
          />
          <button
            type="button"
            className="soft px-3!"
            aria-expanded={open}
            aria-label={t(open ? "Fechar seletor" : "Abrir seletor")}
            onClick={() => setOpen(!open)}
          >
            <CalendarClock size={20} />
          </button>
        </div>
      </div>
      {open && (
        <fieldset className="sm:col-span-2 min-w-0 rounded-xl bg-(--tint) p-3">
          <legend className="sr-only">{t("Data e hora")}</legend>
          <div className="grid grid-cols-[1fr_1fr_1.4fr] sm:grid-cols-5 gap-2">
            {language === "en" ? [month, day] : [day, month]}
            {select("Ano", now.getFullYear(), 3)}
            {select("Hora", 0, 24)}
            {select("Minuto", 0, 60)}
          </div>
          <button
            type="button"
            className="soft mt-2 w-full"
            onClick={() => {
              update(formatInput(date, language));
              setOpen(false);
              document.getElementById(id)?.focus();
            }}
          >
            {t("Aplicar")}
          </button>
        </fieldset>
      )}
    </>
  );
}
