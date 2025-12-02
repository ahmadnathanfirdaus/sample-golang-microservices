<template>
  <section class="card">
    <div class="header">
      <h2>Order</h2>
      <span class="pill" v-if="paymentId">Payment: {{ paymentId }}</span>
    </div>
    <div class="form">
      <label>User ID <input v-model="userId" placeholder="user id" /></label>
      <label>Product ID <input v-model="productId" placeholder="product id" /></label>
      <label>Qty <input v-model.number="qty" type="number" min="1" /></label>
      <button :disabled="!token" @click="createOrder">Create Order</button>
    </div>
    <p v-if="info" class="muted">{{ info }}</p>
    <div v-if="order" class="order">
      <div><strong>{{ order.id }}</strong> – {{ order.status }}</div>
      <div>Subtotal: {{ order.subtotal }}</div>
      <ul>
        <li v-for="it in order.items" :key="it.product_id">{{ it.product_id }} x {{ it.quantity }} @ {{ it.price }}</li>
      </ul>
    </div>
    <div v-if="payment" class="order">
      <div><strong>Payment</strong> – {{ payment.status }}</div>
      <div>Amount: {{ payment.amount }}</div>
      <button :disabled="!token" @click="refreshPayment">Refresh Payment</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { createOrder, getPayment } from '../api/client'
import type { Order, Payment } from '../types'

const props = defineProps<{ token: string | null }>()
const userId = ref('')
const productId = ref('')
const qty = ref(1)
const order = ref<Order | null>(null)
const payment = ref<Payment | null>(null)
const paymentId = ref('')
const info = ref('')

async function createOrder() {
  if (!props.token) return
  info.value = ''
  payment.value = null
  order.value = null
  try {
    const resp = await createOrder(props.token, userId.value, [{ product_id: productId.value, quantity: qty.value }])
    order.value = resp.order
    paymentId.value = resp.payment_id
    info.value = `Order ${resp.order.id} created`
  } catch (err: any) {
    info.value = err.message
  }
}

async function refreshPayment() {
  if (!props.token || !paymentId.value) return
  info.value = ''
  try {
    payment.value = await getPayment(props.token, paymentId.value)
  } catch (err: any) {
    info.value = err.message
  }
}

watch(
  () => props.token,
  (t) => {
    if (!t) {
      order.value = null
      payment.value = null
      paymentId.value = ''
    }
  },
)
</script>

<style scoped>
.card { border: 1px solid #e2e8f0; padding: 1rem; border-radius: 12px; background: #fff; box-shadow: 0 10px 30px rgba(15, 23, 42, 0.08); }
.header { display: flex; align-items: center; justify-content: space-between; gap: 1rem; }
.form { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0.5rem; margin: 0.75rem 0; }
label { display: flex; flex-direction: column; font-size: 0.9rem; }
input { padding: 0.5rem; border: 1px solid #cbd5e1; border-radius: 8px; }
button { padding: 0.5rem 0.9rem; border: none; border-radius: 8px; background: #111827; color: #fff; cursor: pointer; }
.order { border: 1px solid #e2e8f0; border-radius: 10px; padding: 0.75rem; margin-top: 0.75rem; }
.muted { color: #475569; font-size: 0.85rem; }
.pill { padding: 0.3rem 0.6rem; background: #0ea5e9; color: #fff; border-radius: 999px; font-size: 0.85rem; }
ul { padding-left: 1rem; margin: 0.25rem 0 0; }
</style>
