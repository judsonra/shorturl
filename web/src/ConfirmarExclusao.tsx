import { useRef, useState } from "react";
import { useLocale } from "./i18n";

export function ConfirmarExclusao({
  enviando,
  aoConfirmar,
}: {
  enviando: boolean;
  aoConfirmar: () => void;
}) {
  const { t, language } = useLocale();
  const dialog = useRef<HTMLDialogElement>(null);
  const [texto, setTexto] = useState("");
  const palavra = language === "en" ? "DELETE" : "EXCLUIR";
  const aviso = t(
    "Excluir sua conta do ShortURL? Todos os seus links deixarão de funcionar, os destinos serão apagados e todas as sessões serão encerradas. Essa ação é irreversível.",
  );

  function abrir() {
    if (!window.confirm(aviso)) return;
    setTexto("");
    dialog.current?.showModal();
  }

  return (
    <>
      <button
        type="button"
        className="bg-red-700 text-white"
        disabled={enviando}
        onClick={abrir}
      >
        {t("Excluir conta")}
      </button>
      <dialog
        ref={dialog}
        aria-labelledby="titulo-exclusao"
        aria-describedby="aviso-exclusao"
        className="panel m-auto w-11/12 max-w-md text-left text-(--ink) backdrop:bg-black/50"
      >
        <h2 id="titulo-exclusao" className="text-lg font-bold">
          {t("Excluir conta")}
        </h2>
        <p id="aviso-exclusao" className="my-4">
          {aviso}
        </p>
        <label>
          <span>{t("Digite EXCLUIR para confirmar")}</span>
          <input
            autoComplete="off"
            spellCheck={false}
            value={texto}
            onChange={(event) => setTexto(event.target.value)}
          />
        </label>
        <div className="mt-5 flex flex-wrap justify-end gap-3">
          <button
            type="button"
            className="soft"
            onClick={() => dialog.current?.close()}
          >
            {t("Cancelar")}
          </button>
          <button
            type="button"
            className="bg-red-700 text-white disabled:cursor-not-allowed"
            disabled={texto !== palavra || enviando}
            onClick={() => {
              dialog.current?.close();
              aoConfirmar();
            }}
          >
            {t("Excluir definitivamente")}
          </button>
        </div>
      </dialog>
    </>
  );
}
