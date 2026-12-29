<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ScanLine, TriangleAlert, CircleAlert } from "lucide-vue-next";
import { useCommandPreview } from "@/composables/useCommandPreview";
import { errorMessage } from "@/lib/backend";
import { useProfilesStore } from "@/stores/profiles";
import { useAppStore } from "@/stores/app";
import ModalDialog from "@/components/ui/ModalDialog.vue";
import ImportReview from "./ImportReview.vue";

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{ close: []; imported: [id: string] }>();

const app = useAppStore();
const profiles = useProfilesStore();
const committing = ref(false);
const busy = computed(() => committing.value || profiles.importCommitInFlight);
const modKey = computed(() =>
  app.appInfo?.os === "darwin" ||
  (typeof navigator !== "undefined" && /Mac/i.test(navigator.platform))
    ? "⌘"
    : "Ctrl+",
);
const {
  raw,
  preview,
  parsing,
  showSource,
  sourceInput,
  sourceToggle,
  toggleSource,
  chosen,
  canParse,
  canCommit,
  parse,
} = useCommandPreview(() => busy.value);

watch(
  () => props.open,
  () => {
    raw.value = "";
  },
);

function requestClose(): void {
  if (!busy.value) emit("close");
}

async function commit(): Promise<void> {
  if (!canCommit.value) return;
  committing.value = true;
  try {
    const result = await profiles.commitImport(
      chosen.value.map((item) => item.profile),
    );
    if (result.result.ok) {
      app.toast(
        "success",
        "已导入 " + result.profiles.length + " 个连接",
        result.result.warnings?.join("；"),
      );
      raw.value = "";
      emit("imported", result.profiles[0]?.id || "");
      emit("close");
    } else {
      app.toast("error", "导入失败", result.result.message);
    }
  } catch (err) {
    app.toast("error", "导入失败", errorMessage(err));
  } finally {
    committing.value = false;
  }
}
</script>

<template>
  <ModalDialog
    :open="open"
    title="从 NPS 启动命令导入"
    subtitle="在 NPS 管理台的客户端页面复制启动命令，粘贴到这里。命令只会被解析，不会执行。"
    width="740px"
    :close-on-backdrop="!busy"
    @close="requestClose"
  >
    <div class="import-dialog">
      <button
        v-if="preview?.candidates.length"
        ref="sourceToggle"
        class="btn btn-secondary btn-sm source-toggle"
        type="button"
        :disabled="busy"
        :aria-expanded="showSource"
        @click="toggleSource"
      >
        {{ showSource ? "收起原命令" : "编辑原命令（含密钥）" }}
      </button>
      <p v-if="showSource && preview?.candidates.length" class="hint">
        修改原命令文本会重新解析，覆盖下方核对区的编辑。
      </p>
      <template v-if="showSource">
        <div class="field">
          <label class="label" for="import-command">启动命令</label>
          <textarea
            id="import-command"
            ref="sourceInput"
            v-model="raw"
            class="textarea mono"
            rows="4"
            spellcheck="false"
            autofocus
            autocomplete="off"
            :aria-invalid="Boolean(preview?.errors.length)"
            :disabled="busy"
            @keydown.ctrl.enter.prevent="parse"
            @keydown.meta.enter.prevent="parse"
            placeholder='例如：./npc -launch="npc://vkey@nps.example.test:8024/ws?type=auto&subprotocol=binary&admit_key=…"'
          />
          <p class="hint">
            支持旧版 -server 命令、新版 npc:// launch 链接和 Docker
            包装。只解析文本，不执行命令或启动容器。
          </p>
        </div>
        <div v-if="preview?.candidates.length" class="reparse-row">
          <button
            class="btn btn-secondary btn-sm"
            type="button"
            :disabled="!canParse"
            @click="parse"
          >
            <span v-if="parsing" class="spinner" />
            <ScanLine v-else :size="14" />
            {{ parsing ? "正在解析…" : "重新解析" }}
          </button>
        </div>
      </template>
      <span v-if="preview?.candidates.length" class="subtle small"
        >识别到 {{ preview.candidates.length }} 个连接</span
      >
      <div v-if="preview?.errors?.length" class="notice notice-error" role="alert">
        <CircleAlert :size="15" />
        <div>
          <p v-for="error in preview.errors" :key="error">{{ error }}</p>
        </div>
      </div>

      <div v-if="preview?.warnings?.length" class="notice notice-warn">
        <TriangleAlert :size="15" />
        <div>
          <p v-for="warning in preview.warnings" :key="warning">
            {{ warning }}
          </p>
        </div>
      </div>

      <ImportReview
        v-if="preview?.candidates?.length"
        v-model="preview.candidates"
        :disabled="busy"
      />

    </div>

    <template #footer>
      <button
        class="btn btn-ghost"
        type="button"
        :disabled="busy"
        @click="requestClose"
      >
        取消
      </button>
      <div v-if="!preview?.candidates.length" class="import-actions">
        <button
          class="btn btn-primary"
          type="button"
          :disabled="!canParse"
          @click="parse"
        >
          <span v-if="parsing" class="spinner" />
          <ScanLine v-else :size="14" />
          {{ parsing ? "正在解析…" : "解析命令" }}
          <kbd v-if="!parsing" class="kbd-tip">{{ modKey }}↵</kbd>
        </button>
      </div>
      <button
        v-else
        class="btn btn-primary"
        type="button"
        :disabled="!canCommit"
        @click="commit"
      >
        <span v-if="committing" class="spinner" />
        {{ committing ? "正在导入…" : "导入 " + chosen.length + " 个连接" }}
      </button>
    </template>
  </ModalDialog>
</template>

<style scoped>
.import-dialog {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.import-dialog > .source-toggle {
  align-self: flex-start;
}

.reparse-row {
  display: flex;
  justify-content: flex-end;
}

.notice {
  display: flex;
  gap: 9px;
  padding: 10px 11px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  font-size: 12px;
  line-height: 1.5;
}

.notice p {
  margin: 0;
  overflow-wrap: anywhere;
}

.notice-error {
  color: var(--error);
  border-color: var(--error-border);
  background: var(--error-soft);
}

.notice-warn {
  color: var(--warn);
  border-color: var(--warn-border);
  background: var(--warn-soft);
}

.kbd-tip {
  font-family: var(--font-mono);
  font-size: 11px;
  opacity: 0.78;
}

</style>
