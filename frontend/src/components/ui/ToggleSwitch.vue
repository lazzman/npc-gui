<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    modelValue: boolean;
    disabled?: boolean;
    label?: string;
    describedBy?: string;
  }>(),
  { disabled: false, label: "", describedBy: "" },
);

const emit = defineEmits<{ "update:modelValue": [value: boolean] }>();

function toggle(): void {
  if (props.disabled) return;
  emit("update:modelValue", !props.modelValue);
}
</script>

<template>
  <button
    type="button"
    role="switch"
    class="switch"
    :class="{ on: modelValue }"
    :aria-checked="modelValue"
    :aria-label="label || undefined"
    :aria-describedby="describedBy || undefined"
    :disabled="disabled"
    @click="toggle"
  >
    <span class="switch-thumb" />
  </button>
</template>

<style scoped>
.switch {
  position: relative;
  width: 38px;
  height: 22px;
  flex: none;
  padding: 0;
  border: 1.5px solid var(--border-strong);
  border-radius: 3px;
  background: var(--surface-2);
  transition:
    background var(--speed) var(--ease),
    border-color var(--speed) var(--ease);
}

.switch-thumb {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 15px;
  height: 15px;
  border-radius: 2px;
  background: var(--text-3);
  transition:
    transform var(--speed) var(--ease),
    background var(--speed) var(--ease);
}

.switch.on {
  border-color: var(--accent-btn);
  background: var(--accent-btn);
}

.switch.on .switch-thumb {
  transform: translateX(16px);
  background: var(--accent-on);
}

.switch:enabled:hover {
  border-color: var(--accent);
}

.switch:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
</style>
