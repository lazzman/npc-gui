<script setup lang="ts">
import { computed, ref } from "vue";
import {
  ScanLine,
  ShieldCheck,
  ArrowRight,
  CircleAlert,
  TriangleAlert,
} from "lucide-vue-next";
import { useCommandPreview } from "@/composables/useCommandPreview";
import { errorMessage } from "@/lib/backend";
import { useProfilesStore } from "@/stores/profiles";
import { useAppStore } from "@/stores/app";
import ImportReview from "./ImportReview.vue";

const emit = defineEmits<{ imported: [id: string] }>();
const profiles = useProfilesStore();
const app = useAppStore();
const committing = ref(false);
const busy = computed(() => committing.value || profiles.importCommitInFlight);
const {
  raw,
  preview,
  parsing,
  showSource,
  chosen,
  canParse,
  canCommit,
  parse,
} = useCommandPreview(() => busy.value);

async function commit(): Promise<void> {
  if (!canCommit.value) return;
  committing.value = true;
  try {
    const result = await profiles.commitImport(
      chosen.value.map((candidate) => candidate.profile),
    );
    if (result.result.ok) {
      app.toast(
        "success",
        "已导入 " + result.profiles.length + " 个连接",
        result.result.warnings?.join("；"),
      );
      const firstId = result.profiles[0]?.id || "";
      raw.value = "";
      preview.value = null;
      emit("imported", firstId);
    } else app.toast("error", "导入失败", result.result.message);
  } catch (error) {
    app.toast("error", "导入失败", errorMessage(error));
  } finally {
    committing.value = false;
  }
}
</script>

<template>
  <div class="command-import" :aria-busy="parsing || committing">
    <div class="import-intro">
      <h2>粘贴 NPS 启动命令</h2>
      <p>自动识别连接配置，核对无误后再保存。</p>
    </div>
    <button
      v-if="!showSource"
      class="btn btn-ghost btn-sm"
      type="button"
      :disabled="busy"
      @click="showSource = true"
    >
      编辑原命令（含密钥）
    </button>
    <template v-else>
      <label class="sr-only" for="command-import-input">NPS 启动命令</label>
      <textarea
        id="command-import-input"
        v-model="raw"
        class="textarea mono"
        rows="4"
        spellcheck="false"
        :disabled="busy"
        placeholder='例如：./npc -launch="npc://vkey@nps.example.test:8024/ws?type=auto"'
        @keydown.ctrl.enter.prevent="parse"
        @keydown.meta.enter.prevent="parse"
      />
      <div class="parse-row">
        <span class="import-safety"
          ><ShieldCheck :size="14" />只解析配置，不执行命令</span
        >
        <button
          class="btn"
          :class="preview?.candidates.length ? 'btn-secondary' : 'btn-primary'"
          type="button"
          :disabled="!canParse"
          @click="parse"
        >
          <span v-if="parsing" class="spinner" /><ScanLine
            v-else
            :size="15"
          />{{ parsing ? "正在解析…" : "解析命令" }}
        </button>
      </div>
    </template>
    <details class="supported-formats">
      <summary>支持哪些命令？</summary>
      <p>
        支持 Windows / macOS / Linux 的 npc 启动命令、Docker 包装命令、旧版
        -server / -vkey 参数及新版 -launch npc://
        链接。多服务端旧命令会拆成独立档案；不会运行
        Docker，也不会读取远程配置。
      </p>
    </details>
    <div
      v-for="error in preview?.errors"
      :key="error"
      class="import-notice error"
      role="alert"
    >
      <CircleAlert :size="16" />{{ error }}
    </div>
    <div
      v-for="warning in preview?.warnings"
      :key="warning"
      class="import-notice warning"
    >
      <TriangleAlert :size="16" />{{ warning }}
    </div>
    <template v-if="preview?.candidates.length">
      <ImportReview v-model="preview.candidates" :disabled="busy" />
      <div class="commit-row">
        <span>配置仅保存在本机</span
        ><button
          class="btn btn-primary"
          type="button"
          :disabled="!canCommit"
          @click="commit"
        >
          <span v-if="committing" class="spinner" />{{
            committing ? "正在保存…" : "保存 " + chosen.length + " 个连接"
          }}<ArrowRight v-if="!committing" :size="15" />
        </button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.command-import {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.import-intro h2 {
  font-size: 18px;
  font-weight: 650;
  letter-spacing: -0.02em;
}
.import-intro p {
  margin-top: 5px;
  font-size: 13px;
  color: var(--text-2);
}
.textarea {
  border-color: var(--accent-border);
  background: var(--bg-soft);
  min-height: 104px;
}
.parse-row,
.commit-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.import-safety {
  display: flex;
  gap: 6px;
  align-items: center;
  color: var(--text-2);
  font-size: 12px;
}
.supported-formats {
  color: var(--text-3);
  font-size: 12px;
}
.supported-formats summary {
  cursor: pointer;
  width: fit-content;
}
.supported-formats p {
  padding-top: 8px;
  max-width: 70ch;
  line-height: 1.7;
}
.import-notice {
  display: flex;
  gap: 8px;
  align-items: flex-start;
  font-size: 13px;
  padding: 12px;
  border-radius: var(--radius-sm);
}
.import-notice svg {
  flex: none;
  margin-top: 2px;
}
.error {
  background: var(--error-soft);
  color: var(--error);
}
.warning {
  background: var(--warn-soft);
  color: var(--warn);
}
.commit-row {
  padding-top: 18px;
  border-top: 1px solid var(--border);
}
.commit-row > span {
  color: var(--text-3);
  font-size: 12px;
}
@media (max-width: 480px) {
  .parse-row,
  .commit-row {
    flex-wrap: wrap;
  }
  .parse-row .btn,
  .commit-row .btn {
    margin-left: auto;
  }
}
</style>
