<script setup lang="ts">
import { Grid, List } from '@element-plus/icons-vue'
import type { ListView } from '@/utils/listView'

defineProps<{
  modelValue: ListView
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: ListView): void
}>()
</script>

<template>
  <div class="view-toggle" role="group" aria-label="切换列表视图">
    <button
      type="button"
      class="view-toggle__btn"
      :class="{ 'view-toggle__btn--active': modelValue === 'table' }"
      aria-label="表格视图"
      @click="emit('update:modelValue', 'table')"
    >
      <el-icon :size="15"><List /></el-icon>
    </button>
    <button
      type="button"
      class="view-toggle__btn"
      :class="{ 'view-toggle__btn--active': modelValue === 'cards' }"
      aria-label="卡片视图"
      @click="emit('update:modelValue', 'cards')"
    >
      <el-icon :size="15"><Grid /></el-icon>
    </button>
  </div>
</template>

<style scoped>
.view-toggle {
  display: inline-flex;
  padding: 2px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--panel);
}

.view-toggle__btn {
  display: grid;
  width: 30px;
  height: 28px;
  place-items: center;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  cursor: pointer;
}

.view-toggle__btn--active {
  background: var(--paper-deep);
  color: var(--text);
}
</style>
