import { watch } from "vue";

export type ThemeMode = "system" | "light" | "dark";

const storageKey = "npc-gui-theme";

export function normalizeTheme(mode: string | null | undefined): ThemeMode {
  return mode === "light" || mode === "dark" ? mode : "system";
}

export function readThemePreference(): ThemeMode {
  try {
    return normalizeTheme(localStorage.getItem(storageKey));
  } catch {
    return "system";
  }
}

export function rememberThemePreference(mode: string): void {
  try {
    localStorage.setItem(storageKey, normalizeTheme(mode));
  } catch {}
}

export function watchTheme(preference: () => string): () => void {
  const media = window.matchMedia?.("(prefers-color-scheme: dark)");
  const apply = (): void => {
    const mode = normalizeTheme(preference());
    const resolved =
      mode === "system" ? (media?.matches ? "dark" : "light") : mode;
    document.documentElement.dataset.theme = resolved;
    document.documentElement.dataset.themeMode = mode;
    document.documentElement.style.colorScheme = resolved;
    const themeColor = document.querySelector('meta[name="theme-color"]');
    if (themeColor) {
      const background = getComputedStyle(document.documentElement).getPropertyValue("--bg").trim();
      if (background) themeColor.setAttribute("content", background);
    }
  };
  const stop = watch(preference, apply, { immediate: true });
  let removeSystemListener = (): void => {};
  if (media && typeof media.addEventListener === "function") {
    media.addEventListener("change", apply);
    removeSystemListener = () => media.removeEventListener("change", apply);
  } else if (media && typeof media.addListener === "function") {
    media.addListener(apply);
    removeSystemListener = () => media.removeListener(apply);
  }
  return () => {
    stop();
    removeSystemListener();
  };
}
