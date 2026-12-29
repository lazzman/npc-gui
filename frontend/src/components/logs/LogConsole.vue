<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from "vue";
import { Terminal } from "lucide-vue-next";
import type { LogEntry } from "@/lib/types";
import { formatTime, levelLabel } from "@/lib/format";

const props = withDefaults(
  defineProps<{
    entries: LogEntry[];
    wrap?: boolean;
    follow?: boolean;
    showProfile?: boolean;
    profileName?: (id?: string) => string;
    emptyText?: string;
  }>(),
  {
    wrap: false,
    follow: true,
    showProfile: false,
    profileName: () => "",
    emptyText: "还没有日志。启动连接后，npc 输出会实时出现在这里。",
  },
);

const emit = defineEmits<{ "update:follow": [value: boolean] }>();
const viewport = ref<HTMLElement | null>(null);

function scrollToBottom(): void {
  const el = viewport.value;
  if (!el) return;
  el.scrollTop = el.scrollHeight;
}

defineExpose({ scrollToBottom });

function nearBottom(): boolean {
  const el = viewport.value;
  if (!el) return true;
  return el.scrollHeight - el.scrollTop - el.clientHeight < 40;
}

function onScroll(): void {
  if (!props.follow) {
    if (nearBottom()) emit("update:follow", true);
    return;
  }
  if (!nearBottom()) emit("update:follow", false);
}

watch(
  [() => props.entries, () => props.wrap],
  async () => {
    if (!props.follow) return;
    await nextTick();
    scrollToBottom();
  },
  { deep: false },
);

watch(
  () => props.follow,
  async (follow) => {
    if (follow) {
      await nextTick();
      scrollToBottom();
    }
  },
);

onMounted(() => {
  if (props.follow) scrollToBottom();
});
</script>

<template>
  <div ref="viewport" class="console" role="region" aria-label="日志内容" tabindex="0" :class="{ wrap }" @scroll="onScroll">
    <div v-if="!entries.length" class="console-empty" role="status">
      <Terminal :size="24" :stroke-width="1.5" />
      <p>{{ emptyText }}</p>
    </div>
    <div v-else class="console-lines">
      <div
        v-for="entry in entries"
        :key="(entry.profileId || '') + ':' + entry.seq"
        class="log-line"
        :class="'log-' + entry.level"
      >
        <span class="log-time mono">{{ formatTime(entry.time) }}</span>
        <span class="log-level mono">{{ levelLabel(entry.level) }}</span>
        <span v-if="showProfile" class="log-profile mono">{{
          profileName(entry.profileId)
        }}</span>
        <span class="log-text">{{ entry.text }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.console {
  height: 100%;
  min-height: 0;
  overflow: auto;
  padding: 10px 0;
  background: var(--console-bg);
  color: var(--console-text);
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.7;
}

.console-lines {
  min-width: max-content;
  padding: 2px 12px;
}

.console:focus-visible {
  outline-offset: -2px;
}

.console.wrap .console-lines {
  min-width: 0;
}

.log-line {
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 1px 4px;
  border-radius: 3px;
  white-space: nowrap;
}

.console.wrap .log-line {
  white-space: pre-wrap;
  word-break: break-word;
}

.log-line:hover {
  background: var(--surface-2);
}

.log-time {
  flex: none;
  color: var(--console-muted);
  font-size: 12px;
  padding-top: 1px;
}

.log-level {
  flex: none;
  width: 26px;
  color: var(--console-muted);
  font-size: 12px;
  padding-top: 1px;
}

.log-debug .log-level,
.log-debug .log-text {
  color: var(--text-3);
}

.log-info .log-level {
  color: var(--info);
}

.log-info .log-text {
  color: var(--console-text);
}

.log-warn .log-level,
.log-warn .log-text {
  color: var(--warn);
}

.log-error .log-level,
.log-error .log-text {
  color: var(--error);
}

.log-fatal .log-level,
.log-fatal .log-text,
.log-panic .log-level,
.log-panic .log-text {
  color: var(--error);
  font-weight: 600;
}

.log-profile {
  flex: none;
  white-space: nowrap;
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--text-2);
  font-size: 12px;
}

.log-text {
  color: var(--console-text);
  min-width: 0;
}

.console-empty {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: var(--text-2);
  font-family: var(--font-sans);
  font-size: 13px;
  text-align: center;
  padding: 30px;
}

.console-empty p {
  max-width: 420px;
  line-height: 1.6;
}

@media (max-width: 530px) {
  .console.wrap .log-line {
    flex-wrap: wrap;
    row-gap: 0;
    padding-block: 4px;
  }

  .console.wrap .log-text {
    flex-basis: 100%;
    overflow-wrap: anywhere;
  }
}
</style>
