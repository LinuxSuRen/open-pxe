<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { CopyDocument } from '@element-plus/icons-vue'
import { copyText } from '@/utils/clipboard'

const props = defineProps<{
  text: string
  label?: string
}>()

const copied = ref(false)

async function handleCopy() {
  const ok = await copyText(props.text)
  if (!ok) {
    ElMessage.error('复制失败，请手动选择复制')
    return
  }
  copied.value = true
  ElMessage.success('已复制')
  window.setTimeout(() => {
    copied.value = false
  }, 1600)
}
</script>

<template>
  <el-button text size="small" :icon="CopyDocument" @click="handleCopy">
    {{ copied ? '已复制' : (label ?? '复制') }}
  </el-button>
</template>
