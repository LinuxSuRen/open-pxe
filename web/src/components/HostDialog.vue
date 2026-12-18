<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { createHost, updateHost } from '@/api/hosts'
import { listEntries } from '@/api/entries'
import type { Entry, Host, HostPayload } from '@/api/types'

const props = defineProps<{
  modelValue: boolean
  host: Host | null
  presetMac?: string
  presetName?: string
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: boolean): void
  (event: 'saved'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value),
})

const entries = ref<Entry[]>([])
const loadingEntries = ref(false)
const saving = ref(false)
const error = ref('')
const form = reactive({
  name: '',
  mac: '',
  entryId: null as number | null,
  ip: '',
  note: '',
  enabled: true,
})

const editing = computed(() => !!props.host)

function reset() {
  const host = props.host
  form.name = host?.name ?? props.presetName ?? ''
  form.mac = host?.mac ?? props.presetMac ?? ''
  form.entryId = host?.entryId ?? null
  form.ip = host?.ip ?? ''
  form.note = host?.note ?? ''
  form.enabled = host?.enabled ?? true
  error.value = ''
}

async function loadEntries() {
  loadingEntries.value = true
  try {
    entries.value = (await listEntries()).filter((entry) => entry.enabled)
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loadingEntries.value = false
  }
}

watch(visible, (open) => {
  if (open) {
    reset()
    void loadEntries()
  }
})

async function submit() {
  error.value = ''
  if (!form.mac.trim()) {
    error.value = '请填写 MAC 地址'
    return
  }
  if (!/^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$/.test(form.mac.trim())) {
    error.value = 'MAC 地址格式应为 aa:bb:cc:dd:ee:ff'
    return
  }
  const payload: HostPayload = {
    name: form.name.trim(),
    mac: form.mac.trim().toLowerCase(),
    entry_id: form.entryId,
    ip: form.ip.trim(),
    note: form.note.trim(),
    enabled: form.enabled,
  }
  saving.value = true
  try {
    if (props.host) {
      await updateHost(props.host.id, payload)
      ElMessage.success('主机已更新')
    } else {
      await createHost(payload)
      ElMessage.success('主机已绑定')
    }
    emit('saved')
    visible.value = false
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="editing ? '编辑绑定主机' : '绑定新主机'"
    width="580px"
    :close-on-click-modal="!saving"
    :close-on-press-escape="!saving"
  >
    <div class="host-form">
      <el-alert
        v-if="!loadingEntries && !entries.length"
        title="还没有启用的启动项，绑定主机前请先在「启动菜单」中创建。"
        type="warning"
        show-icon
        :closable="false"
      />
      <el-form label-position="top">
        <div class="form-grid">
          <el-form-item label="主机名称">
            <el-input v-model="form.name" maxlength="60" placeholder="例如：node-01" />
          </el-form-item>
          <el-form-item label="MAC 地址">
            <el-input v-model="form.mac" class="mono" placeholder="aa:bb:cc:dd:ee:ff" />
          </el-form-item>
        </div>
        <el-form-item label="绑定启动项">
          <el-select v-model="form.entryId" clearable :loading="loadingEntries" placeholder="留空则显示启动菜单" class="full">
            <el-option
              v-for="entry in entries"
              :key="entry.id"
              :value="entry.id"
              :label="`${entry.name}${entry.autoinstall ? ' · 自动安装' : ''}`"
            />
          </el-select>
          <span class="form-hint">绑定后，该 MAC 启动时会跳过菜单，直接进入所选启动项。</span>
        </el-form-item>
        <div class="form-grid">
          <el-form-item label="保留 IP（可选）">
            <el-input v-model="form.ip" class="mono" placeholder="192.168.150.100" />
          </el-form-item>
          <el-form-item label="启用">
            <div class="switch-row">
              <el-switch v-model="form.enabled" />
              <span>{{ form.enabled ? '绑定生效' : '已停用' }}</span>
            </div>
          </el-form-item>
        </div>
        <el-form-item label="备注">
          <el-input v-model="form.note" type="textarea" :rows="2" maxlength="200" placeholder="机房位置、用途等" />
        </el-form-item>
      </el-form>
      <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" />
    </div>
    <template #footer>
      <el-button :disabled="saving" @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ editing ? '保存修改' : '绑定主机' }}</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.host-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 14px;
}

.full {
  width: 100%;
}

.form-hint {
  display: block;
  margin-top: 5px;
  color: var(--text-muted);
  font-size: 11px;
  line-height: 1.55;
}

.switch-row {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 32px;
  color: var(--text-secondary);
  font-size: 12.5px;
}

@media (max-width: 560px) {
  .form-grid {
    grid-template-columns: 1fr;
    gap: 0;
  }
}
</style>
