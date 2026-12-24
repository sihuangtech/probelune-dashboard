<script setup lang="ts">
import { reactive, ref } from 'vue'
import { api, user } from '../lib/api'
import type { User } from '../lib/models'
import { t } from '../lib/i18n'
import AppTools from '../components/AppTools.vue'
import TideWater from '../components/TideWater.vue'
const props = defineProps<{ initialized: boolean; demoAvailable: boolean }>()
const emit = defineEmits<{ signedIn: [] }>()
const form = reactive({ username: '', password: '', setupToken: '' })
const busy = ref(false),
  error = ref('')
async function submit() {
  busy.value = true
  error.value = ''
  try {
    const data = await api<{ user: User }>(
      props.initialized ? '/auth/login' : '/auth/setup',
      'POST',
      { username: form.username, password: form.password },
      { 'X-Setup-Token': form.setupToken },
    )
    user.value = data.user
    emit('signedIn')
  } catch (e) {
    error.value = String(e)
  } finally {
    busy.value = false
  }
}
async function enterDemo() {
  busy.value = true
  error.value = ''
  try {
    const data = await api<{ user: User }>('/auth/demo/login', 'POST', {})
    user.value = data.user
    emit('signedIn')
  } catch (e) {
    error.value = String(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <div class="login-layout">
    <section class="login-story">
      <TideWater :level="38" />
      <div class="brand">
        <img src="/favicon.svg" alt="" width="40" height="40" />{{ t('appName') }}
      </div>
      <h1>{{ t('tagline') }}</h1>
      <p>{{ t('nodeHint') }}</p>
    </section>
    <div class="login-panel">
      <header class="entry-tools"><AppTools /></header>
      <section class="login-form">
        <h2>{{ t('loginHeading') }}</h2>
        <p class="muted">{{ t(initialized ? 'connect' : 'secureHint') }}</p>
        <el-form label-position="top" @submit.prevent="submit"
          ><el-form-item :label="t('username')"
            ><el-input v-model="form.username" autocomplete="username" /></el-form-item
          ><el-form-item :label="t('password')"
            ><el-input
              v-model="form.password"
              type="password"
              show-password
              :autocomplete="initialized ? 'current-password' : 'new-password'" /></el-form-item
          ><el-form-item v-if="!initialized" :label="t('setupToken')"
            ><el-input v-model="form.setupToken" type="password" show-password /></el-form-item
          ><el-alert v-if="error" :title="error" type="error" :closable="false" /><el-button
            class="full-width"
            type="primary"
            native-type="submit"
            :loading="busy"
            >{{ t(initialized ? 'login' : 'setup') }}</el-button
          ></el-form
        >
        <div v-if="props.demoAvailable" class="demo-entry">
          <el-divider>{{ t('or') }}</el-divider>
          <el-button class="full-width" :loading="busy" @click="enterDemo">{{
            t('enterDemo')
          }}</el-button>
          <p class="muted">{{ t('demoEntryHint') }}</p>
        </div>
        <p class="muted" style="margin-top: 24px">
          <router-link to="/privacy">{{ t('privacyPolicy') }}</router-link>
        </p>
      </section>
    </div>
  </div>
</template>
