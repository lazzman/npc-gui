<script setup lang="ts">
import { computed, ref } from "vue";
import {
  ArrowUpRight,
  Check,
  Copy,
  Download,
  FileSearch,
  FolderOpen,
  ShieldAlert,
  ShieldCheck,
  X,
} from "lucide-vue-next";
import type { BinaryInfo } from "@/lib/types";
import { useAppStore } from "@/stores/app";
import { formatBytes, formatPercent } from "@/lib/format";
import ProgressBar from "@/components/ui/ProgressBar.vue";

const props = defineProps<{
  mirror: string;
  saveMirror?: (value: string) => Promise<boolean>;
}>();
const emit = defineEmits<{ "update:mirror": [value: string] }>();

const app = useAppStore();
const candidates = ref<BinaryInfo[]>([]);
const shaCopied = ref(false);

const binary = computed(() => app.binary);
const progress = computed(() => app.binaryProgress);
const hasBinary = computed(() => Boolean(binary.value?.path));

async function detect(): Promise<void> {
  const items = await app.detectNpcBinaries();
  candidates.value = items;
  app.toast(
    items.length ? "success" : "warn",
    items.length
      ? "找到 " + items.length + " 个 npc"
      : "没有找到 npc，请手动选择",
  );
}

async function choose(): Promise<void> {
  await app.pickNpcBinary();
}

async function persistMirrorIfChanged(): Promise<boolean> {
  const nextMirror = props.mirror.trim();
  const savedMirror = (app.settings.downloadMirror || "").trim();
  if (nextMirror === savedMirror) return true;
  if (props.saveMirror) {
    return props.saveMirror(nextMirror);
  }
  const result = await app.patchSettings({ downloadMirror: nextMirror });
  if (!result.ok) {
    app.toast("error", "保存下载加速前缀失败", result.message);
    return false;
  }
  return true;
}

async function copySha(sha: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(sha);
    shaCopied.value = true;
    app.toast("success", "SHA-256 校验值已复制");
    window.setTimeout(() => {
      shaCopied.value = false;
    }, 2000);
  } catch {
    app.toast("warn", "无法访问剪贴板");
  }
}

async function download(): Promise<void> {
  if (!(await persistMirrorIfChanged())) return;
  await app.downloadNpc();
}

async function useCandidate(item: BinaryInfo): Promise<void> {
  await app.setNpcBinary(item.path);
}

function sourceLabel(item: BinaryInfo): string {
  if (item.managed) return "GUI 下载";
  return item.source || "本地文件";
}

function onMirrorInput(event: Event): void {
  emit("update:mirror", (event.target as HTMLInputElement).value);
}
</script>

<template>
  <section class="panel npc-panel">
    <div class="panel-head">
      <div class="row">
        <div class="npc-mark" :class="{ ready: hasBinary }">
          <ShieldCheck :size="20" />
        </div>
        <div>
          <h2 class="section-title">NPC 核心</h2>
          <p class="section-desc">
            从上游 djylb/nps 获取 npc，或使用已有的可执行文件。
          </p>
        </div>
      </div>
      <div class="row">
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          @click="app.openNpcReleasePage"
        >
          <ArrowUpRight :size="12" /> 上游 Releases
        </button>
      </div>
    </div>

    <div v-if="binary" class="binary-current">
      <div class="binary-version">
        <span class="badge badge-ok"
          ><Check :size="11" /> v{{ binary.version }}</span
        >
        <span class="mono subtle small"
          >core {{ binary.coreVersion || "unknown" }}</span
        >
        <span v-if="binary.managed" class="badge badge-info">GUI 管理</span>
        <span v-else class="badge">{{ binary.source || "本地" }}</span>
      </div>
      <div class="binary-path mono ellipsis" :title="binary.path">
        {{ binary.path }}
      </div>
      <div v-if="binary.sha256" class="binary-sha">
        <span class="mono" :title="binary.sha256"
          >sha256 {{ binary.sha256.slice(0, 16) }}…</span
        >
        <button
          class="sha-copy"
          type="button"
          aria-label="复制完整 SHA-256"
          title="复制完整 SHA-256"
          @click="copySha(binary.sha256)"
        >
          <Check v-if="shaCopied" :size="12" />
          <Copy v-else :size="12" />
          <span>{{ shaCopied ? "已复制" : "复制" }}</span>
        </button>
      </div>
      <div class="binary-actions">
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          :disabled="app.binaryDownloading"
          @click="detect"
        >
          <FileSearch :size="13" /> 重新检测
        </button>
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          :disabled="app.binaryDownloading"
          @click="choose"
        >
          <FolderOpen :size="13" /> 选择文件
        </button>
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          :disabled="app.binaryDownloading"
          @click="download"
        >
          <span v-if="app.binaryDownloading" class="spinner" />
          <Download v-else :size="13" />
          下载最新版
        </button>
      </div>
    </div>

    <div v-else class="binary-missing">
      <ShieldAlert :size="20" />
      <div>
        <strong>还没有可用的 npc</strong>
        <p>下载官方最新版，或选择一个已经在使用的 npc 可执行文件。</p>
      </div>
      <div class="row">
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          :disabled="app.binaryDownloading"
          @click="detect"
        >
          <FileSearch :size="13" /> 自动检测
        </button>
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          :disabled="app.binaryDownloading"
          @click="choose"
        >
          <FolderOpen :size="13" /> 选择文件
        </button>
        <button
          class="btn btn-primary btn-sm"
          type="button"
          :disabled="app.binaryDownloading"
          @click="download"
        >
          <span v-if="app.binaryDownloading" class="spinner" />
          <Download v-else :size="13" />
          下载最新版
        </button>
      </div>
    </div>

    <div v-if="app.binaryDownloading" class="download-block">
      <div class="download-row">
        <span>{{ progress?.stage || "下载 npc" }}</span>
        <span class="mono">{{ formatPercent(progress?.percent) }}</span>
      </div>
      <ProgressBar
        :value="progress?.percent || 0"
        :indeterminate="!(progress?.total)"
        :height="5"
        :label="progress?.stage || '下载 npc 进度'"
      />
      <div class="download-row meta">
        <span class="mono"
          >{{ formatBytes(progress?.received) }} /
          {{ formatBytes(progress?.total) }}</span
        >
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          @click="app.cancelNpcDownload"
        >
          <X :size="12" /> 取消
        </button>
      </div>
    </div>

    <div class="mirror-row">
      <label class="label" for="npc-mirror">下载加速前缀</label>
      <input
        id="npc-mirror"
        class="input mono"
        :value="props.mirror"
        placeholder="可选，例如 https://ghfast.top/"
        spellcheck="false"
        @input="onMirrorInput"
        @blur="persistMirrorIfChanged"
        @keydown.enter="persistMirrorIfChanged"
      />
      <span class="hint"
        >仅作用于 GitHub 下载链接；留空直连，失焦、回车或点击下载时自动保存。</span
      >
    </div>

    <div v-if="candidates.length" class="candidates">
      <div class="candidates-title">
        <span class="label">已检测到的文件</span>
        <span class="subtle small">点击切换</span>
      </div>
      <button
        v-for="item in candidates"
        :key="item.path"
        class="candidate-row"
        type="button"
        :class="{ selected: item.path === binary?.path }"
        @click="useCandidate(item)"
      >
        <span class="candidate-dot" />
        <span class="candidate-main">
          <span class="mono">{{ item.path }}</span>
          <small
            >{{ sourceLabel(item) }} · v{{ item.version || "?" }} · core
            {{ item.coreVersion || "?" }}</small
          >
        </span>
        <Check v-if="item.path === binary?.path" :size="14" class="check" />
      </button>
    </div>
  </section>
</template>

<style scoped>
.npc-panel {
  padding: 19px;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.npc-mark {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  color: var(--text-2);
}

.npc-mark.ready {
  color: var(--ok);
  background: var(--bg-soft);
  border-color: var(--border-strong);
}

.binary-current {
  margin-top: 16px;
  padding: 14px 0;
  border-top: 1px solid var(--border-soft);
  border-bottom: 1px solid var(--border-soft);
}

.binary-version {
  display: flex;
  align-items: center;
  gap: 7px;
  flex-wrap: wrap;
}

.binary-path {
  margin-top: 8px;
  color: var(--text-2);
  font-size: 12px;
}

.binary-sha {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
  color: var(--text-3);
  font-size: 12px;
}

.sha-copy {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 28px;
  padding: 2px 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
}

.sha-copy:hover {
  background: var(--surface-2);
  color: var(--text);
}

.binary-actions {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-top: 11px;
  flex-wrap: wrap;
}

.binary-missing {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 16px -19px 0;
  padding: 14px 19px;
  border-top: 1px solid var(--warn-border);
  border-bottom: 1px solid var(--warn-border);
  background: var(--warn-soft);
  color: var(--warn);
}

.binary-missing > div:nth-child(2) {
  flex: 1;
}

.binary-missing strong {
  font-size: 12px;
}

.binary-missing p {
  margin-top: 2px;
  color: var(--text-2);
  font-size: 12px;
}

.download-block {
  margin-top: 12px;
  padding: 12px 0 0;
  border-top: 1px solid var(--border-soft);
}

.download-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;
  color: var(--text-2);
}

.download-row + .progress {
  margin-top: 7px;
}

.download-row.meta {
  margin-top: 7px;
  color: var(--text-3);
  font-size: 12px;
}

.mirror-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 14px;
}

.mirror-row .label {
  font-size: 12px;
}

.mirror-row .input {
  min-height: 34px;
  font-size: 12px;
}

.candidates {
  margin-top: 13px;
  border-top: 1px solid var(--border-soft);
  padding-top: 11px;
}

.candidates-title {
  display: flex;
  justify-content: space-between;
  margin-bottom: 5px;
}

.candidate-row {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 8px;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text);
  text-align: left;
}

.candidate-row:hover {
  background: var(--surface-2);
}

.candidate-row.selected {
  border-color: var(--border);
  background: var(--surface-2);
}

.candidate-dot {
  width: 5px;
  height: 5px;
  flex: none;
  border-radius: 50%;
  background: var(--text-4);
}

.candidate-row.selected .candidate-dot {
  background: var(--ok);
}

.candidate-main {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  flex: 1;
}

.candidate-main .mono {
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.candidate-main small {
  color: var(--text-3);
  font-size: 12px;
}

.check {
  color: var(--ok);
  flex: none;
}
</style>
