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
  display: inline-flex;
  align-items: center;
  width: 36px;
  height: 22px;
  flex: none;
  padding: 2px;
  border: 1px solid var(--switch-off);
  border-radius: 11px;
  background: var(--switch-off);
  transition:
    background var(--speed) var(--ease),
    border-color var(--speed) var(--ease);
}

.switch::before {
  content: "";
  position: absolute;
  inset: -5px -2px;
}

.switch-thumb {
  display: block;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--surface);
  transition:
    transform var(--speed) var(--ease),
    background var(--speed) var(--ease);
}

.switch.on {
  border-color: var(--ink);
  background: var(--ink);
}

.switch.on .switch-thumb {
  transform: translateX(14px);
  background: var(--ink-on);
}

.switch:enabled:hover {
  border-color: var(--accent);
}
.switch:enabled:active .switch-thumb {
  scale: 0.9;
}
.switch:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

@media (forced-colors: active) {
  .switch,
  .switch.on {
    border-color: ButtonText;
  }
  .switch-thumb {
    border: 2px solid ButtonText;
  }
}
</style>
