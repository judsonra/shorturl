import { useEffect, useRef, useState } from "react";
import { Trash2 } from "lucide-react";
import type { LinkData } from "./App";
import { useLocale } from "./i18n";
import "./links.css";

type DeleteLinks = (codes: string[]) => Promise<void>;

function ConfirmDelete({
  codes,
  cancel,
  remove,
}: {
  codes: string[];
  cancel: () => void;
  remove: DeleteLinks;
}) {
  const { t } = useLocale();
  const dialog = useRef<HTMLDialogElement>(null);
  const [seconds, setSeconds] = useState(7);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    const el = dialog.current!;
    el.showModal();
    const deadline = performance.now() + 7000;
    const timer = window.setInterval(() => {
      const left = Math.max(
        0,
        Math.ceil((deadline - performance.now()) / 1000),
      );
      setSeconds(left);
      if (!left) window.clearInterval(timer);
    }, 100);
    return () => {
      window.clearInterval(timer);
      el.close();
    };
  }, []);
  async function confirm() {
    if (seconds || busy) return;
    setBusy(true);
    try {
      await remove(codes);
    } catch (e) {
      setError(String(e));
      setBusy(false);
    }
  }
  return (
    <dialog
      ref={dialog}
      aria-labelledby="delete-title"
      aria-describedby="delete-info"
      onCancel={(e) => {
        e.preventDefault();
        if (!busy) cancel();
      }}
      className="panel m-auto max-w-md space-y-4 text-(--ink) backdrop:bg-black/60"
    >
      <h2 id="delete-title" className="font-bold text-xl">
        {t("Excluir links")} ({codes.length})
      </h2>
      <p id="delete-info">
        {t(
          "Os links deixarão de funcionar e os destinos serão apagados. Essa ação é irreversível.",
        )}
      </p>
      <p className="break-words text-sm">{codes.join(", ")}</p>
      <div className="flex flex-wrap gap-2">
        <button className="soft" disabled={busy} onClick={cancel}>
          {t("Cancelar")}
        </button>
        <button
          className="bg-(--red) text-(--card)"
          disabled={busy || seconds > 0}
          onClick={confirm}
        >
          {t("Confirmar exclusão")}{" "}
          <span aria-live="polite">{seconds > 0 && `(${seconds} s)`}</span>
        </button>
      </div>
      {error && <div role="alert">{t(error)}</div>}
    </dialog>
  );
}

export function LinksTable({
  links,
  remove,
}: {
  links: LinkData[];
  remove: DeleteLinks;
}) {
  const { date, t } = useLocale();
  const [selected, setSelected] = useState<string[]>([]);
  const [pending, setPending] = useState<string[]>();
  const fields = [
    "Criação",
    "Expiração",
    "Último acesso",
    "Acessos",
    "Situação",
  ];
  return (
    <>
      <button
        className="soft"
        disabled={!selected.length}
        onClick={() => setPending(selected)}
      >
        <Trash2 size={16} aria-hidden />
        {t("Excluir selecionados")} ({selected.length})
      </button>
      <table
        className="links-table text-sm text-left w-full"
        aria-label={t("Meus links")}
      >
        <thead>
          <tr>
            <th>
              <span className="sr-only">{t("Selecionar")}</span>
            </th>
            <th>{t("Link curto")}</th>
            {fields.map((field) => (
              <th key={field}>{t(field)}</th>
            ))}
            <th>
              <span className="sr-only">{t("Excluir links")}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {links.map((link) => {
            const { code } = link;
            const href = "/manage/" + code;
            const active = link.status === "active";
            const values = [
              date(link.created_at),
              date(link.expires_at),
              link.last_accessed_at
                ? date(link.last_accessed_at)
                : t("Sem acessos"),
              link.click_count,
              <span
                className={`rounded-full px-2 py-1 font-semibold ${active ? "soft" : "bg-(--bg) text-(--muted)"}`}
              >
                {t(active ? "Ativo" : "Inativo")}
              </span>,
            ];
            return (
              <tr
                key={code}
                onClick={(e) => {
                  if (!(e.target as Element).closest("a,button,label,input"))
                    location.assign(href);
                }}
              >
                <td>
                  <label className="p-3 cursor-pointer">
                    <input
                      type="checkbox"
                      className="size-5 accent-(--accent)"
                      aria-label={t("Selecionar") + " " + code}
                      checked={selected.includes(code)}
                      onChange={(e) =>
                        setSelected(
                          e.target.checked
                            ? [...selected, code]
                            : selected.filter((c) => c !== code),
                        )
                      }
                    />
                  </label>
                </td>
                <td>
                  <a
                    className="block py-1 hover:underline"
                    href={href}
                    title={link.short_url}
                  >
                    <span className="block wrap-anywhere font-semibold text-(--accent)">
                      {link.short_url}
                    </span>
                    <span className="block truncate" title={link.url}>
                      {link.url}
                    </span>
                  </a>
                </td>
                {values.map((value, i) => (
                  <td key={fields[i]}>
                    <span aria-hidden className="mobile-label">
                      {t(fields[i])}
                    </span>
                    {value}
                  </td>
                ))}
                <td>
                  <button
                    className="text-(--red) p-3!"
                    aria-label={t("Excluir link") + " " + code}
                    onClick={() => setPending([code])}
                  >
                    <Trash2 size={18} aria-hidden />
                  </button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      {pending && (
        <ConfirmDelete
          codes={pending}
          cancel={() => setPending(undefined)}
          remove={remove}
        />
      )}
    </>
  );
}
