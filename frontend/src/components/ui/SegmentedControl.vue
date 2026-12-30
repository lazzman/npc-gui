<script setup lang="ts">
import { ref } from "vue";

const props = defineProps<{
  modelValue: string;
  options: { value: string; label: string }[];
  ariaLabel?: string;
}>();

const emit = defineEmits<{ "update:modelValue": [value: string] }>();
const root = ref<HTMLElement | null>(null);

function onKeydown(event: KeyboardEvent): void {
  if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
  event.preventDefault();
  const count = props.options.length;
  if (!count) return;
  const current = props.options.findIndex((o) => o.value === props.modelValue);
  const idx = current < 0 ? 0 : current;
  const next =
    event.key === "Home"
      ? 0
      : event.key === "End"
        ? count - 1
        : (idx + (event.key === "ArrowRight" ? 1 : -1) + count) % count;
  const target = props.options[next];
  emit("update:modelValue", target.value);
  root.value?.querySelectorAll<HTMLButtonElement>("button")[next]?.focus();
}
</script>

<template>
  <div
    ref="root"
    class="segmented"
    role="group"
    :aria-label="ariaLabel"
    @keydown="onKeydown"
  >
    <button
      v-for="option in options"
      :key="option.value"
      type="button"
      class="segmented-item"
      :class="{ active: modelValue === option.value }"
      :aria-pressed="modelValue === option.value"
      :tabindex="modelValue === option.value ? 0 : -1"
      @click="emit('update:modelValue', option.value)"
    >
      {{ option.label }}
    </button>
  </div>
</template>

<style scoped>
.segmented {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-soft);
}

.segmented-item {
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  transition:
    color var(--speed) var(--ease),
    background var(--speed) var(--ease);
}

.segmented-item:hover {
  color: var(--text);
  background: var(--surface);
}

.segmented-item.active {
  color: var(--ink-on);
  background: var(--ink);
  border-color: var(--ink);
}

@media (max-width: 560px) {
  .segmented-item {
    min-height: 38px;
    font-size: 12.5px;
  }
}
</style>
