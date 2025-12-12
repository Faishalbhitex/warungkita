{ pkgs, ... }: {
  channel = "stable-24.05";

  # Environment variables are kept for potential use in the shell,
  # but the primary source of truth is docker-compose.yml for the running services.
  env = {
    DB_HOST     = "localhost"; # Connect to dockerized postgres from host
    DB_USER     = "sal";
    DB_PASSWORD = "sal123";
    DB_NAME     = "warungkita_db";
    DB_PORT     = "5432";

    REDIS_ADDR = "localhost:6379";
    REDIS_PASSWORD = "";

    JWT_SECRET = "ganti_dengan_kunci_rahasia_yang_kuat_dan_aman";
    JWT_EXPIRATION = "72h"; # 72 hours
  };
  
  packages = [
    pkgs.go
    pkgs.nodejs_20
    pkgs.postgresql # Keep for psql client
    pkgs.redis # Keep for redis-cli client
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
  
  # Disable Nix-managed services since docker-compose handles them.
  services.postgres.enable = false;
  services.redis.enable = false;

  # Docker service must be enabled to run docker-compose
  services.docker.enable = true;
  
  idx = {
    extensions = [
      "ms-vscode.go"
      "esbenp.prettier-vscode"
      "bradlc.vscode-tailwindcss"
    ];
    
    workspace = {
      # onCreate is removed because docker-compose handles database initialization.
      
      # Automatically start all your services with Docker Compose when the workspace starts.
      onStart = {
        #start-services = "docker-compose up -d --build postgres redis backend";
      };
    };
    
    # The previews block is disabled.
    # IDX will automatically detect the ports (5173 for frontend, 8080 for backend)
    # forwarded by Docker Compose and provide a notification to open them.
    # previews.enable = false;
  };
}
