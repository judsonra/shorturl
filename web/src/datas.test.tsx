// @vitest-environment jsdom
import { expect, it } from "vitest";
import { renderHook } from "@testing-library/react";
import { LanguageContext, useLocale } from "./i18n";

it("mostra mês e dia com dois dígitos e ano completo em inglês", () => {
  const { result, unmount } = renderHook(useLocale, {
    wrapper: ({ children }) => (
      <LanguageContext.Provider value="en">{children}</LanguageContext.Provider>
    ),
  });
  expect(result.current.date(new Date(2027, 2, 5, 14, 7).toISOString())).toBe(
    "03/05/2027, 2:07 PM",
  );
  unmount();
});
