# WarungKita - E-Commerce UMKM/MVP

Full-stack e-commerce platform untuk UMKM Indonesia.

## Tech Stack

**Backend:**
- Go + Gin + GORM
- JWT (Semi-Stateful)
- PostgreSQL
- Redis

**Frontend:**
- React + TypeScript
- Vite
- Tailwind CSS v4

## Quick Start

1. Install dependencies di Project IDX (update dev.nix):
```nix
{ pkgs, ... }: {
  packages = [
    pkgs.go
    pkgs.nodejs_20
    pkgs.postgresql
    pkgs.redis
    pkgs.docker
    pkgs.docker-compose
    pkgs.ripgrep
    pkgs.fd
    pkgs.sd
    pkgs.bat
    pkgs.tree
    pkgs.htop
    pkgs.jq
    pkgs.curl
  ];
}
```

2. Start services:
```bash
cd warungkita
docker-compose up -d postgres redis
```

3. Setup backend:
```bash
cd backend
go mod tidy
go run cmd/api/main.go
```

4. Setup frontend:
```bash
cd frontend
npm install
npm run dev
```

## API Endpoints

### Auth
- POST /api/v1/auth/register
- POST /api/v1/auth/login
- POST /api/v1/auth/refresh

### Products (Public)
- GET /api/v1/products
- GET /api/v1/products/:id

### Orders (Protected)
- POST /api/v1/orders
- GET /api/v1/orders

### Admin (Protected)
- POST /api/v1/admin/products
- PUT /api/v1/admin/products/:id
- DELETE /api/v1/admin/products/:id

## Database Credentials
- User: sal
- Password: sal123
- Database: warungkita_db

## Development Workflow

Gunakan delimiter comments untuk tracking changes:
```go
//@module_name:type-begin
// your code here
//@module_name:type-end
```

Folders:
- `temp/` - temporary files untuk debugging
- `backup/` - backup files sebelum major changes
