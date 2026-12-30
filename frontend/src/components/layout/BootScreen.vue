<script setup lang="ts">
import BrandMark from "./BrandMark.vue";
</script>

<template>
  <div class="boot-screen">
    <div class="boot-inner">
      <BrandMark :size="58" />
      <h1>NPC GUI</h1>
      <p>正在载入本机连接状态</p>
      <div class="boot-track"><span /></div>
    </div>
  </div>
</template>

<style scoped>
.boot-screen {
  position: relative;
  min-height: 100vh;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: var(--bg);
}

.boot-inner {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  animation: fade-up 360ms var(--ease);
}

.boot-inner h1 {
  margin-top: 8px;
  font-family: var(--font-display);
  font-size: 26px;
  font-weight: 800;
  letter-spacing: 0.03em;
}

.boot-inner p {
  color: var(--text-3);
  font-size: 12.5px;
}

.boot-track {
  width: 196px;
  height: 4px;
  margin-top: 14px;
  border: 1px solid var(--border-strong);
  border-radius: 2px;
  background: var(--surface-2);
  overflow: hidden;
}

.boot-track span {
  display: block;
  width: 44%;
  height: 100%;
  background: var(--ink);
  animation: boot-slide 1.2s var(--ease) infinite;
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
