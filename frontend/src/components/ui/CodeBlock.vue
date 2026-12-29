<script setup lang="ts">
import { ref } from "vue";
import { Check, Copy } from "lucide-vue-next";
import { useAppStore } from "@/stores/app";

const props = withDefaults(
  defineProps<{
    code: string;
    title?: string;
    copyable?: boolean;
    maxHeight?: string;
  }>(),
  { title: "", copyable: true, maxHeight: "440px" },
);

const app = useAppStore();
const copied = ref(false);
let timer: number | undefined;

async function copy(): Promise<void> {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(props.code);
    } else {
      const el = document.createElement("textarea");
      el.value = props.code;
      document.body.appendChild(el);
      el.select();
      const ok = document.execCommand("copy");
      document.body.removeChild(el);
      if (!ok) throw new Error("clipboard unavailable");
    }
    copied.value = true;
    window.clearTimeout(timer);
    timer = window.setTimeout(() => (copied.value = false), 1600);
  } catch {
    copied.value = false;
    app.toast("warn", "无法访问剪贴板", "请手动选中代码内容后复制");
  }
}
</script>

<template>
  <div class="code-block">
    <div v-if="title || copyable" class="code-head">
      <span>{{ title || "config" }}</span>
      <button
        v-if="copyable"
        class="code-copy"
        type="button"
        :aria-label="copied ? '已复制' : '复制'"
        @click="copy"
      >
        <Check v-if="copied" :size="13" />
        <Copy v-else :size="13" />
        <span>{{ copied ? "已复制" : "复制" }}</span>
      </button>
    </div>
    <pre class="code-body" :style="{ maxHeight }">{{ code }}</pre>
  </div>
</template>

<style scoped>
.code-copy {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-2);
  font-size: 12px;
}

.code-copy:hover {
  color: var(--text);
  border-color: var(--border-strong);
}
</style>
