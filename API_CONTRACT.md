# Kontrak API WarungKita v1

Dokumen ini menyediakan dokumentasi detail untuk API e-commerce WarungKita, yang dirancang untuk membantu pengembang frontend berintegrasi dengan layanan backend.

## Informasi Dasar

- **Base URL**: `http://localhost:8080/api/v1`
- **Format Respons**: Semua respons API dalam format JSON.
- **Format Kesalahan**: Kegagalan permintaan akan mengembalikan objek JSON dengan kunci `success: false` dan `error`.
  ```json
  {
    "success": false,
    "error": "Pesan error yang menjelaskan masalah."
  }
  ```
- **Format Sukses**: Permintaan yang berhasil akan mengembalikan objek JSON dengan kunci `success: true`, `message`, dan `data`.
  ```json
  {
    "success": true,
    "message": "Deskripsi singkat tentang respons.",
    "data": { ... } // atau [ ... ]
  }
  ```

## Otentikasi & Peran

- **Skema Otentikasi**: JWT Bearer Token.
- **Cara Mendapatkan Token**: Kirim permintaan `POST` ke `/api/v1/auth/login` dengan email dan password. API akan mengembalikan `access_token` dan `refresh_token`.
- **Cara Menggunakan Token**: Sertakan header `Authorization` di setiap permintaan yang memerlukan otentikasi.
  ```
  Authorization: Bearer <access_token>
  ```
- **Peran Pengguna**:
  - `user`: Peran default. Dapat melihat profil, membuat pesanan, dan melihat riwayat pesanan mereka.
  - `admin`: Memiliki semua hak `user`, ditambah kemampuan untuk mengelola produk, kategori, dan semua pesanan.

---

## Endpoint API

### 1. Health Check

Endpoint ini digunakan untuk memverifikasi bahwa layanan API sedang berjalan.

- **Endpoint**: `GET /health`
- **Otentikasi**: Tidak perlu
- **Contoh Permintaan**:
  ```bash
  curl -X GET http://localhost:8080/health
  ```
- **Respons Sukses (200 OK)**:
  ```json
  {
    "status": "ok",
    "message": "WarungKita API is running"
  }
  ```

### 2. Otentikasi (`/auth`)

#### 2.1. Registrasi Pengguna

- **Endpoint**: `POST /api/v1/auth/register`
- **Otentikasi**: Publik
- **Deskripsi**: Mendaftarkan pengguna baru.
- **Request Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "password123",
    "name": "Nama User",
    "phone": "081234567890"
  }
  ```
- **Respons Sukses (201 Created)**:
  ```json
  {
    "success": true,
    "message": "User registered successfully",
    "data": {
      "id": "...",
      "email": "user@example.com",
      "name": "Nama User",
      "role": "user",
      ...
    }
  }
  ```

#### 2.2. Login Pengguna

- **Endpoint**: `POST /api/v1/auth/login`
- **Otentikasi**: Publik
- **Deskripsi**: Mengautentikasi pengguna dan mengembalikan token.
- **Request Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "password123"
  }
  ```
- **Respons Sukses (200 OK)**:
  ```json
  {
    "success": true,
    "message": "Login successful",
    "data": {
      "access_token": "...",
      "refresh_token": "...",
      "user": { ... }
    }
  }
  ```

### 3. Produk & Kategori (Publik)

#### 3.1. Dapatkan Semua Kategori

- **Endpoint**: `GET /api/v1/categories`
- **Otentikasi**: Publik
- **Deskripsi**: Mengambil daftar semua kategori yang aktif.
- **Respons Sukses (200 OK)**:
  ```json
  {
    "success": true,
    "message": "Categories retrieved successfully",
    "data": [
      {
        "id": "...",
        "name": "Elektronik",
        "slug": "elektronik",
        ...
      }
    ]
  }
  ```

#### 3.2. Dapatkan Semua Produk

- **Endpoint**: `GET /api/v1/products`
- **Otentikasi**: Publik
- **Deskripsi**: Mengambil daftar produk dengan paginasi.
- **Query Params**:
  - `page` (opsional, default: 1)
  - `limit` (opsional, default: 10)
  - `category_id` (opsional)
- **Respons Sukses (200 OK)**:
  ```json
  {
    "success": true,
    "message": "Products retrieved successfully",
    "data": {
      "products": [ { ... } ],
      "total": 15,
      "page": 1,
      "limit": 10
    }
  }
  ```

#### 3.3. Dapatkan Produk Berdasarkan ID

- **Endpoint**: `GET /api/v1/products/:id`
- **Otentikasi**: Publik
- **Deskripsi**: Mengambil detail satu produk.
- **Respons Sukses (200 OK)**:
  ```json
  {
    "success": true,
    "message": "Product retrieved successfully",
    "data": {
      "id": "...",
      "name": "iPhone 15 Pro",
      "price": 15000000,
      ...
    }
  }
  ```

### 4. Pengguna (`/me`, `/orders`)

#### 4.1. Dapatkan Profil Pengguna

- **Endpoint**: `GET /api/v1/me`
- **Otentikasi**: **User**
- **Deskripsi**: Mengambil detail profil pengguna yang sedang login.
- **Respons Sukses (200 OK)**:
  ```json
  {
    "success": true,
    "message": "Profile retrieved successfully",
    "data": {
      "id": "...",
      "email": "user@example.com",
      ...
    }
  }
  ```

#### 4.2. Buat Pesanan

- **Endpoint**: `POST /api/v1/orders`
- **Otentikasi**: **User**
- **Deskripsi**: Membuat pesanan baru.
- **Request Body**:
  ```json
  {
    "items": [
      { "product_id": "...", "quantity": 1 },
      { "product_id": "...", "quantity": 2 }
    ],
    "shipping_info": {
      "name": "Nama Penerima",
      "phone": "081234567890",
      "address": "Jalan Alamat Lengkap No. 1",
      "city": "Jakarta",
      "postal_code": "12345"
    },
    "notes": "Catatan tambahan untuk penjual."
  }
  ```
- **Respons Sukses (201 Created)**:
  ```json
  {
    "success": true,
    "message": "Order created successfully",
    "data": {
      "id": "...",
      "order_number": "ORD-...",
      "total_amount": 250000,
      "status": "pending",
      "items": [ { ... } ]
    }
  }
  ```

#### 4.3. Dapatkan Riwayat Pesanan Pengguna

- **Endpoint**: `GET /api/v1/orders`
- **Otentikasi**: **User**
- **Deskripsi**: Mengambil riwayat pesanan pengguna yang sedang login.
- **Respons Sukses (200 OK)**: Mirip dengan `GET /api/v1/products`.

### 5. Admin (`/admin`)

Semua endpoint di bawah ini memerlukan otentikasi sebagai **Admin**.

#### 5.1. Buat Kategori Baru

- **Endpoint**: `POST /api/v1/admin/categories`
- **Request Body**:
  ```json
  {
    "name": "Pakaian Pria",
    "slug": "pakaian-pria",
    "description": "Koleksi pakaian untuk pria."
  }
  ```

#### 5.2. Perbarui Kategori

- **Endpoint**: `PUT /api/v1/admin/categories/:id`
- **Request Body**: Sama seperti membuat kategori.

#### 5.3. Hapus Kategori

- **Endpoint**: `DELETE /api/v1/admin/categories/:id`

#### 5.4. Buat Produk Baru

- **Endpoint**: `POST /api/v1/admin/products`
- **Request Body**:
  ```json
  {
    "category_id": "...",
    "name": "Kemeja Lengan Panjang",
    "slug": "kemeja-lengan-panjang",
    "description": "Kemeja formal bahan katun.",
    "price": 250000,
    "stock": 100
  }
  ```

#### 5.5. Perbarui Produk

- **Endpoint**: `PUT /api/v1/admin/products/:id`
- **Request Body**: Sama seperti membuat produk.

#### 5.6. Hapus Produk

- **Endpoint**: `DELETE /api/v1/admin/products/:id`

#### 5.7. Dapatkan Semua Pesanan (Admin)

- **Endpoint**: `GET /api/v1/admin/orders`
- **Deskripsi**: Mengambil semua pesanan dari semua pengguna.

#### 5.8. Perbarui Status Pesanan

- **Endpoint**: `PUT /api/v1/admin/orders/:id/status`
- **Request Body**:
  ```json
  {
    "status": "shipped" // 'pending', 'paid', 'processing', 'shipped', 'delivered', 'cancelled'
  }
  ```
