export interface Product {
  id: string
  name: string
  category: string
  price: number
  stock: number
}

export interface OrderItem {
  product_id: string
  quantity: number
  price: number
}

export interface Order {
  id: string
  user_id: string
  items: OrderItem[]
  subtotal: number
  status: string
}

export interface OrderResponse {
  order: Order
  payment_id: string
}

export interface Payment {
  id: string
  order_id: string
  status: string
  amount: number
}
