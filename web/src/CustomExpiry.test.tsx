// @vitest-environment jsdom
import { expect, it } from "vitest";
import { useState } from "react";
import { fireEvent, render, screen } from "@testing-library/react";
import { CustomExpiry } from "./CustomExpiry";
import type { Draft } from "./dates";
import { LanguageContext } from "./i18n";

it("ajusta o último dia do mês e devolve o foco ao aplicar em inglês", () => {
  const year = new Date().getFullYear() + 1;
  function Form() {
    const [value, setValue] = useState<Draft>({
      text: `31/03/${year} 18:30`,
      language: "pt-BR",
    });
    return (
      <LanguageContext.Provider value="en">
        <CustomExpiry value={value} invalid={false} onChange={setValue} />
      </LanguageContext.Provider>
    );
  }
  const { unmount } = render(<Form />);
  const field = screen.getByLabelText<HTMLInputElement>("Date and time");
  expect(field.value).toBe(`03/31/${year} 18:30`);
  fireEvent.click(screen.getByRole("button", { name: "Open picker" }));
  fireEvent.change(screen.getByLabelText("Month"), { target: { value: "4" } });
  fireEvent.click(screen.getByRole("button", { name: "Apply" }));
  expect(field.value).toBe(`04/30/${year} 18:30`);
  expect(document.activeElement).toBe(field);
  expect(screen.queryByLabelText("Month")).toBeNull();
  unmount();
});
