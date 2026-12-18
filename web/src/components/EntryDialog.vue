<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Lock, Monitor } from '@element-plus/icons-vue'
import { createEntry, updateEntry } from '@/api/entries'
import { listImages } from '@/api/images'
import type { Arch, Entry, EntryKind, EntryPayload, Image } from '@/api/types'
import { archLabel, distroLabel } from '@/utils/labels'

const props = defineProps<{
  modelValue: boolean
  entry: Entry | null
  presetImageId?: number | null
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: boolean): void
  (event: 'saved'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value),
})

const images = ref<Image[]>([])
const loadingImages = ref(false)
const saving = ref(false)
const error = ref('')

const form = reactive({
  name: '',
  kind: 'image' as EntryKind,
  imageId: null as number | null,
  kernelUrl: '',
  initrdUrl: '',
  cmdline: '',
  arch: 'any' as Arch,
  autoinstall: false,
  autoinstallPassword: '',
  autoinstallUsername: 'ubuntu',
  autoinstallSshKey: '',
  autoinstallHostname: 'openpxe-node',
  autoinstallMirror: '',
  enabled: true,
  isDefault: false,
})

const readyImages = computed(() => images.value.filter((image) => image.status === 'ready'))
const selectedImage = computed(() => images.value.find((image) => image.id === form.imageId) ?? null)
const supportsAutoinstall = computed(() => selectedImage.value?.distro === 'ubuntu')
const editing = computed(() => !!props.entry)

function reset() {
  error.value = ''
  const entry = props.entry
  form.kind = entry?.kind ?? 'image'
  form.imageId = entry?.imageId ?? props.presetImageId ?? null
  form.kernelUrl = entry?.kernelUrl ?? ''
  form.initrdUrl = entry?.initrdUrl ?? ''
  form.cmdline = entry?.cmdline ?? ''
  form.arch = entry?.arch ?? 'any'
  form.autoinstall = entry?.autoinstall ?? false
  form.autoinstallPassword = ''
  form.autoinstallUsername = entry?.autoinstallUsername ?? 'ubuntu'
  form.autoinstallSshKey = entry?.autoinstallSshKey ?? ''
  form.autoinstallHostname = entry?.autoinstallHostname ?? 'openpxe-node'
  form.autoinstallMirror = entry?.autoinstallMirror ?? ''
  form.enabled = entry?.enabled ?? true
  form.isDefault = entry?.isDefault ?? false
  form.name = entry?.name ?? ''
  if (!entry && form.imageId) {
    const image = images.value.find((item) => item.id === form.imageId)
    if (image) form.name = `${distroLabel(image.distro, image.version)} 安装`
  }
}

async function loadImages() {
  loadingImages.value = true
  try {
    images.value = await listImages()
    if (!editing.value && !form.name) {
      const image = images.value.find((item) => item.id === form.imageId)
      if (image) form.name = `${distroLabel(image.distro, image.version)} 安装`
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loadingImages.value = false
  }
}

watch(visible, (open) => {
  if (open) {
    reset()
    void loadImages()
  }
})

watch(
  () => form.imageId,
  () => {
    if (form.imageId && !editing.value && !form.name) {
      const image = readyImages.value.find((item) => item.id === form.imageId)
      if (image) form.name = `${distroLabel(image.distro, image.version)} 安装`
    }
    if (!supportsAutoinstall.value) {
      form.autoinstall = false
    }
  },
)

watch(
  () => form.kind,
  (kind) => {
    if (kind === 'custom') form.autoinstall = false
  },
)

async function submit() {
  error.value = ''
  if (!form.name.trim()) {
    error.value = '请填写启动项名称'
    return
  }
  if (form.kind === 'image' && !form.imageId) {
    error.value = '请选择要启动的镜像'
    return
  }
  if (form.kind === 'custom' && !form.kernelUrl.trim()) {
    error.value = '请填写内核地址'
    return
  }
  if (form.autoinstall && !form.autoinstallPassword.trim() && !props.entry?.autoinstallPasswordSet) {
    error.value = '自动安装需要设置一个安装密码'
    return
  }
  const payload: EntryPayload = {
    name: form.name.trim(),
    kind: form.kind,
    image_id: form.kind === 'image' ? form.imageId : null,
    kernel_url: form.kind === 'custom' ? form.kernelUrl.trim() : '',
    initrd_url: form.kind === 'custom' ? form.initrdUrl.trim() : '',
    cmdline: form.cmdline.trim(),
    arch: form.arch,
    autoinstall: form.autoinstall,
    autoinstall_password: form.autoinstall ? form.autoinstallPassword : '',
    autoinstall_username: form.autoinstallUsername.trim(),
    autoinstall_ssh_key: form.autoinstall ? form.autoinstallSshKey.trim() : '',
    autoinstall_hostname: form.autoinstallHostname.trim(),
    autoinstall_mirror: form.autoinstall ? form.autoinstallMirror.trim() : '',
    enabled: form.enabled,
    is_default: form.isDefault,
  }
  saving.value = true
  try {
    if (props.entry) {
      await updateEntry(props.entry.id, payload)
      ElMessage.success('启动项已更新')
    } else {
      await createEntry(payload)
      ElMessage.success('启动项已创建')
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
    :title="editing ? '编辑启动项' : '新建启动项'"
    width="680px"
    :close-on-click-modal="!saving"
    :close-on-press-escape="!saving"
  >
    <div class="entry-form">
      <el-alert
        v-if="!readyImages.length && form.kind === 'image'"
        title="还没有可用的镜像，请先在「装机镜像」中导入并等待解析完成。"
        type="warning"
        show-icon
        :closable="false"
      />

      <el-form label-position="top">
        <div class="form-grid">
          <el-form-item label="启动项名称">
            <el-input v-model="form.name" maxlength="80" placeholder="例如：Ubuntu 24.04 自动安装" />
          </el-form-item>
          <el-form-item label="类型">
            <el-radio-group v-model="form.kind">
              <el-radio-button value="image">镜像启动</el-radio-button>
              <el-radio-button value="custom">自定义内核</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </div>

        <template v-if="form.kind === 'image'">
          <el-form-item label="系统镜像">
            <el-select
              v-model="form.imageId"
              :loading="loadingImages"
              placeholder="选择一个已就绪的镜像"
              class="full"
            >
              <el-option
                v-for="image in readyImages"
                :key="image.id"
                :value="image.id"
                :label="`${distroLabel(image.distro, image.version)} · ${archLabel(image.arch)} · ${image.isoName}`"
              />
            </el-select>
          </el-form-item>
        </template>

        <template v-else>
          <div class="form-grid">
            <el-form-item label="内核 URL">
              <el-input v-model="form.kernelUrl" placeholder="https://example.com/vmlinuz 或 /boot/custom/vmlinuz" />
            </el-form-item>
            <el-form-item label="initrd URL">
              <el-input v-model="form.initrdUrl" placeholder="https://example.com/initrd，可留空" />
            </el-form-item>
          </div>
          <p class="form-hint">相对路径会基于服务地址拼接；留空 initrd 时只能启动不依赖 initrd 的内核。</p>
        </template>

        <div class="form-grid">
          <el-form-item label="适用架构">
            <el-select v-model="form.arch" class="full">
              <el-option value="any" label="通用（任意架构）" />
              <el-option value="arm64" label="ARM64 / aarch64" />
              <el-option value="amd64" label="x86_64 / amd64" />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <div class="switch-row">
              <el-switch v-model="form.enabled" />
              <span>{{ form.enabled ? '在启动菜单中显示' : '暂时隐藏' }}</span>
            </div>
          </el-form-item>
        </div>

        <el-form-item label="内核参数">
          <el-input
            v-model="form.cmdline"
            type="textarea"
            :rows="2"
            maxlength="2000"
            placeholder="追加的内核参数，例如 console=ttyAMA0,115200 或 inst.repo=..."
          />
          <span class="form-hint">会自动附加 ip=dhcp、ISO 地址等必需参数。</span>
        </el-form-item>

        <el-form-item>
          <div class="default-row">
            <el-switch v-model="form.isDefault" />
            <span>设为默认启动项（菜单超时后自动进入）</span>
          </div>
        </el-form-item>
      </el-form>

      <section class="autoinstall" :class="{ 'autoinstall--disabled': !supportsAutoinstall || form.kind !== 'image' }">
        <div class="autoinstall__head">
          <div>
            <strong>Ubuntu 自动安装</strong>
            <p>生成 NoCloud autoinstall 配置，客户端启动后自动完成系统安装。</p>
          </div>
          <el-switch
            v-model="form.autoinstall"
            :disabled="!supportsAutoinstall || form.kind !== 'image'"
          />
        </div>
        <p v-if="!supportsAutoinstall" class="form-hint">仅 Ubuntu 镜像支持自动安装。其他系统可先在启动参数中自定义安装方式。</p>
        <template v-if="form.autoinstall">
          <el-alert
            title="自动安装会清空目标磁盘，请确认该启动项只用于新机器。"
            type="warning"
            show-icon
            :closable="false"
            class="autoinstall__alert"
          />
          <div class="form-grid">
            <el-form-item label="安装用户名">
              <el-input v-model="form.autoinstallUsername" placeholder="ubuntu" />
            </el-form-item>
            <el-form-item label="主机名">
              <el-input v-model="form.autoinstallHostname" placeholder="openpxe-node" />
            </el-form-item>
          </div>
          <el-form-item label="安装密码">
            <el-input
              v-model="form.autoinstallPassword"
              type="password"
              show-password
              :prefix-icon="Lock"
              :placeholder="editing && entry?.autoinstallPasswordSet ? '留空则保持现有密码' : '至少 6 个字符'"
            />
            <span class="form-hint">密码会在服务端转换为 SHA-512 哈希，仅用于生成安装配置。</span>
          </el-form-item>
          <el-form-item label="系统软件源（可选）">
            <el-input
              v-model="form.autoinstallMirror"
              placeholder="http://mirrors.aliyun.com/ubuntu-ports/"
            />
            <span class="form-hint">
              安装完成后写入目标系统的 apt 源；安装阶段仍需要安装器能访问 Ubuntu 归档或本地镜像代理。
              ARM64 使用 ubuntu-ports，x86_64 使用 ubuntu；留空则保留官方源。
            </span>
          </el-form-item>
          <el-form-item label="SSH 公钥（可选）">
            <el-input
              v-model="form.autoinstallSshKey"
              type="textarea"
              :rows="3"
              placeholder="ssh-ed25519 AAAA... user@example.com"
            />
          </el-form-item>
        </template>
      </section>

      <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" />
      <div class="entry-form__note">
        <el-icon :size="14"><Monitor /></el-icon>
        <span>绑定主机 MAC 到该启动项后，该机器会跳过菜单直接进入安装。</span>
      </div>
    </div>

    <template #footer>
      <el-button :disabled="saving" @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submit">{{ editing ? '保存修改' : '创建启动项' }}</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.entry-form {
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

.switch-row,
.default-row {
  display: flex;
  align-items: center;
  gap: 9px;
  min-height: 32px;
  color: var(--text-secondary);
  font-size: 12.5px;
}

.autoinstall {
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 13px;
  background: #fcfaf5;
}

.autoinstall--disabled {
  opacity: 0.82;
}

.autoinstall__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.autoinstall__head strong {
  font-size: 14px;
}

.autoinstall__head p {
  margin: 4px 0 0;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.55;
}

.autoinstall__alert {
  margin: 14px 0;
}

.entry-form__note {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-muted);
  font-size: 11.5px;
}

@media (max-width: 640px) {
  .form-grid {
    grid-template-columns: 1fr;
    gap: 0;
  }
}
</style>
