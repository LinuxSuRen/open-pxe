<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Connection, Lock, Monitor, User } from '@element-plus/icons-vue'
import { auth } from '@/auth/store'

const router = useRouter()
const route = useRoute()
const form = reactive({ username: 'admin', password: '' })
const loading = ref(false)
const error = ref('')

async function handleLogin() {
  if (!form.username.trim() || !form.password) {
    error.value = '请输入账号和密码'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const user = await auth.login(form.username.trim(), form.password)
    ElMessage.success('登录成功')
    if (user.mustChangePassword) {
      await router.replace({ name: 'change-password' })
      return
    }
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    if (redirect.startsWith('/') && !redirect.startsWith('/login')) {
      await router.replace(redirect)
    } else {
      await router.replace({ name: 'overview' })
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login">
    <section class="login__brand">
      <div class="brand-row">
        <img src="/logo.svg" alt="OpenPXE" />
        <span>OPENPXE</span>
      </div>
      <div class="brand-copy">
        <p class="eyebrow">NETWORK PROVISIONING / 01</p>
        <h1>开机，<br />然后用一条网线装好它。</h1>
        <p class="lede">
          把 ISO 变成可启动的网络装机服务。DHCP、TFTP、iPXE 菜单与 Ubuntu 自动安装，
          都在一个控制台里完成。
        </p>
      </div>
      <ol class="flow">
        <li>
          <span>01</span>
          <div><strong>上传系统镜像</strong><small>自动识别发行版，提取内核与 initrd</small></div>
        </li>
        <li>
          <span>02</span>
          <div><strong>发布启动菜单</strong><small>按架构、主机与安装方式组织启动项</small></div>
        </li>
        <li>
          <span>03</span>
          <div><strong>客户端网络启动</strong><small>命中绑定主机后无人值守完成安装</small></div>
        </li>
      </ol>
      <div class="brand-foot">
        <span>Apache-2.0</span>
        <a href="https://github.com/LinuxSuRen/open-pxe" target="_blank" rel="noreferrer">LinuxSuRen/open-pxe</a>
      </div>
    </section>

    <section class="login__form">
      <div class="form-card">
        <div class="form-card__mark">
          <img src="/logo.svg" alt="" />
        </div>
        <h2>登录管理台</h2>
        <p class="form-card__sub">输入管理员账号，继续管理装机网络。</p>

        <el-alert
          v-if="auth.error"
          class="form-card__alert"
          :title="auth.error"
          type="warning"
          show-icon
          :closable="false"
        />
        <el-alert
          v-if="error"
          class="form-card__alert"
          :title="error"
          type="error"
          show-icon
          :closable="false"
        />

        <el-form label-position="top" size="large" @submit.prevent="handleLogin">
          <el-form-item label="管理员账号">
            <el-input v-model="form.username" placeholder="admin" :prefix-icon="User" autocomplete="username" />
          </el-form-item>
          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              type="password"
              show-password
              placeholder="输入管理员密码"
              :prefix-icon="Lock"
              autocomplete="current-password"
              @keyup.enter="handleLogin"
            />
          </el-form-item>
          <el-button class="submit" type="primary" size="large" :loading="loading" @click="handleLogin">
            进入控制台
          </el-button>
        </el-form>

        <div class="form-card__hint">
          <el-icon :size="15"><Monitor /></el-icon>
          <span>首次启动的初始密码只输出一次，并保存在服务端数据目录的 <code>initial-admin-password</code> 文件中。</span>
        </div>
        <div class="form-card__hint">
          <el-icon :size="15"><Connection /></el-icon>
          <span>建议通过内网访问本控制台；首次登录后请立即修改密码。</span>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.login {
  display: grid;
  min-height: 100dvh;
  grid-template-columns: minmax(0, 1.08fr) minmax(480px, 0.92fr);
  background: var(--paper);
}

.login__brand {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 40px 56px;
  background:
    linear-gradient(140deg, rgba(249, 115, 22, 0.09), transparent 44%),
    var(--ink-900);
  color: #f8f4ec;
}

.brand-row {
  display: flex;
  align-items: center;
  gap: 12px;
  font-family: var(--font-mono);
  font-size: 12px;
  letter-spacing: 0.22em;
}

.brand-row img {
  width: 34px;
  height: 34px;
  border-radius: 9px;
}

.brand-copy {
  max-width: 620px;
  margin: 32px 0;
}

.eyebrow {
  margin: 0 0 18px;
  color: #f9a66d;
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: 0.18em;
}

.brand-copy h1 {
  margin: 0 0 22px;
  font-size: clamp(36px, 4.5vw, 62px);
  font-weight: 680;
  letter-spacing: -0.035em;
  line-height: 1.12;
}

.lede {
  max-width: 520px;
  margin: 0;
  color: #cbd5e1;
  font-size: 15px;
  line-height: 1.8;
}

.flow {
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-width: 540px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.flow li {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 16px 0;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.flow li > span {
  padding-top: 2px;
  color: #f9a66d;
  font-family: var(--font-mono);
  font-size: 11px;
}

.flow li div {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.flow strong {
  font-size: 14px;
  font-weight: 600;
}

.flow small {
  color: #98a2b3;
  font-size: 12px;
}

.brand-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: #667085;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.brand-foot a {
  color: #98a2b3;
}

.login__form {
  display: grid;
  padding: 40px 28px;
  place-items: center;
}

.form-card {
  width: min(100%, 420px);
  padding: 36px;
  border: 1px solid var(--line);
  border-radius: 22px;
  background: var(--panel);
  box-shadow: var(--shadow-card);
}

.form-card__mark {
  display: none;
}

.form-card h2 {
  margin: 0;
  font-size: 26px;
  font-weight: 680;
  letter-spacing: -0.02em;
}

.form-card__sub {
  margin: 8px 0 26px;
  color: var(--text-muted);
  font-size: 13.5px;
}

.form-card__alert {
  margin-bottom: 16px;
}

.submit {
  width: 100%;
  margin-top: 4px;
}

.form-card__hint {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 18px;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.65;
}

.form-card__hint code {
  padding: 1px 4px;
  border-radius: 4px;
  background: var(--paper-deep);
  color: var(--text-secondary);
  font-size: 10.5px;
}

@media (max-width: 1100px) {
  .login {
    grid-template-columns: minmax(0, 0.9fr) minmax(430px, 1.1fr);
  }

  .login__brand {
    padding: 32px 36px;
  }

  .brand-copy h1 {
    font-size: 40px;
  }
}

@media (max-width: 860px) {
  .login {
    display: block;
    background:
      linear-gradient(160deg, rgba(249, 115, 22, 0.12), transparent 40%),
      var(--ink-900);
  }

  .login__brand {
    min-height: auto;
    padding: 26px 22px 8px;
    background: transparent;
  }

  .brand-copy,
  .flow {
    display: none;
  }

  .brand-foot {
    display: none;
  }

  .login__form {
    padding: 22px 16px 40px;
  }

  .form-card {
    padding: 28px 22px;
  }

  .form-card__mark {
    display: block;
    margin-bottom: 18px;
  }

  .form-card__mark img {
    width: 44px;
    height: 44px;
    border-radius: 12px;
  }
}

@media (max-width: 420px) {
  .form-card {
    padding: 24px 18px;
  }

  .form-card h2 {
    font-size: 23px;
  }
}
</style>
