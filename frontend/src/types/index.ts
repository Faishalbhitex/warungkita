//@types:api-response-begin
export interface ApiResponse<T> {
  success: boolean
  message?: string
  data?: T
  error?: string
}

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  limit: number
}
//@types:api-response-end

//@types:user-begin
export interface User {
  id: string
  email: string
  name: string
  phone?: string
  role: 'user' | 'admin'
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  email: string
  password: string
  name: string
  phone?: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  user: User
}
//@types:user-end

//@types:category-begin
export interface Category {
  id: string
  name: string
  slug: string
  description?: string
  image_url?: string
  is_active: boolean
  created_at: string
  updated_at: string
}
//@types:category-end

//@types:product-begin
export interface Product {
  id: string
  category_id: string
  name: string
  slug: string
  description?: string
  price: number
  stock: number
  sku?: string
  image_url?: string
  weight?: number
  is_active: boolean
  is_featured: boolean
  created_at: string
  updated_at: string
  category?: Category
}

export interface ProductListParams {
  page?: number
  limit?: number
  category_id?: string
}
//@types:product-end

//@types:order-begin
export type OrderStatus = 
  | 'pending' 
  | 'paid' 
  | 'processing' 
  | 'shipped' 
  | 'delivered' 
  | 'cancelled'

export interface OrderItem {
  id: string
  order_id: string
  product_id: string
  quantity: number
  price: number
  subtotal: number
  product?: Product
}

export interface Order {
  id: string
  user_id: string
  order_number: string
  status: OrderStatus
  total_amount: number
  shipping_cost: number
  shipping_name: string
  shipping_phone: string
  shipping_address: string
  shipping_city: string
  shipping_postal: string
  payment_method?: string
  paid_at?: string
  notes?: string
  created_at: string
  updated_at: string
  items: OrderItem[]
}

export interface CreateOrderRequest {
  items: {
    product_id: string
    quantity: number
  }[]
  shipping_info: {
    name: string
    phone: string
    address: string
    city: string
    postal: string
  }
  notes?: string
}
//@types:order-end

//@types:cart-begin
export interface CartItem {
  product: Product
  quantity: number
}
//@types:cart-end
