import { createContext, useContext, type ReactNode } from "react";
import type { Language } from "./i18n";

const LanguageContext = createContext<Language>("ru");

export function LanguageProvider({ language, children }: { language: Language; children: ReactNode }) {
  return <LanguageContext.Provider value={language}>{children}</LanguageContext.Provider>;
}

export function useLanguage() {
  return useContext(LanguageContext);
}
