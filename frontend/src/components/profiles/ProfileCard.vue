<script setup lang="ts">
import { computed, useId } from "vue";
import { ChevronRight, RotateCw } from "lucide-vue-next";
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
    expanded?: boolean;
    busy?: boolean;
  }>(),
  { expanded: false, busy: false },
);

const emit = defineEmits<{
  toggle: [trigger: HTMLButtonElement];
  start: [];
  stop: [];
  restart: [];
  edit: [];
}>();
const detailId = useId();
const active = computed(() => hasActiveProcess(props.runtime));
const transitioning = computed(() => isTransitioning(props.runtime.state));
const name = computed(() => props.profile.name || "未命名连接");

function toggle(event: MouseEvent): void {
  if (event.detail <= 1)
    emit("toggle", event.currentTarget as HTMLButtonElement);
}
</script>

<template>
  <li class="connection-item">
    <div
      class="connection-row"
      :class="{ 'is-expanded': expanded }"
      :aria-busy="busy || transitioning"
    >
      <button
        type="button"
        class="connection-trigger"
        :aria-expanded="expanded"
        :aria-controls="detailId"
        :title="name + (expanded ? ' · 收起详情' : ' · 展开详情')"
        @click="toggle"
        @dblclick="emit('edit')"
      >
        <ChevronRight class="row-chevron" :size="16" aria-hidden="true" />
        <span class="connection-name">
          <span class="row-name-line">
            <strong :class="{ ellipsis: !expanded }">{{ name }}</strong>
            <span class="protocol" title="传输协议"
              ><span class="sr-only">传输协议：</span
              >{{ connTypeLabel(profile.connType) }}</span
            >
          </span>
          <span class="row-meta">
            <span
              class="dot"
              :class="connectionTone(runtime.state)"
              aria-hidden="true"
            />
            <span>{{ stateLabel(runtime.state) }}</span>
            <span
              class="row-server"
              :class="{ ellipsis: !expanded }"
              :title="profile.server"
              ><span class="sr-only">服务器：</span>{{ profile.server }}</span
            >
          </span>
        </span>
        <span
          v-if="!expanded && runtime.state === 'error' && runtime.lastError"
          class="row-failure ellipsis"
          :title="runtime.lastError"
          >{{
            /timeout|deadline/i.test(runtime.lastError)
              ? "连接超时"
              : runtime.lastError
          }}</span
        >
        <span
          v-else-if="!expanded && runtime.startedAt && active"
          class="uptime"
          >{{ formatDuration(runtime.startedAt, now) }}</span
        >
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
    </div>
    <div :id="detailId" :hidden="!expanded" class="connection-detail-slot">
      <slot v-if="expanded" />
    </div>
  </li>
</template>

<style scoped>
.connection-item {
  --connection-gutter: 18px;
  --connection-gap: 12px;
  min-width: 0;
  border-bottom: 1px solid var(--border-soft);
}
.connection-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 76px;
  padding-right: var(--connection-gutter);
  background: var(--surface);
}
.connection-row:hover {
  background: var(--surface-hover);
}
.connection-row:focus-within .row-chevron,
.connection-trigger:hover .row-chevron {
  color: var(--text);
}
.connection-row.is-expanded {
  background: var(--selected-bg);
}
.is-expanded .row-meta,
.is-expanded .protocol {
  color: var(--selected-muted);
}
.is-expanded .row-name-line strong,
.is-expanded .row-server {
  white-space: normal;
  overflow-wrap: anywhere;
}
.is-expanded .row-meta {
  align-items: baseline;
}
.is-expanded .row-meta .dot {
  align-self: flex-start;
  margin-top: 5px;
}
.is-expanded .row-chevron {
  transform: rotate(90deg);
}
.connection-trigger {
  display: flex;
  align-items: center;
  gap: var(--connection-gap);
  min-height: 76px;
  min-width: 0;
  flex: 1;
  padding: 10px 0 10px var(--connection-gutter);
  border: 0;
  background: none;
  text-align: left;
  scroll-margin-top: 12px;
}
.connection-trigger:focus-visible {
  outline-offset: -3px;
}
.connection-detail-slot {
  padding: 14px var(--connection-gutter) 18px
    calc(var(--connection-gutter) + 16px + var(--connection-gap));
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
.row-name-line {
  align-items: baseline;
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
.row-server {
  min-width: 0;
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
@media (prefers-reduced-motion: no-preference) {
  .row-chevron {
    transition: transform var(--speed) var(--ease);
  }
}
@media (max-width: 900px) {
  .uptime,
  .row-failure {
    display: none;
  }
}
@media (max-width: 480px) {
  .connection-item {
    --connection-gutter: 12px;
    --connection-gap: 8px;
  }
  .connection-row {
    min-height: 68px;
    gap: 6px;
  }
  .connection-trigger {
    min-height: 68px;
  }
  .connection-detail-slot {
    padding-left: var(--connection-gutter);
  }
  .is-expanded .row-meta {
    flex-wrap: wrap;
    row-gap: 3px;
  }
  .is-expanded .row-server {
    flex-basis: 100%;
    line-height: 1.5;
    border: 0;
    padding-left: 0;
  }
  .is-restart span {
    display: none;
  }
}
</style>
