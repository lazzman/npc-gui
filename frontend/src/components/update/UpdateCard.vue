<script setup lang="ts">
import { computed, ref, watch } from "vue";
import {
  ArrowRight,
  ArrowUpRight,
  Check,
  CheckCircle2,
  Download,
  ExternalLink,
  FileText,
  RefreshCw,
  RotateCw,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
  X,
} from "lucide-vue-next";
import { useAppStore } from "@/stores/app";
import { useRuntimesStore } from "@/stores/runtimes";
import {
  compareSemver,
  formatBytes,
  formatDateTime,
  formatEta,
  formatPercent,
  formatSpeed,
} from "@/lib/format";
import ProgressBar from "@/components/ui/ProgressBar.vue";
import ModalDialog from "@/components/ui/ModalDialog.vue";

interface NoteBlock {
  type: "heading" | "item" | "text";
  text: string;
}

const app = useAppStore();
const runtimes = useRuntimesStore();
const notesOpen = ref(false);
const applyOpen = ref(false);
const applyBackendRequiresStop = ref(false);

const state = computed(() => app.update.state);
const progress = computed(() => app.activeUpdateProgress);
const latest = computed(() => app.update.latest);
const available = computed(() => state.value === "available");
const ready = computed(() => state.value === "ready");
const downloading = computed(() => state.value === "downloading");
const checking = computed(() => state.value === "checking");
const applying = computed(() => state.value === "applying");
const disabled = computed(() => state.value === "disabled");
const failed = computed(() => state.value === "error");

const targetVersion = computed(
  () => app.update.stagedVersion || latest.value?.version || "",
);
const hasDownloadableAsset = computed(() => app.canDownloadUpdate);
const canRetryDownload = computed(
  () =>
    failed.value &&
    app.canDownloadUpdate &&
    compareSemver(latest.value?.version, app.version) > 0,
);
const canceling = computed(() => app.updateCanceling);

const rawStageIndex = computed(() => {
  const stage = progress.value?.stage || "";
  if (stage.includes("解压")) return 2;
  if (stage.includes("校验")) return 1;
  return 0;
});

const peakStageIndex = ref(0);
watch(
  () => [downloading.value, canceling.value, rawStageIndex.value] as const,
  ([isDownloading, isCanceling, idx]) => {
    if (!isDownloading) {
      peakStageIndex.value = 0;
      return;
    }
    if (!isCanceling) {
      peakStageIndex.value = idx;
    }
  },
  { immediate: true },
);

const stageIndex = computed(() =>
  canceling.value ? peakStageIndex.value : rawStageIndex.value,
);

const isTransferStage = computed(
  () =>
    !canceling.value &&
    stageIndex.value === 0 &&
    (progress.value?.total ?? 0) > 0,
);
const isIndeterminate = computed(() => !isTransferStage.value);

const downloadSpeedText = computed(() =>
  !canceling.value && stageIndex.value === 0
    ? formatSpeed(progress.value?.bytesPerSec)
    : "",
);
const downloadEtaText = computed(() =>
  isTransferStage.value
    ? formatEta(
        progress.value?.received,
        progress.value?.total,
        progress.value?.bytesPerSec,
      )
    : "",
);
const transferBytesText = computed(() => {
  const p = progress.value;
  if (canceling.value) return "正在取消下载并清理临时文件…";
  if (!p) return "等待服务器响应…";
  if (stageIndex.value === 1) return "正在核对安装包 SHA-256 摘要…";
  if (stageIndex.value === 2) return "正在解压并准备更新程序…";
  if (p.total > 0) {
    return `${formatBytes(p.received)} / ${formatBytes(p.total)}`;
  }
  if (p.received > 0) return `已下载 ${formatBytes(p.received)}`;
  return "正在建立连接…";
});

const progressHeadline = computed(() => {
  if (canceling.value) return "取消中";
  if (stageIndex.value === 1) return "校验中";
  if (stageIndex.value === 2) return "解压中";
  if (!isTransferStage.value) {
    return (progress.value?.received ?? 0) > 0 ? "下载中" : "连接中";
  }
  return formatPercent(progress.value?.percent);
});

const statusText = computed(() => {
  switch (state.value) {
    case "checking":
      return "正在查询 GitHub Releases 最新版本…";
    case "available":
      if (!latest.value?.version) return "有新版本可用";
      return hasDownloadableAsset.value
        ? `发现新版本 v${latest.value.version}，支持应用内一键下载更新`
        : `发现新版本 v${latest.value.version}，当前平台需手动下载`;
    case "downloading":
      if (canceling.value) return "正在取消更新下载…";
      return progress.value?.stage
        ? `正在执行：${progress.value.stage}`
        : "正在下载更新包";
    case "ready":
      return `v${targetVersion.value} 已下载并校验通过，点击「重启并更新」生效`;
    case "applying":
      return "正在停止连接并替换应用文件，即将自动重启…";
    case "error":
      return app.update.error || "更新检查或下载失败";
    case "disabled":
      return "开发构建默认不联网检查更新";
    default:
      return "当前已是最新版本";
  }
});

const tone = computed(() => {
  if (failed.value) return "error";
  if (ready.value || state.value === "idle") return "ok";
  if (available.value || applying.value) return "warn";
  if (downloading.value) return "accent";
  return "info";
});

const rawNotes = computed(
  () => latest.value?.notes?.trim() || "该版本没有提供更新说明。",
);

function parseReleaseNotes(text: string): NoteBlock[] {
  const lines = text
    .split(/\r?\n/)
    .map((rawLine) => rawLine.trim())
    .filter(Boolean);
  const blocks: NoteBlock[] = [];
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    if (/^#{1,4}\s+/.test(line)) {
      blocks.push({ type: "heading", text: line.replace(/^#{1,4}\s+/, "") });
    } else if (/^[-*•]\s+/.test(line)) {
      blocks.push({ type: "item", text: line.replace(/^[-*•]\s+/, "") });
    } else {
      const next = lines[i + 1] || "";
      const isShortSectionLabel =
        line.length <= 24 &&
        !/[。！？.!?]$/.test(line) &&
        /^[-*•]\s+/.test(next);
      blocks.push({
        type: isShortSectionLabel ? "heading" : "text",
        text: line,
      });
    }
  }
  return blocks;
}

const noteBlocks = computed(() => parseReleaseNotes(rawNotes.value));
const previewNoteBlocks = computed(() => noteBlocks.value.slice(0, 6));
const isLongNotes = computed(
  () => noteBlocks.value.length > 6 || rawNotes.value.length > 260,
);

const shortSha = computed(() => {
  const sha = latest.value?.sha256 || "";
  if (sha.length < 16) return sha;
  return `${sha.slice(0, 8)}…${sha.slice(-6)}`;
});

const pipelineSteps = [
  { id: 0, label: "下载安装包" },
  { id: 1, label: "SHA-256 校验" },
  { id: 2, label: "解压暂存" },
];

function openNotes(): void {
  notesOpen.value = true;
}

const applyNeedsStop = computed(
  () => runtimes.runningCount > 0 || applyBackendRequiresStop.value,
);

const applyDialogSubtitle = computed(() => {
  if (runtimes.runningCount > 0) {
    return "将先停止 " + runtimes.runningCount + " 个正在运行的连接。";
  }
  if (applyBackendRequiresStop.value) {
    return "检测到后台仍有运行中的连接，更新前将先停止它们。";
  }
  return "当前没有运行中的连接，将直接重启并安装更新。";
});

function closeApplyDialog(): void {
  applyOpen.value = false;
  applyBackendRequiresStop.value = false;
}

function requestApply(): void {
  if (runtimes.runningCount > 0) {
    applyBackendRequiresStop.value = false;
    applyOpen.value = true;
    return;
  }
  void app.applyUpdate(false, () => {
    applyBackendRequiresStop.value = true;
    applyOpen.value = true;
  });
}

async function apply(): Promise<void> {
  const stopAll = applyNeedsStop.value;
  closeApplyDialog();
  await app.applyUpdate(stopAll, () => {
    applyBackendRequiresStop.value = true;
    applyOpen.value = true;
  });
}

async function check(): Promise<void> {
  await app.checkUpdate(true);
}

async function download(): Promise<void> {
  await app.downloadUpdate();
}

function openManualDownload(): void {
  if (latest.value?.releaseUrl) {
    void app.openExternal(latest.value.releaseUrl);
    return;
  }
  void app.openReleasePage();
}
</script>

<template>
  <section class="panel update-card">
    <div class="update-head">
      <div class="update-mark" :class="'tone-' + tone">
        <RotateCw
          v-if="applying || checking"
          :size="19"
          class="spin-slow"
          aria-hidden="true"
        />
        <Download
          v-else-if="available || downloading"
          :size="19"
          aria-hidden="true"
        />
        <CheckCircle2
          v-else-if="state === 'idle' || ready"
          :size="19"
          aria-hidden="true"
        />
        <ShieldAlert
          v-else-if="failed || disabled"
          :size="19"
          aria-hidden="true"
        />
        <Sparkles v-else :size="19" aria-hidden="true" />
      </div>

      <div class="update-copy">
        <div class="row update-title-row">
          <h2 class="section-title">客户端更新</h2>
          <span class="badge mono" :class="'badge-' + tone">v{{ app.version }}</span>
          <span
            v-if="targetVersion && (available || downloading || ready || applying)"
            class="version-jump mono"
          >
            <ArrowRight :size="12" aria-hidden="true" />
            <span>v{{ targetVersion }}</span>
          </span>
          <span v-if="ready" class="badge badge-ok">待重启安装</span>
          <span v-else-if="downloading" class="badge badge-accent">更新下载中</span>
        </div>
        <p class="section-desc" role="status" aria-live="polite">
          {{ statusText }}
        </p>
      </div>

      <div class="update-actions">
        <button
          class="btn btn-secondary btn-sm"
          type="button"
          :disabled="disabled || downloading || checking || applying"
          @click="check"
        >
          <span v-if="checking" class="spinner" />
          <RefreshCw v-else :size="13" aria-hidden="true" />
          检查更新
        </button>
        <button
          v-if="disabled"
          class="btn btn-ghost btn-sm"
          type="button"
          @click="app.openReleasePage"
        >
          GitHub <ArrowUpRight :size="12" aria-hidden="true" />
        </button>
      </div>
    </div>

    <div v-if="disabled" class="update-drawer dev-note">
      <FileText :size="15" aria-hidden="true" />
      <div>
        <strong>当前是本地开发构建</strong>
        <p>
          通过 GitHub Actions 推送构建并发布的版本会自动绑定仓库，支持应用内检查、下载进度展示与无感重启更新。
        </p>
      </div>
    </div>

    <div v-else-if="checking" class="update-drawer checking-state">
      <div class="checking-row">
        <span>正在连接 GitHub Releases 获取最新发布元数据…</span>
        <span class="mono subtle">{{ app.appInfo?.repo || "" }}</span>
      </div>
      <ProgressBar indeterminate tone="info" :height="6" label="正在检查客户端更新" />
    </div>

    <div v-else-if="available && latest" class="update-drawer update-available">
      <div class="available-top">
        <div>
          <div class="available-version">
            <strong class="mono">v{{ latest.version }}</strong>
            <span v-if="latest.publishedAt" class="subtle small">
              {{ formatDateTime(latest.publishedAt) }} 发布
            </span>
          </div>
          <p class="available-name">{{ latest.name || "NPC GUI 新版本" }}</p>
        </div>
        <div class="available-meta">
          <span v-if="latest.assetSize" class="mono">{{
            formatBytes(latest.assetSize)
          }}</span>
          <span v-if="latest.assetSize && latest.assetName" class="dot-sep" />
          <span v-if="latest.assetName" class="mono">{{ latest.assetName }}</span>
          <span v-if="shortSha" class="sha-chip mono" :title="'SHA-256: ' + latest.sha256">
            <ShieldCheck :size="11" aria-hidden="true" />
            {{ shortSha }}
          </span>
        </div>
      </div>

      <div class="release-notes" :class="{ 'has-more': isLongNotes }">
        <template v-for="(block, idx) in previewNoteBlocks" :key="idx">
          <h3 v-if="block.type === 'heading'" class="note-heading">
            {{ block.text }}
          </h3>
          <div v-else-if="block.type === 'item'" class="note-item">
            <span class="note-bullet" aria-hidden="true" />
            <span>{{ block.text }}</span>
          </div>
          <p v-else class="note-text">{{ block.text }}</p>
        </template>
      </div>

      <div v-if="!hasDownloadableAsset" class="asset-missing">
        <ShieldAlert :size="14" aria-hidden="true" />
        <span v-if="!latest.assetName || !latest.downloadUrl">当前发布尚未包含 {{ app.appInfo?.os }}/{{ app.appInfo?.arch }} 平台的安装包，请稍后重试或前往 GitHub 手动下载。</span>
        <span v-else>当前发布缺少有效的 SHA-256 校验摘要，为确保安全已停用自动下载，请前往 GitHub 手动核验下载。</span>
      </div>

      <div class="available-actions">
        <button
          v-if="isLongNotes"
          class="btn btn-ghost btn-sm"
          type="button"
          @click="openNotes"
        >
          <FileText :size="13" aria-hidden="true" /> 完整更新说明
        </button>
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          @click="openManualDownload"
        >
          <ExternalLink :size="13" aria-hidden="true" /> GitHub Release
        </button>
        <span class="grow" />
        <button
          v-if="hasDownloadableAsset"
          class="btn btn-primary btn-sm"
          type="button"
          @click="download"
        >
          <Download :size="13" aria-hidden="true" /> 下载并准备更新
        </button>
        <button
          v-else
          class="btn btn-secondary btn-sm"
          type="button"
          @click="openManualDownload"
        >
          <ExternalLink :size="13" aria-hidden="true" /> 前往 GitHub 下载
        </button>
      </div>
    </div>

    <div v-else-if="downloading" class="update-drawer download-state">
      <ol class="stage-stepper" aria-label="更新阶段">
        <li
          v-for="step in pipelineSteps"
          :key="step.id"
          class="stage-step"
          :class="{
            'is-done': step.id < stageIndex,
            'is-active': step.id === stageIndex,
          }"
        >
          <span class="stage-index mono" aria-hidden="true">
            <Check v-if="step.id < stageIndex" :size="11" :stroke-width="2.6" />
            <template v-else>{{ step.id + 1 }}</template>
          </span>
          <span>{{ step.label }}</span>
        </li>
      </ol>

      <div class="download-row">
        <div class="download-stage-label">
          <strong>{{ progress?.stage || "下载更新" }}</strong>
          <span v-if="latest?.assetName" class="mono subtle">{{ latest.assetName }}</span>
        </div>
        <span class="download-percent mono">{{ progressHeadline }}</span>
      </div>

      <ProgressBar
        :value="progress?.percent || 0"
        :indeterminate="isIndeterminate"
        tone="accent"
        :height="8"
        :label="progress?.stage || '更新下载进度'"
      />

      <div class="download-meta">
        <div class="download-telemetry mono">
          <span>{{ transferBytesText }}</span>
          <template v-if="downloadSpeedText">
            <span class="dot-sep" aria-hidden="true" />
            <span>{{ downloadSpeedText }}</span>
          </template>
          <template v-if="downloadEtaText">
            <span class="dot-sep" aria-hidden="true" />
            <span>{{ downloadEtaText }}</span>
          </template>
        </div>
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          :disabled="canceling"
          @click="app.cancelUpdate"
        >
          <span v-if="canceling" class="spinner" />
          <X v-else :size="12" aria-hidden="true" />
          {{ canceling ? "正在取消…" : "取消下载" }}
        </button>
      </div>
    </div>

    <div v-else-if="ready" class="update-drawer update-ready">
      <div class="ready-mark">
        <ShieldCheck :size="18" aria-hidden="true" />
      </div>
      <div class="ready-copy">
        <div class="row ready-title-row">
          <strong>v{{ targetVersion }} 已准备就绪</strong>
          <span class="badge badge-ok">SHA-256 已校验</span>
        </div>
        <p>
          点击「重启并更新」即可替换并启动新版本，如替换失败会尝试恢复旧版本。
          <span v-if="runtimes.runningCount > 0">
            当前有 {{ runtimes.runningCount }} 个连接运行中，更新前会先安全停止。
          </span>
          <span v-else>所有连接档案、密钥和日志均会保留。</span>
        </p>
      </div>
      <div class="row ready-actions">
        <button
          class="btn btn-ghost btn-sm"
          type="button"
          @click="app.discardUpdate"
        >
          放弃
        </button>
        <button
          class="btn btn-primary btn-sm"
          type="button"
          @click="requestApply"
        >
          <RotateCw :size="13" aria-hidden="true" /> 重启并更新
        </button>
      </div>
    </div>

    <div v-else-if="applying" class="update-drawer applying-state">
      <div class="checking-row">
        <strong>正在应用 v{{ targetVersion }} 更新…</strong>
        <span class="subtle small">请勿强制结束进程，应用将自动重启</span>
      </div>
      <ProgressBar indeterminate tone="warn" :height="6" label="正在应用更新" />
    </div>

    <div v-else-if="failed" class="update-drawer update-error">
      <ShieldAlert :size="16" class="error-icon" aria-hidden="true" />
      <div class="error-copy">
        <p>{{ app.update.error || "更新失败" }}</p>
        <div class="row wrap">
          <button
            v-if="canRetryDownload"
            class="btn btn-primary btn-sm"
            type="button"
            @click="download"
          >
            <Download :size="13" aria-hidden="true" /> 重试下载
          </button>
          <button class="btn btn-secondary btn-sm" type="button" @click="check">
            <RefreshCw :size="12" aria-hidden="true" /> 重新检查
          </button>
          <button
            class="btn btn-ghost btn-sm"
            type="button"
            @click="app.openUpdateLog"
          >
            更新日志
          </button>
          <button
            class="btn btn-ghost btn-sm"
            type="button"
            @click="openManualDownload"
          >
            手动下载
          </button>
        </div>
      </div>
    </div>

    <div v-else-if="state === 'idle'" class="update-drawer idle-state">
      <CheckCircle2 :size="15" aria-hidden="true" />
      <span>
        已是最新版本。自动检查最多每 24 小时访问一次 GitHub Releases。
      </span>
      <span v-if="app.update.checkedAt" class="mono subtle idle-time">
        上次检查 {{ formatDateTime(app.update.checkedAt) }}
      </span>
    </div>

    <ModalDialog
      :open="notesOpen"
      title="更新说明"
      :subtitle="latest?.name || (latest?.version ? 'v' + latest.version : '')"
      width="620px"
      @close="notesOpen = false"
    >
      <div class="notes-full">
        <template v-for="(block, idx) in noteBlocks" :key="idx">
          <h3 v-if="block.type === 'heading'" class="note-heading">
            {{ block.text }}
          </h3>
          <div v-else-if="block.type === 'item'" class="note-item">
            <span class="note-bullet" aria-hidden="true" />
            <span>{{ block.text }}</span>
          </div>
          <p v-else class="note-text">{{ block.text }}</p>
        </template>
      </div>
      <template #footer>
        <button
          class="btn btn-secondary"
          type="button"
          @click="notesOpen = false"
        >
          关闭
        </button>
      </template>
    </ModalDialog>

    <ModalDialog
      :open="applyOpen"
      title="重启并安装更新"
      :subtitle="applyDialogSubtitle"
      width="440px"
      @close="closeApplyDialog"
    >
      <p class="muted small">
        更新过程会替换应用文件并自动重启。如果替换失败，更新程序会尝试恢复旧版本。连接档案、密钥和日志都会保留。
      </p>
      <template #footer>
        <button class="btn btn-ghost" type="button" @click="closeApplyDialog">
          稍后
        </button>
        <button class="btn btn-primary" type="button" @click="apply">
          <RotateCw :size="14" aria-hidden="true" />
          {{ applyNeedsStop ? "停止连接并更新" : "重启并更新" }}
        </button>
      </template>
    </ModalDialog>
  </section>
</template>

<style scoped>
.update-card {
  padding: 19px;
  overflow: hidden;
}

.update-head {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.update-mark {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  flex: none;
  border: 1.5px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  color: var(--text);
}

.update-mark.tone-accent {
  color: var(--accent);
  background: var(--accent-soft);
  border-color: var(--accent-border);
}

.update-mark.tone-warn {
  color: var(--warn);
  background: var(--warn-soft);
  border-color: var(--warn-border);
}

.update-mark.tone-error {
  color: var(--error);
  background: var(--error-soft);
  border-color: var(--error);
}

.update-mark.tone-ok {
  color: var(--ok);
  background: var(--ok-soft);
  border-color: var(--ok-border);
}

.update-copy {
  flex: 1;
  min-width: 0;
}

.update-title-row {
  gap: 8px;
  flex-wrap: wrap;
}

.version-jump {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;
  padding: 0 7px;
  border: 1.5px solid var(--accent-border);
  border-radius: var(--radius-sm);
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 11.5px;
  font-weight: 700;
}

.update-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: none;
}

.spin-slow {
  animation: spin 2s linear infinite;
}

.update-drawer {
  margin: 16px -19px -19px;
  padding: 14px 19px;
  border-top: 1.5px solid var(--border);
  border-radius: 0;
  background: var(--bg-soft);
}

.dev-note,
.update-error,
.idle-state {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  font-size: 12.5px;
  line-height: 1.5;
}

.dev-note {
  color: var(--text-2);
}

.dev-note strong {
  display: block;
  color: var(--text);
  font-size: 12.5px;
}

.dev-note p {
  margin-top: 2px;
  color: var(--text-3);
}

.checking-state,
.applying-state {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.checking-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 12.5px;
  color: var(--text-2);
}

.update-error {
  color: var(--error);
  border-top-color: var(--error-border);
  background: var(--error-soft);
}

.error-icon {
  flex: none;
  margin-top: 2px;
}

.error-copy {
  flex: 1;
  min-width: 0;
}

.error-copy p {
  margin-bottom: 10px;
  color: var(--text);
  font-weight: 600;
  word-break: break-word;
}

.idle-state {
  align-items: center;
  color: var(--ok);
}

.idle-state span:first-of-type {
  color: var(--text-2);
}

.idle-time {
  margin-left: auto;
  font-size: 12px;
}

.update-available {
  border-top-color: var(--border-strong);
}

.available-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
}

.available-version {
  display: flex;
  align-items: baseline;
  gap: 9px;
}

.available-version strong {
  font-size: 18px;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.available-name {
  margin-top: 3px;
  color: var(--text-2);
  font-size: 13px;
}

.available-meta {
  display: flex;
  align-items: center;
  min-height: 26px;
  gap: 7px;
  color: var(--text-3);
  font-size: 12px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.sha-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 6px;
  border: 1px solid var(--ok-border);
  border-radius: 2px;
  background: var(--ok-soft);
  color: var(--ok);
  font-size: 11px;
  font-weight: 700;
}

.dot-sep {
  width: 3px;
  height: 3px;
  border-radius: 50%;
  background: var(--text-4);
  flex: none;
}

.release-notes {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 5px;
  max-height: 184px;
  overflow: hidden;
  margin-top: 12px;
  padding-top: 11px;
  border-top: 1px solid var(--border);
}

.release-notes.has-more {
  padding-bottom: 14px;
}

.release-notes.has-more::after {
  content: "";
  position: absolute;
  inset-inline: 0;
  bottom: 0;
  height: 18px;
  pointer-events: none;
  background: linear-gradient(to bottom, transparent, var(--bg-soft));
}

.note-heading {
  margin-top: 8px;
  color: var(--text);
  font-size: 12.5px;
  font-weight: 800;
  letter-spacing: -0.01em;
}

.note-heading:first-child {
  margin-top: 0;
}

.note-item {
  display: flex;
  align-items: baseline;
  gap: 8px;
  color: var(--text-2);
  font-size: 13px;
  line-height: 1.55;
  word-break: break-word;
}

.note-bullet {
  width: 4px;
  height: 4px;
  border-radius: 1px;
  background: var(--accent);
  flex: none;
  transform: translateY(-2px);
}

.note-text {
  color: var(--text-2);
  font-size: 13px;
  line-height: 1.55;
  word-break: break-word;
}

.notes-full {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 52vh;
  overflow: auto;
}

.asset-missing {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 11px;
  padding: 9px 11px;
  border: 1px solid var(--warn-border);
  border-radius: var(--radius-sm);
  background: var(--warn-soft);
  color: var(--warn);
  font-size: 12px;
  font-weight: 600;
}

.available-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
}

.available-actions > .btn-ghost:first-child {
  margin-left: -10px;
}

.download-state {
  border-top-color: var(--accent-border);
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.stage-stepper {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.stage-step {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px 3px 6px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: var(--text-3);
  font-size: 12px;
  font-weight: 600;
}

.stage-step.is-active {
  border-color: var(--border-strong);
  background: var(--ink);
  color: var(--ink-on);
}

.stage-step.is-done {
  border-color: var(--ok-border);
  background: var(--ok-soft);
  color: var(--ok);
}

.stage-index {
  display: inline-grid;
  place-items: center;
  width: 17px;
  height: 17px;
  border-radius: 2px;
  background: var(--surface-2);
  color: var(--text-2);
  font-size: 11px;
  font-weight: 700;
}

.stage-step.is-active .stage-index {
  background: var(--ink);
  color: var(--ink-on);
}

.stage-step.is-done .stage-index {
  background: var(--ok);
  color: var(--ink-on);
}

.download-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}

.download-stage-label {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
  flex-wrap: wrap;
  font-size: 13px;
}

.download-stage-label strong {
  color: var(--text);
  font-weight: 800;
}

.download-stage-label .mono {
  font-size: 12px;
}

.download-percent {
  font-family: var(--font-display);
  font-size: 20px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--accent);
  white-space: nowrap;
}

.download-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  color: var(--text-3);
  font-size: 12px;
}

.download-telemetry {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  color: var(--text-2);
}

.update-ready {
  display: flex;
  align-items: center;
  gap: 12px;
  border-top-color: var(--ok-border);
  background: var(--ok-soft);
}

.ready-mark {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex: none;
  border: 1.5px solid var(--ok-border);
  border-radius: var(--radius-sm);
  background: var(--surface);
  color: var(--ok);
}

.ready-copy {
  flex: 1;
  min-width: 0;
}

.ready-title-row {
  gap: 8px;
  flex-wrap: wrap;
}

.ready-copy strong {
  font-size: 13.5px;
  font-weight: 800;
}

.ready-copy p {
  margin-top: 3px;
  color: var(--text-2);
  font-size: 12.5px;
  line-height: 1.5;
}

.ready-actions {
  flex: none;
}

@media (max-width: 640px) {
  .update-head {
    flex-wrap: wrap;
  }
  .update-actions {
    margin-left: auto;
  }
  .available-top {
    display: block;
  }
  .available-meta {
    justify-content: flex-start;
    margin-top: 8px;
  }
  .available-meta .mono {
    min-width: 0;
    max-width: 100%;
    overflow-wrap: anywhere;
    word-break: break-word;
  }
  .available-actions,
  .download-meta,
  .update-ready {
    flex-wrap: wrap;
  }
  .idle-state {
    flex-wrap: wrap;
  }
  .idle-time {
    margin-left: 0;
  }
}

@media (max-width: 480px) {
  .update-actions {
    width: 100%;
    margin-left: 0;
    padding-left: 50px;
  }
}
</style>
