<script setup lang="ts">
import { useId } from "vue";
import { ArrowRight, ShieldCheck } from "lucide-vue-next";
import type { ImportCandidate } from "@/lib/types";
import { showAdmitKey, showSubprotocol } from "@/lib/command-import";

withDefaults(defineProps<{ selectable?: boolean; disabled?: boolean }>(), {
  selectable: true,
  disabled: false,
});
const candidates = defineModel<ImportCandidate[]>({ required: true });
const reviewId = useId();
</script>

<template>
  <div class="import-review">
    <div class="review-heading">
      <h3>核对导入字段</h3>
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
        <span class="source-key">名称</span><ArrowRight :size="14" />
        <label :for="reviewId + index + '-name'">档案名称</label>
        <input
          :id="reviewId + index + '-name'"
          v-model="candidate.profile.name"
          class="input"
          maxlength="64"
          :disabled="!candidate.selected"
        />
      </div>
      <div class="mapping-row">
        <span class="source-key">服务端 / 路径</span><ArrowRight :size="14" />
        <label :for="reviewId + index + '-server'">服务端地址</label>
        <input
          :id="reviewId + index + '-server'"
          v-model="candidate.profile.server"
          class="input mono"
          spellcheck="false"
          :disabled="!candidate.selected"
        />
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
        <input
          :id="reviewId + index + '-vkey'"
          v-model="candidate.profile.vkey"
          class="input mono"
          type="password"
          autocomplete="new-password"
          :disabled="!candidate.selected"
        />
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
        <input
          :id="reviewId + index + '-admit'"
          v-model="candidate.profile.admitKey"
          class="input mono"
          type="password"
          autocomplete="new-password"
          :disabled="!candidate.selected"
        />
      </div>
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
            <dd>
              {{
                candidate.profile.proxyUrl
                  ? "已配置，保存后可在网络设置查看"
                  : "未配置"
              }}
            </dd>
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
                  : candidate.profile.ntpInterval + " 秒"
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
  accent-color: var(--accent);
  width: 16px;
  height: 16px;
}
.mapping-row {
  display: grid;
  grid-template-columns: minmax(100px, 0.7fr) 16px 88px minmax(140px, 1fr);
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
}
.excluded {
  opacity: 0.6;
}
@media (max-width: 680px) {
  .mapping-row {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.8fr);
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
</style>
