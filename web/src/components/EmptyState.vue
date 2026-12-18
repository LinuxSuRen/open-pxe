<script setup lang="ts">
import { Files } from '@element-plus/icons-vue'

defineProps<{
  title: string
  description?: string
}>()
</script>

<template>
  <div class="empty-state">
    <div class="empty-state__icon">
      <slot name="icon">
        <el-icon :size="22"><Files /></el-icon>
      </slot>
    </div>
    <strong>{{ title }}</strong>
    <p v-if="description">{{ description }}</p>
    <div class="empty-state__actions">
      <slot name="actions" />
    </div>
  </div>
</template>

<style scoped>
.empty-state {
  display: flex;
  align-items: center;
  flex-direction: column;
  justify-content: center;
  padding: 52px 20px;
  text-align: center;
}

.empty-state__icon {
  display: grid;
  width: 52px;
  height: 52px;
  margin-bottom: 14px;
  place-items: center;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--panel-strong);
  color: var(--accent);
  box-shadow: var(--shadow-card);
}

.empty-state strong {
  font-size: 15px;
  font-weight: 650;
}

.empty-state p {
  max-width: 420px;
  margin: 6px 0 0;
  color: var(--text-muted);
  font-size: 13px;
  line-height: 1.65;
}

.empty-state__actions {
  display: flex;
  gap: 8px;
  margin-top: 18px;
}

.empty-state__actions:empty {
  display: none;
}
</style>
