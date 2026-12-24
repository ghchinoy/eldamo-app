import {
  readLustrousThemePreference,
  setLustrousTheme,
  type LustrousThemePreference,
} from "@ghchinoy/lustrous-lit/theme";

export type ThemePreference = "light" | "dark" | "auto";

const STORAGE_KEY = "eldamo_theme_pref";

function toLustrousPref(pref: ThemePreference): LustrousThemePreference {
  return pref === "auto" ? "system" : pref;
}

export function getThemePreference(): ThemePreference {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw === "light" || raw === "dark" || raw === "auto") {
      return raw;
    }
    if (raw === "system") {
      return "auto";
    }
  } catch {
    // ignore storage errors
  }
  const resolved = readLustrousThemePreference(STORAGE_KEY, "system");
  return resolved === "system" ? "auto" : resolved;
}

export function setThemePreference(pref: ThemePreference): void {
  setLustrousTheme(toLustrousPref(pref), { storageKey: STORAGE_KEY });
  try {
    localStorage.setItem(STORAGE_KEY, pref);
  } catch {
    // ignore storage errors
  }
}

export function applyTheme(pref?: ThemePreference): void {
  const active = pref ?? getThemePreference();
  setLustrousTheme(toLustrousPref(active));
}
