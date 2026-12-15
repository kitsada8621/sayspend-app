// Scaffolds the Docker setup: compose services db, api, web and tests (profile "test").
// Run scripts\scaffold-docker.cmd (Windows) or `node scripts/scaffold-docker.mjs` (Linux/macOS/WSL).
// Existing files are never overwritten, except empty ones.
import { mkdirSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

// Pinned image versions; never use "latest".
const IMAGES = {
  postgres: 'postgres:18.4-alpine3.23',
  golang: 'golang:1.26.8-alpine3.23',
  alpine: 'alpine:3.23.4',
  node: 'node:24.24.0-alpine3.24',
  nginx: 'nginxinc/nginx-unprivileged:1.30.6-alpine3.24',
};

const compose = `# Every service has CPU and memory limits. Keep them when adding a service.
name: sayspend

x-limits: &limits
  cpus: "0.50"
  memory: 256M

services:
  db:
    image: ${IMAGES.postgres}
    restart: unless-stopped
    environment:
      POSTGRES_USER: \${POSTGRES_USER:?set POSTGRES_USER}
      POSTGRES_PASSWORD: \${POSTGRES_PASSWORD:?set POSTGRES_PASSWORD}
      POSTGRES_DB: \${POSTGRES_DB:?set POSTGRES_DB}
    volumes:
      - db-data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U $$POSTGRES_USER -d $$POSTGRES_DB"]
      interval: 5s
      timeout: 3s
      retries: 10
    deploy:
      resources:
        limits:
          cpus: "1.00"
          memory: 512M

  api:
    build:
      context: ./backend
    restart: unless-stopped
    environment:
      DATABASE_URL: &database-url postgres://\${POSTGRES_USER}:\${POSTGRES_PASSWORD}@db:5432/\${POSTGRES_DB}?sslmode=disable
    depends_on:
      db:
        condition: service_healthy
    deploy:
      resources:
        limits: *limits

  web:
    build:
      context: ./frontend
    restart: unless-stopped
    ports:
      # Local only. Put a TLS reverse proxy in front before exposing it.
      - "127.0.0.1:\${WEB_PORT:-3000}:8080"
    depends_on:
      - api
    deploy:
      resources:
        limits:
          cpus: "0.25"
          memory: 128M

  tests:
    profiles: ["test"]
    build:
      context: ./backend
      target: test
    environment:
      DATABASE_URL: *database-url
    depends_on:
      db:
        condition: service_healthy
    deploy:
      resources:
        limits:
          cpus: "2.00"
          memory: 2G

volumes:
  db-data:
`;

const backendDockerfile = `FROM ${IMAGES.golang} AS source
WORKDIR /src
# go.sum* : the file does not exist until the first dependency is added.
COPY go.mod go.sum* ./
RUN go mod download
COPY . .

FROM source AS test
ENV CGO_ENABLED=0
CMD ["go", "test", "-tags", "integration", "./..."]

FROM source AS build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM ${IMAGES.alpine}
RUN adduser -D -H -u 10001 app
COPY --from=build /out/api /usr/local/bin/api
USER app
EXPOSE 8080
ENTRYPOINT ["api"]
`;

const frontendDockerfile = `FROM ${IMAGES.node} AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM ${IMAGES.nginx}
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
`;

const nginxConf = `server {
    listen 8080;
    server_tokens off;
    root /usr/share/nginx/html;

    add_header X-Content-Type-Options nosniff always;
    add_header X-Frame-Options DENY always;
    add_header Referrer-Policy no-referrer always;
    # Revalidate index.html and the service worker so updates are picked up.
    add_header Cache-Control no-cache always;

    location /api/ {
        # Resolve at request time so nginx still starts while "api" is down.
        resolver 127.0.0.11 valid=10s;
        set $api http://api:8080;
        proxy_pass $api;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        try_files $uri $uri/ /index.html;
    }
}
`;

const ignore = (entries) => `${['.env', '.env.*', '*.pem', '*.key', ...entries].join('\n')}\n`;

const envExample = `# Copy to .env and replace every placeholder. Never commit .env.
POSTGRES_USER=change-me
# Use URL-safe characters only: the value is placed inside DATABASE_URL.
POSTGRES_PASSWORD=change-me
POSTGRES_DB=change-me
# Port of the web app on this machine.
WEB_PORT=3000
`;

const files = {
  'docker-compose.yaml': compose,
  '.env.example': envExample,
  'backend/Dockerfile': backendDockerfile,
  'backend/.dockerignore': ignore(['bin/']),
  'frontend/Dockerfile': frontendDockerfile,
  'frontend/nginx.conf': nginxConf,
  'frontend/.dockerignore': ignore(['node_modules/', 'dist/', 'dev-dist/', 'coverage/']),
};

for (const [path, content] of Object.entries(files)) {
  const target = join(root, path);
  if (statSync(target, { throwIfNoEntry: false })?.size) {
    console.log(`skip    ${path}`);
    continue;
  }
  mkdirSync(dirname(target), { recursive: true });
  writeFileSync(target, content);
  console.log(`create  ${path}`);
}
