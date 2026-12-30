<script setup lang="ts">
import { computed } from "vue";
import { ChevronRight, Cable, RotateCw } from "lucide-vue-next";
import type { Profile, RuntimeInfo } from "@/lib/types";
import { connTypeLabel, formatDuration, stateLabel } from "@/lib/format";
import {
  connectionTone,
  hasActiveProcess,
  isTransitioning,
} from "@/lib/connection-filter";
import ToggleSwitch from "@/components/ui/ToggleSwitch.vue";

const props = withDefaults(
  defineProps<{
    profile: Profile;
    runtime: RuntimeInfo;
    now: number;
    selected?: boolean;
    busy?: boolean;
  }>(),
  { selected: false, busy: false },
);

const emit = defineEmits<{
  select: [];
  start: [];
  stop: [];
  restart: [];
  edit: [];
}>();
const active = computed(() => hasActiveProcess(props.runtime));
const transitioning = computed(() => isTransitioning(props.runtime.state));
const name = computed(() => props.profile.name || "未命名连接");
</script>

<template>
  <article
    class="connection-row"
    :class="{ 'is-selected': selected }"
    :aria-busy="busy || transitioning"
  >
    <button
      type="button"
      class="connection-select"
      :aria-pressed="selected"
      :title="name"
      @click="emit('select')"
      @dblclick="emit('edit')"
    >
      <Cable
        class="row-icon"
        :size="20"
        :stroke-width="1.6"
        aria-hidden="true"
      />
      <span class="connection-name">
        <span class="row-name-line"
          ><strong class="ellipsis">{{ name }}</strong
          ><span class="protocol">{{
            connTypeLabel(profile.connType)
          }}</span></span
        >
        <span class="row-meta"
          ><span
            class="dot"
            :class="connectionTone(runtime.state)"
            aria-hidden="true"
          /><span>{{ stateLabel(runtime.state) }}</span
          ><span class="ellipsis" :title="profile.server">{{
            profile.server
          }}</span></span
        >
      </span>
      <span
        v-if="runtime.state === 'error' && runtime.lastError"
        class="row-failure ellipsis"
        :title="runtime.lastError"
        >{{
          /timeout|deadline/i.test(runtime.lastError)
            ? "连接超时"
            : runtime.lastError
        }}</span
      >
      <span v-else-if="runtime.startedAt && active" class="uptime">{{
        formatDuration(runtime.startedAt, now)
      }}</span>
      <ChevronRight class="row-chevron" :size="15" aria-hidden="true" />
    </button>
    <button
      v-if="active && runtime.pendingRestart"
      class="btn btn-ghost btn-sm mini-btn is-restart"
      :aria-label="'重启' + name + '以应用配置'"
      title="配置已变更，重启以应用新配置"
      type="button"
      :disabled="busy || transitioning"
      @click="emit('restart')"
    >
      <RotateCw :size="13" aria-hidden="true" /> <span>待重启</span>
    </button>
    <ToggleSwitch
      :model-value="active"
      :disabled="busy || transitioning"
      :label="name + '运行开关'"
      @update:model-value="active ? emit('stop') : emit('start')"
    />
  </article>
</template>

<style scoped>
.connection-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 76px;
  padding-right: 18px;
  border-bottom: 1px solid var(--border-soft);
  background: var(--surface);
}
.connection-row:hover {
  background: var(--surface-hover);
}
.connection-row:focus-within .row-chevron,
.connection-select:hover .row-chevron {
  color: var(--text);
}
.connection-row.is-selected {
  background: var(--selected-bg);
}
.connection-row.is-selected .row-meta,
.connection-row.is-selected .protocol {
  color: var(--selected-muted);
}
.connection-select {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 75px;
  min-width: 0;
  flex: 1;
  padding: 10px 0 10px 18px;
  border: 0;
  background: none;
  text-align: left;
}
.connection-select:focus-visible {
  outline-offset: -3px;
}
.row-icon {
  flex: none;
  color: var(--text-3);
}
.connection-name {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}
.row-name-line,
.row-meta {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
}
.row-name-line strong {
  font-size: 14.5px;
  font-weight: 620;
}
.protocol,
.row-meta,
.uptime,
.row-chevron {
  font-size: 12px;
  color: var(--text-3);
}
.protocol,
.uptime,
.row-chevron {
  flex: none;
}
.row-meta {
  white-space: nowrap;
}
.row-meta .dot {
  width: 7px;
  height: 7px;
}
.row-meta .ellipsis {
  border-left: 1px solid var(--border);
  padding-left: 8px;
  line-height: 1.15;
}
.ellipsis {
  min-width: 0;
}
.is-restart {
  color: var(--warn);
  padding-inline: 5px;
}
.row-failure {
  max-width: 22%;
  font-size: 12px;
  color: var(--text-3);
}
@media (max-width: 1180px) {
  .uptime,
  .row-failure {
    display: none;
  }
}
@media (max-width: 480px) {
  .connection-row {
    min-height: 68px;
    padding-right: 12px;
    gap: 6px;
  }
  .connection-select {
    padding-left: 12px;
    min-height: 67px;
    gap: 8px;
  }
  .row-icon {
    display: none;
  }
  .is-restart span {
    display: none;
  }
}
</style>
