<template>
  <section class="card">
    <div class="header">
      <h2>Products</h2>
      <button :disabled="!token" @click="fetchProducts">Refresh</button>
    </div>
    <div class="form">
      <input v-model="name" placeholder="Name" />
      <input v-model="category" placeholder="Category" />
      <input v-model.number="price" type="number" placeholder="Price" />
      <input v-model.number="stock" type="number" placeholder="Stock" />
      <button :disabled="!token" @click="create">Add</button>
    </div>
    <p v-if="info" class="muted">{{ info }}</p>
    <div class="list">
      <div v-for="p in products" :key="p.id" class="item">
        <div>
          <strong>{{ p.name }}</strong>
          <div class="muted">{{ p.category }}</div>
        </div>
        <div>{{ p.price }} / stock {{ p.stock }}</div>
        <button @click="select(p.id)">Use</button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { createProduct, listProducts } from '../api/client'
import type { Product } from '../types'

const props = defineProps<{ token: string | null }>()
const emit = defineEmits<{ (e: 'select', id: string): void }>()

const name = ref('Pen')
const category = ref('Stationery')
const price = ref(500)
const stock = ref(20)
const products = ref<Product[]>([])
const info = ref('')

async function fetchProducts() {
  if (!props.token) return
  info.value = ''
  try {
    products.value = await listProducts(props.token)
    info.value = `Loaded ${products.value.length} products`
  } catch (err: any) {
    info.value = err.message
  }
}

async function create() {
  if (!props.token) return
  info.value = ''
  try {
    const p = await createProduct(props.token, { name: name.value, category: category.value, price: price.value, stock: stock.value })
    products.value = [p, ...products.value]
    info.value = `Created ${p.id}`
  } catch (err: any) {
    info.value = err.message
  }
}

function select(id: string) {
  emit('select', id)
}

watch(
  () => props.token,
  (t) => {
    if (t) fetchProducts()
  },
)
</script>

<style scoped>
.card { border: 1px solid #e2e8f0; padding: 1rem; border-radius: 12px; background: #fff; box-shadow: 0 10px 30px rgba(15, 23, 42, 0.08); }
.header { display: flex; align-items: center; justify-content: space-between; }
.form { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0.5rem; margin: 0.75rem 0; }
input { padding: 0.5rem; border: 1px solid #cbd5e1; border-radius: 8px; }
button { padding: 0.5rem 0.9rem; border: none; border-radius: 8px; background: #111827; color: #fff; cursor: pointer; }
.list { display: flex; flex-direction: column; gap: 0.5rem; }
.item { display: flex; justify-content: space-between; align-items: center; padding: 0.6rem; border: 1px solid #e2e8f0; border-radius: 10px; }
.muted { color: #475569; font-size: 0.85rem; }
</style>
