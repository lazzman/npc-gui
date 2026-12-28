<script setup lang="ts">
import BrandMark from "./BrandMark.vue";
</script>

<template>
  <div class="boot-screen">
    <div class="boot-inner">
      <BrandMark :size="58" />
      <h1>NPC 客户端</h1>
      <p>正在载入本机连接状态</p>
      <div class="boot-track"><span /></div>
    </div>
    <div class="boot-meta mono">正在载入本机状态</div>
  </div>
</template>

<style scoped>
.boot-screen {
  position: relative;
  min-height: 100vh;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: var(--rail);
}

.boot-screen::before {
  content: "";
  position: absolute;
  inset: 0;
  display: none;
}

.boot-inner {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  animation: fade-up 420ms var(--ease);
}

.boot-inner h1 {
  margin-top: 8px;
  font-size: 24px;
  letter-spacing: -0.03em;
}

.boot-inner p {
  color: var(--text-3);
  font-size: 12.5px;
}

.boot-track {
  width: 180px;
  height: 2px;
  margin-top: 17px;
  border-radius: 2px;
  background: var(--surface-3);
  overflow: hidden;
}

.boot-track span {
  display: block;
  width: 44%;
  height: 100%;
  border-radius: 2px;
  background: var(--accent);
  animation: boot-slide 1.2s var(--ease) infinite;
}

.boot-meta {
  position: absolute;
  bottom: 26px;
  color: var(--text-4);
  font-size: 12px;
  letter-spacing: 0.08em;
}

@keyframes boot-slide {
  from {
    transform: translateX(-110%);
  }
  to {
    transform: translateX(340%);
  }
}

@keyframes fade-up {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
