<template>
  <main class="page">
    <header class="hero">
      <div>
        <p class="eyebrow">Golang Microservices</p>
        <h1>Ops Dashboard</h1>
        <p class="muted">Auth, Products, Orders, Payments via REST gateway</p>
      </div>
      <div class="token-box" v-if="token">
        <p class="muted">Token active</p>
        <code>{{ token.slice(0, 32) }}...</code>
        <button @click="clear">Sign out</button>
      </div>
    </header>

    <section class="grid">
      <AuthPanel @logged-in="onLogin" />
      <div class="card">
        <h2>Session</h2>
        <div class="row">
          <button :disabled="!token" @click="onValidate">Validate Token</button>
          <span class="muted" v-if="userId">User: {{ userId }}</span>
        </div>
        <p class="muted" v-if="validateMsg">{{ validateMsg }}</p>
      </div>
    </section>

    <section class="grid">
      <ProductPanel :token="token" @select="productId = $event" />
      <OrderPanel :token="token" />
    </section>

    <section class="card">
      <h2>State</h2>
      <div class="state">
        <div>
          <div class="label">User ID</div>
          <div class="value">{{ userId || '—' }}</div>
        </div>
        <div>
          <div class="label">Product ID</div>
          <div class="value">{{ productId || '—' }}</div>
        </div>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import AuthPanel from './components/AuthPanel.vue'
import ProductPanel from './components/ProductPanel.vue'
import OrderPanel from './components/OrderPanel.vue'
import { validate } from './api/client'

const token = ref<string | null>(null)
const userId = ref('')
const validateMsg = ref('')
const productId = ref('')

function onLogin(t: string) {
  token.value = t
  validateMsg.value = ''
}

async function onValidate() {
  if (!token.value) return
  try {
    const res = await validate(token.value)
    userId.value = res.user_id || res.userId || ''
    validateMsg.value = res.valid ? 'Token valid' : 'Token invalid'
  } catch (err: any) {
    validateMsg.value = err.message
  }
}

function clear() {
  token.value = null
  userId.value = ''
  validateMsg.value = ''
  productId.value = ''
}
</script>

<style scoped>
:global(body) { margin: 0; font-family: 'Inter', system-ui, -apple-system, sans-serif; background: #f8fafc; color: #0f172a; }
.page { max-width: 1100px; margin: 0 auto; padding: 1.5rem; display: flex; flex-direction: column; gap: 1rem; }
.hero { display: flex; justify-content: space-between; align-items: center; gap: 1rem; }
.eyebrow { letter-spacing: 0.08em; text-transform: uppercase; font-size: 0.75rem; color: #0ea5e9; margin: 0 0 0.25rem; }
h1 { margin: 0; }
.muted { color: #475569; }
.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(320px, 1fr)); gap: 1rem; }
.card { border: 1px solid #e2e8f0; padding: 1rem; border-radius: 12px; background: #fff; box-shadow: 0 10px 30px rgba(15, 23, 42, 0.08); }
.row { display: flex; align-items: center; gap: 0.5rem; }
.token-box { border: 1px dashed #94a3b8; padding: 0.75rem; border-radius: 10px; max-width: 340px; }
.token-box code { display: block; margin: 0.25rem 0; font-size: 0.85rem; }
button { padding: 0.5rem 0.9rem; border: none; border-radius: 8px; background: #111827; color: #fff; cursor: pointer; }
.state { display: flex; gap: 2rem; }
.label { font-size: 0.85rem; color: #475569; }
.value { font-weight: 600; }
@media (max-width: 720px) {
  .hero { flex-direction: column; align-items: flex-start; }
  .state { flex-direction: column; }
}
</style>
