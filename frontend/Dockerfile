# ── build stage ──────────────────────────────────────
FROM node:22-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
# Point the proxy at the backend container name
ENV VITE_API_BASE=/api
RUN npm run build

# ── serve stage ──────────────────────────────────────
FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
# Rewrite all routes to index.html (SPA)
RUN printf 'server {\n  listen 80;\n  root /usr/share/nginx/html;\n  index index.html;\n  location / {\n    try_files $uri $uri/ /index.html;\n  }\n  location /api/ {\n    proxy_pass http://polytech:8084/;\n    proxy_set_header Host $host;\n  }\n  location /laposte-api/ {\n    proxy_pass http://laposte:8086/;\n    proxy_set_header Host $host;\n  }\n}\n' > /etc/nginx/conf.d/default.conf
EXPOSE 80
