import type { Product, OrderResponse, Payment } from '../types'

const API_URL = import.meta.env.VITE_API_URL || '/api'

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(init.headers || {}),
    },
    ...init,
  })
  if (!res.ok) {
    const text = await res.text()
    throw new Error(text || res.statusText)
  }
  return res.json() as Promise<T>
}

export async function register(email: string, password: string, role: string) {
  return request<{ user_id: string }>('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password, role }),
  })
}

export async function login(email: string, password: string) {
  return request<{ access_token: string }>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })
}

export async function validate(accessToken: string) {
  return request<{ user_id: string; role: string; valid: boolean }>('/auth/validate', {
    headers: { Authorization: `Bearer ${accessToken}` },
  })
}

export async function createProduct(token: string, payload: { name: string; category: string; price: number; stock: number }) {
  return request<Product>('/products', {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
    body: JSON.stringify(payload),
  })
}

export async function listProducts(token: string) {
  return request<Product[]>('/products', { headers: { Authorization: `Bearer ${token}` } })
}

export async function createOrder(token: string, userId: string, items: { product_id: string; quantity: number }[]) {
  return request<OrderResponse>('/orders', {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
    body: JSON.stringify({ user_id: userId, items }),
  })
}

export async function getPayment(token: string, paymentId: string) {
  return request<Payment>(`/payments/${paymentId}`, { headers: { Authorization: `Bearer ${token}` } })
}
