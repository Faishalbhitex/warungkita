{ pkgs, ... }: {
  channel = "stable-24.05";

  # Environment variables — sync dengan .env.example & docker-compose
  env = {
    DB_HOST = "localhost";  # Exposed dari Docker
    DB_PORT = "5432";
    DB_USER = "sal";
    DB_PASSWORD = "sal123";
    DB_NAME = "warungkita_db";

    REDIS_ADDR = "localhost:6379";
    REDIS_PASSWORD = "";

    JWT_SECRET = "ganti_dengan_kunci_rahasia_yang_kuat_dan_aman";
    JWT_EXPIRATION = "72h";

    # Frontend env — pakai $PORT dynamic untuk preview
    VITE_API_URL = "http://localhost:8080/api/v1";  # BE fixed port, accessible dari FE native
    PORT = "$PORT";  # Dynamic untuk FE preview
  };

  packages = [
    pkgs.go
    pkgs.nodejs_20
    pkgs.postgresql  # Untuk psql client
    pkgs.redis       # Untuk redis-cli
    pkgs.air
    pkgs.ripgrep
    pkgs.fd
    pkgs.sd
    pkgs.bat
    pkgs.tree
    pkgs.htop
    pkgs.jq
    pkgs.curl
    pkgs.docker
    pkgs.docker-compose
  ];

  # Disable Nix services (Docker handle DB/Redis)
  services.postgres.enable = false;
  services.redis.enable = false;

  # Enable Docker untuk compose
  services.docker.enable = true;

  idx = {
    extensions = [
      "ms-vscode.go"
      "esbenp.prettier-vscode"
      "bradlc.vscode-tailwindcss"
      "vitest.explorer"  # Opsional untuk Vite testing
    ];

    workspace = {
      # Auto-start Docker services saat workspace load (tanpa frontend)
      onStart = {
        start-services = "docker compose up -d --build postgres redis backend";
      };
    };

    # Enable previews — IDX auto-detect ports, tapi config explicit untuk FE
    previews = {
      enable = true;
      previews = {
        # Frontend preview (native Vite, cwd ke /frontend)
        web = {
          command = [
            "cd" "frontend"  # cwd ke folder FE
            "&&" "npm" "run" "dev"
            "--" "--host" "0.0.0.0"
            "--port" "$PORT"  # Dynamic port, IDX forward otomatis
            "--disable-host-check"  # Skip Vite host check
          ];
          manager = "web";
          cwd = "frontend";  # Pastikan run di /frontend
        };

        # Backend preview (untuk test API/Swagger)
        api = {
          command = [ "echo" "Backend running on port 8080" ];  # Dummy, IDX auto-forward dari Docker
          manager = "web";
          port = 8080;  # Fixed port dari Docker
        };
      };
    };
  };
}
