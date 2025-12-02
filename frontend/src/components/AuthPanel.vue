<template>
  <section class="card">
    <h2>Auth</h2>
    <label>Email <input v-model="email" type="email" /></label>
    <label>Password <input v-model="password" type="password" /></label>
    <div class="row">
      <button @click="onRegister">Register</button>
      <button @click="onLogin">Login</button>
    </div>
    <p v-if="message" class="muted">{{ message }}</p>
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { login, register } from '../api/client'

const email = ref('user@example.com')
const password = ref('secret')
const message = ref('')
const emit = defineEmits<{ (e: 'logged-in', token: string): void }>()

async function onRegister() {
  message.value = ''
  try {
    const res = await register(email.value, password.value, 'USER')
    message.value = `Registered: ${res.user_id}`
  } catch (err: any) {
    message.value = err.message
  }
}

async function onLogin() {
  message.value = ''
  try {
    const res = await login(email.value, password.value)
    emit('logged-in', res.access_token)
    message.value = 'Logged in'
  } catch (err: any) {
    message.value = err.message
  }
}

watch(email, () => (message.value = ''))
watch(password, () => (message.value = ''))
</script>

<style scoped>
.card { border: 1px solid #e2e8f0; padding: 1rem; border-radius: 12px; background: #fff; box-shadow: 0 10px 30px rgba(15, 23, 42, 0.08); }
h2 { margin: 0 0 0.5rem; }
label { display: flex; flex-direction: column; font-size: 0.9rem; margin-bottom: 0.5rem; }
input { padding: 0.5rem; border: 1px solid #cbd5e1; border-radius: 8px; }
button { padding: 0.6rem 1rem; border: none; border-radius: 8px; background: #111827; color: #fff; cursor: pointer; }
button + button { margin-left: 0.5rem; }
.row { display: flex; gap: 0.5rem; margin-top: 0.5rem; }
.muted { color: #475569; font-size: 0.85rem; margin-top: 0.5rem; }
</style>
