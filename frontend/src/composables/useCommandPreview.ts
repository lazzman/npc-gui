import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { backend, errorMessage } from "@/lib/backend";
import type { ImportPreview } from "@/lib/types";

export function useCommandPreview(locked: () => boolean) {
  const raw = ref("");
  const preview = ref<ImportPreview | null>(null);
  const parsing = ref(false);
  const showSource = ref(true);
  const sourceInput = ref<HTMLTextAreaElement | null>(null);
  const sourceToggle = ref<HTMLButtonElement | null>(null);
  const chosen = computed(
    () => preview.value?.candidates.filter((item) => item.selected) ?? [],
  );
  const canParse = computed(
    () =>
      raw.value.trim() !== "" &&
      !parsing.value &&
      !locked() &&
      !preview.value?.candidates.length,
  );
  const chosenValid = computed(() =>
    chosen.value.every(
      (item) =>
        item.profile.name.trim() !== "" &&
        item.profile.server.trim() !== "" &&
        item.profile.vkey.trim() !== "",
    ),
  );
  const canCommit = computed(
    () =>
      !parsing.value &&
      !locked() &&
      !preview.value?.errors.length &&
      chosen.value.length > 0 &&
      chosenValid.value,
  );
  let revision = 0;

  function invalidate(): void {
    revision++;
    preview.value = null;
    showSource.value = true;
  }

  watch(raw, invalidate, { flush: "sync" });
  onBeforeUnmount(invalidate);

  function focusSource(): void {
    (sourceInput.value ?? sourceToggle.value)?.focus();
  }

  async function toggleSource(): Promise<void> {
    showSource.value = !showSource.value;
    await nextTick();
    focusSource();
  }

  async function parse(): Promise<void> {
    if (!canParse.value) return;
    const current = revision;
    parsing.value = true;
    try {
      const result = await backend.importCommand(raw.value);
      if (revision !== current) return;
      preview.value = {
        candidates: result.candidates ?? [],
        warnings: result.warnings ?? [],
        errors: result.errors ?? [],
      };
      showSource.value = !preview.value.candidates.length;
      if (showSource.value && !preview.value.errors.length)
        preview.value.errors = ["没有识别到连接，请检查命令格式。"];
    } catch (error) {
      if (revision === current)
        preview.value = {
          candidates: [],
          warnings: [],
          errors: [errorMessage(error)],
        };
    } finally {
      parsing.value = false;
    }
  }

  return {
    raw,
    preview,
    parsing,
    showSource,
    sourceInput,
    sourceToggle,
    focusSource,
    toggleSource,
    chosen,
    canParse,
    canCommit,
    parse,
  };
}
