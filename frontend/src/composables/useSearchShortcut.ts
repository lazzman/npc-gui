import { onMounted, onUnmounted, type Ref } from "vue";

export function useSearchShortcut(
  input: Ref<HTMLInputElement | null>,
  clear: () => void,
) {
  function clearSearch() {
    clear();
    input.value?.focus();
  }

  function onKeydown(event: KeyboardEvent) {
    const field = input.value;
    if (
      !field ||
      event.defaultPrevented ||
      event.isComposing ||
      event.keyCode === 229 ||
      event.altKey ||
      event.shiftKey ||
      document.querySelector('[role="dialog"][aria-modal="true"]')
    )
      return;

    const target = event.target;
    if (event.key === "Escape" && target === field && field.value) {
      event.preventDefault();
      clearSearch();
      return;
    }
    const modified = event.metaKey || event.ctrlKey;
    const find = modified && event.key.toLowerCase() === "f";
    if (!find) {
      if (modified || event.key !== "/") return;
      if (
        target instanceof HTMLElement &&
        (target.matches("input, textarea, select") || target.isContentEditable)
      )
        return;
    }
    event.preventDefault();
    field.focus();
    if (find) field.select();
  }

  onMounted(() => window.addEventListener("keydown", onKeydown));
  onUnmounted(() => window.removeEventListener("keydown", onKeydown));
  return clearSearch;
}
