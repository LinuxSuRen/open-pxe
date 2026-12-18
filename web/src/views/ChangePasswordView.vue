<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Lock } from '@element-plus/icons-vue'
import { auth } from '@/auth/store'

const router = useRouter()
const form = reactive({ oldPassword: '', newPassword: '', confirm: '' })
const loading = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (form.newPassword.length < 10) {
    error.value = '新密码至少需要 10 个字符'
    return
  }
  if (form.newPassword !== form.confirm) {
    error.value = '两次输入的新密码不一致'
    return
  }
  loading.value = true
  try {
    await auth.changePassword(form.oldPassword, form.newPassword)
    ElMessage.success('密码已更新')
    await router.replace({ name: 'overview' })
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="change">
    <div class="change__card">
      <div class="change__head">
        <img src="/logo.svg" alt="OpenPXE" />
        <div>
          <h1>设置新的管理员密码</h1>
          <p>初始密码只用于首次登录。修改成功后，服务端的初始密码文件会被删除。</p>
        </div>
      </div>

      <el-alert
        v-if="auth.user?.mustChangePassword"
        title="首次登录必须先修改密码，完成后才能进入控制台。"
        type="warning"
        show-icon
        :closable="false"
        class="change__alert"
      />
      <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="change__alert" />

      <el-form label-position="top" size="large" @submit.prevent="submit">
        <el-form-item label="当前密码">
          <el-input
            v-model="form.oldPassword"
            type="password"
            show-password
            :prefix-icon="Lock"
            autocomplete="current-password"
          />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input
            v-model="form.newPassword"
            type="password"
            show-password
            :prefix-icon="Lock"
            autocomplete="new-password"
          />
          <span class="field-hint">至少 10 个字符，建议混合大小写、数字和符号。</span>
        </el-form-item>
        <el-form-item label="确认新密码">
          <el-input
            v-model="form.confirm"
            type="password"
            show-password
            :prefix-icon="Lock"
            autocomplete="new-password"
            @keyup.enter="submit"
          />
        </el-form-item>
        <el-button class="change__submit" type="primary" size="large" :loading="loading" @click="submit">
          保存新密码
        </el-button>
      </el-form>

      <p class="change__foot">
        忘记密码时可以停止服务，删除数据目录中的数据库后重新初始化，但这会丢失全部配置。
      </p>
    </div>
  </div>
</template>

<style scoped>
.change {
  display: grid;
  min-height: 100dvh;
  padding: 28px 16px;
  background:
    radial-gradient(circle at 20% 10%, rgba(249, 115, 22, 0.09), transparent 32%),
    var(--paper);
  place-items: center;
}

.change__card {
  width: min(100%, 520px);
  padding: 34px;
  border: 1px solid var(--line);
  border-radius: 22px;
  background: var(--panel);
  box-shadow: var(--shadow-card);
}

.change__head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  margin-bottom: 22px;
}

.change__head img {
  width: 44px;
  height: 44px;
  border-radius: 12px;
}

.change__head h1 {
  margin: 2px 0 6px;
  font-size: 22px;
  font-weight: 680;
  letter-spacing: -0.02em;
}

.change__head p {
  margin: 0;
  color: var(--text-muted);
  font-size: 12.5px;
  line-height: 1.65;
}

.change__alert {
  margin-bottom: 18px;
}

.field-hint {
  margin-top: 6px;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.5;
}

.change__submit {
  width: 100%;
  margin-top: 6px;
}

.change__foot {
  margin: 22px 0 0;
  padding-top: 16px;
  border-top: 1px solid var(--line);
  color: var(--text-muted);
  font-size: 11px;
  line-height: 1.6;
}

@media (max-width: 480px) {
  .change {
    padding: 16px 12px;
  }

  .change__card {
    padding: 24px 18px;
  }
}
</style>
