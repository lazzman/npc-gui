<script setup lang="ts">
import { computed } from "vue";
import { stateLabel } from "@/lib/format";
import { connectionTone } from "@/lib/connection-filter";
import type { RunState } from "@/lib/types";

const props = withDefaults(
  defineProps<{
    state?: RunState;
    label?: string;
    showDot?: boolean;
    compact?: boolean;
  }>(),
  { state: "stopped", label: "", showDot: true, compact: false },
);

const tone = computed(() => {
  switch (props.state) {
    case "online":
      return "ok";
    case "starting":
    case "running":
    case "reconnecting":
      return "warn";
    case "error":
      return "error";
    case "stopping":
      return "info";
    default:
      return "muted";
  }
});
</script>

<template>
  <span class="status" :class="['status-' + tone, { compact }]">
    <span v-if="showDot" class="dot" :class="connectionTone(state)" />
    <span>{{ label || stateLabel(state) }}</span>
  </span>
</template>

<style scoped>
.status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 24px;
  padding: 0 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  color: var(--text-2);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.status.compact {
  height: 22px;
  padding: 0 7px;
  font-size: 12px;
}

.status-ok {
  color: var(--ok);
  border-color: var(--ok-border);
  background: var(--ok-soft);
}

.status-warn {
  color: var(--warn);
  border-color: var(--warn-border);
  background: var(--warn-soft);
}

.status-error {
  color: var(--error);
  border-color: var(--error-border);
  background: var(--error-soft);
}

.status-info {
  color: var(--info);
  border-color: var(--info-border);
  background: var(--info-soft);
}

.status-muted {
  color: var(--text-3);
  border-color: var(--border);
  background: var(--surface-2);
}

.status :deep(.dot) {
  width: 6px;
  height: 6px;
}
</style>
