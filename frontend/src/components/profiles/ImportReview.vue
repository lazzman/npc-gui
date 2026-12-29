<script setup lang="ts">
import { onMounted, reactive, ref, useId } from "vue";
import { ArrowRight, Eye, EyeOff, ShieldCheck, TriangleAlert } from "lucide-vue-next";
import type { ImportCandidate } from "@/lib/types";
import { showAdmitKey, showSubprotocol } from "@/lib/command-import";
import { useProfilesStore } from "@/stores/profiles";

withDefaults(defineProps<{ selectable?: boolean; disabled?: boolean }>(), {
  selectable: true,
  disabled: false,
});
const candidates = defineModel<ImportCandidate[]>({ required: true });
const profiles = useProfilesStore();
const reviewId = useId();
const heading = ref<HTMLElement | null>(null);
const revealed = reactive<Record<string, boolean>>({});

function isDuplicate(candidate: ImportCandidate): boolean {
  const name = candidate.profile.name.trim().toLowerCase();
  const server = candidate.profile.server.trim().toLowerCase();
  return profiles.items.some(
    (p) =>
      (name && p.name.trim().toLowerCase() === name) ||
      (server && p.server.trim().toLowerCase() === server),
  );
}

function redactedProxy(url?: string): string {
  if (!url) return "未配置";
  try {
    const parsed = new URL(url);
    return `${parsed.protocol}//${parsed.host}（已隐藏凭据）`;
  } catch {
    return "已配置，保存后可在网络设置查看";
  }
}

function isRevealed(key: string): boolean {
  return Boolean(revealed[key]);
}

function toggleReveal(key: string): void {
  revealed[key] = !revealed[key];
}

onMounted(() => {
  if (document.activeElement === document.body) heading.value?.focus();
});
</script>

<template>
  <div class="import-review">
    <div class="review-heading">
      <h3 ref="heading" tabindex="-1">核对导入字段</h3>
      <span><ShieldCheck :size="14" /> 密钥默认隐藏</span>
    </div>
    <fieldset
      v-for="(candidate, index) in candidates"
      :key="index"
      class="review-profile"
      :disabled="disabled"
      :class="{ excluded: !candidate.selected }"
    >
      <legend>
        <label v-if="selectable" class="candidate-selection">
          <input
            v-model="candidate.selected"
            type="checkbox"
            :disabled="disabled"
          />
          <span>{{ candidate.profile.name || "未命名连接" }}</span>
        </label>
        <span v-else>{{ candidate.profile.name || "未命名连接" }}</span>
      </legend>
      <div class="mapping-row">
        <code class="source-key">name</code><ArrowRight :size="14" />
        <label :for="reviewId + index + '-name'">档案名称</label>
        <div class="mapping-control">
          <input
            :id="reviewId + index + '-name'"
            v-model="candidate.profile.name"
            class="input"
            maxlength="64"
            :aria-invalid="
              candidate.selected && !candidate.profile.name.trim()
                ? 'true'
                : 'false'
            "
            :disabled="!candidate.selected"
          />
          <span
            v-if="candidate.selected && !candidate.profile.name.trim()"
            class="error-text"
            role="alert"
            >请填写档案名称</span
          >
        </div>
      </div>
      <div class="mapping-row">
        <code class="source-key">server</code><ArrowRight :size="14" />
        <label :for="reviewId + index + '-server'">服务端地址</label>
        <div class="mapping-control">
          <input
            :id="reviewId + index + '-server'"
            v-model="candidate.profile.server"
            class="input mono"
            spellcheck="false"
            :aria-invalid="
              candidate.selected && !candidate.profile.server.trim()
                ? 'true'
                : 'false'
            "
            :disabled="!candidate.selected"
          />
          <span
            v-if="candidate.selected && !candidate.profile.server.trim()"
            class="error-text"
            role="alert"
            >请填写服务端地址</span
          >
        </div>
      </div>
      <div class="mapping-row">
        <code class="source-key">type</code><ArrowRight :size="14" />
        <label :for="reviewId + index + '-type'">连接方式</label>
        <select
          :id="reviewId + index + '-type'"
          v-model="candidate.profile.connType"
          class="select"
          :disabled="!candidate.selected"
        >
          <option value="auto">自动协商（auto）</option>
          <option value="tcp">TCP</option>
          <option value="tls">TLS</option>
          <option value="kcp">KCP</option>
          <option value="quic">QUIC</option>
          <option value="ws">WebSocket</option>
          <option value="wss">WebSocket + TLS</option>
          <option value="http">HTTP</option>
          <option value="https">HTTPS</option>
        </select>
      </div>
      <div class="mapping-row">
        <code class="source-key">vkey</code><ArrowRight :size="14" />
        <label :for="reviewId + index + '-vkey'">客户端密钥</label>
        <div class="mapping-control">
          <div class="input-affix">
            <input
              :id="reviewId + index + '-vkey'"
              v-model="candidate.profile.vkey"
              class="input mono"
              :type="isRevealed(index + '-vkey') ? 'text' : 'password'"
              autocomplete="new-password"
              :aria-invalid="
                candidate.selected && !candidate.profile.vkey.trim()
                  ? 'true'
                  : 'false'
              "
              :disabled="!candidate.selected"
            />
            <button
              class="affix btn btn-ghost btn-sm btn-icon"
              type="button"
              :disabled="disabled || !candidate.selected"
              :aria-label="
                isRevealed(index + '-vkey') ? '隐藏客户端密钥' : '显示客户端密钥'
              "
              @click="toggleReveal(index + '-vkey')"
            >
              <EyeOff v-if="isRevealed(index + '-vkey')" :size="14" />
              <Eye v-else :size="14" />
            </button>
          </div>
          <span
            v-if="candidate.selected && !candidate.profile.vkey.trim()"
            class="error-text"
            role="alert"
            >请填写客户端密钥</span
          >
        </div>
      </div>
      <div v-if="showSubprotocol(candidate.profile)" class="mapping-row">
        <code class="source-key">subprotocol</code><ArrowRight :size="14" />
        <label :for="reviewId + index + '-subprotocol'">子协议</label>
        <input
          :id="reviewId + index + '-subprotocol'"
          v-model="candidate.profile.subprotocol"
          class="input mono"
          :disabled="!candidate.selected"
        />
      </div>
      <div v-if="showAdmitKey(candidate.profile)" class="mapping-row">
        <code class="source-key">admit_key</code><ArrowRight :size="14" />
        <label :for="reviewId + index + '-admit'">准入密钥</label>
        <div class="input-affix">
          <input
            :id="reviewId + index + '-admit'"
            v-model="candidate.profile.admitKey"
            class="input mono"
            :type="isRevealed(index + '-admit') ? 'text' : 'password'"
            autocomplete="new-password"
            :disabled="!candidate.selected"
          />
          <button
            class="affix btn btn-ghost btn-sm btn-icon"
            type="button"
            :disabled="disabled || !candidate.selected"
            :aria-label="
              isRevealed(index + '-admit') ? '隐藏准入密钥' : '显示准入密钥'
            "
            @click="toggleReveal(index + '-admit')"
          >
            <EyeOff v-if="isRevealed(index + '-admit')" :size="14" />
            <Eye v-else :size="14" />
          </button>
        </div>
      </div>
      <p
        v-if="candidate.selected && isDuplicate(candidate)"
        class="dup-hint"
        role="status"
      >
        <TriangleAlert :size="13" /> 已有同名或同服务端档案，导入后将作为独立档案保存。
      </p>
      <p
        v-if="
          candidate.profile.connType === 'auto' ||
          candidate.profile.admitKey ||
          candidate.profile.subprotocol
        "
        class="review-hint"
      >
        保留 launch 链接的自动协商与地址参数；运行时需要支持这些参数的新版 npc。
      </p>
      <details class="other-fields">
        <summary>查看其他已识别配置</summary>
        <dl>
          <div>
            <dt>自动重连</dt>
            <dd>{{ candidate.profile.autoReconnection ? "开启" : "关闭" }}</dd>
          </div>
          <div>
            <dt>代理</dt>
            <dd>{{ redactedProxy(candidate.profile.proxyUrl) }}</dd>
          </div>
          <div>
            <dt>本机出口 IP</dt>
            <dd>{{ candidate.profile.localIp || "未设置" }}</dd>
          </div>
          <div>
            <dt>DNS</dt>
            <dd>{{ candidate.profile.dnsServer || "默认" }}</dd>
          </div>
          <div>
            <dt>NTP</dt>
            <dd>{{ candidate.profile.ntpServer || "未设置" }}</dd>
          </div>
          <div>
            <dt>NTP 间隔</dt>
            <dd>
              {{
                candidate.profile.ntpInterval == null
                  ? "默认"
                  : candidate.profile.ntpInterval + " 分钟"
              }}
            </dd>
          </div>
          <div>
            <dt>协议版本</dt>
            <dd>{{ candidate.profile.protoVersion ?? "自动" }}</dd>
          </div>
          <div>
            <dt>断线超时</dt>
            <dd>
              {{
                candidate.profile.disconnectTimeout
                  ? candidate.profile.disconnectTimeout + " 秒"
                  : "使用默认值"
              }}
            </dd>
          </div>
          <div>
            <dt>保活周期</dt>
            <dd>
              {{
                candidate.profile.keepalive
                  ? candidate.profile.keepalive + " 秒"
                  : "使用默认值"
              }}
            </dd>
          </div>
          <div>
            <dt>跳过 TLS 校验</dt>
            <dd>{{ candidate.profile.skipTlsVerify ? "开启" : "关闭" }}</dd>
          </div>
          <div>
            <dt>禁用 P2P</dt>
            <dd>{{ candidate.profile.disableP2p ? "开启" : "关闭" }}</dd>
          </div>
          <div>
            <dt>日志等级</dt>
            <dd>{{ candidate.profile.logLevel || "默认" }}</dd>
          </div>
        </dl>
      </details>
    </fieldset>
  </div>
</template>

<style scoped>
.import-review {
  display: flex;
  flex-direction: column;
  gap: 18px;
}
.review-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
.review-heading h3 {
  font-size: 15px;
  font-weight: 650;
  border-radius: 4px;
}
.review-heading h3:focus-visible {
  outline-offset: 4px;
}
.mapping-control {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}
.review-heading > span {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-3);
  font-size: 12px;
}
.review-profile {
  margin: 0;
  padding: 0;
  border: 0;
  min-width: 0;
}
.review-profile legend {
  max-width: 100%;
  overflow-wrap: anywhere;
  margin-bottom: 8px;
  padding: 0;
  font-size: 13px;
  font-weight: 600;
}
.candidate-selection {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}
.candidate-selection input {
  flex: none;
  accent-color: var(--accent);
  width: 16px;
  height: 16px;
}
.mapping-row {
  display: grid;
  grid-template-columns: clamp(100px, 20%, 150px) 16px 88px minmax(0, 1fr);
  align-items: center;
  gap: 10px;
  padding: 9px 0;
  border-top: 1px solid var(--border-soft);
  font-size: 13px;
}
.source-key {
  color: var(--text-3);
  font-size: 12px;
  overflow-wrap: anywhere;
}
.mapping-row > svg {
  color: var(--text-3);
}
.mapping-row > label {
  color: var(--text-2);
}
.mapping-row .input,
.mapping-row .select {
  min-height: 36px;
  font-size: 13px;
}
.dup-hint {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 10px;
  padding: 7px 10px;
  border-radius: var(--radius-sm);
  background: var(--warn-soft);
  color: var(--warn);
  font-size: 12px;
}
.review-hint {
  color: var(--text-2);
  font-size: 12px;
  margin-top: 12px;
}
.other-fields {
  margin-top: 14px;
  font-size: 12px;
  color: var(--text-2);
}
.other-fields summary {
  cursor: pointer;
  padding: 4px 0;
}
.other-fields dl {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin: 12px 0 0;
}
.other-fields dt {
  color: var(--text-3);
}
.other-fields dd {
  margin: 3px 0 0;
  overflow-wrap: anywhere;
}
.excluded .mapping-row {
  opacity: 0.65;
}
@media (max-width: 680px) {
  .mapping-row {
    grid-template-columns: 72px minmax(0, 1fr);
    gap: 8px;
  }
  .source-key,
  .mapping-row > svg {
    display: none;
  }
  .other-fields dl {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 350px) {
  .mapping-row {
    grid-template-columns: minmax(0, 1fr);
    gap: 4px;
  }
}
</style>
