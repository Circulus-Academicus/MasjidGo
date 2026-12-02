# syntax=docker/dockerfile:1

# ---- Build ----
# Node menjalankan Vite (sesuai "engines" di package.json); Bun hanya memasang
# dependensi dari bun.lock supaya versi paket terkunci dan build bisa diulang.
FROM node:22-alpine AS builder

RUN npm install -g bun@1

WORKDIR /app

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

# Variabel VITE_* tertanam ke hasil build, jadi harus diberikan saat build:
#   docker build --build-arg VITE_API_BASE_URL=http://localhost:8080/api/v1 --build-arg VITE_TAKMIR_URL=https://takmir.example.com .
ARG VITE_API_BASE_URL="/api/v1"
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL
ARG VITE_RECAPTCHA_SITE_KEY="6Le-EDsuAAAAAIRITY5UhU7KZM0sPoVYbiu6CKZx"
ENV VITE_RECAPTCHA_SITE_KEY=$VITE_RECAPTCHA_SITE_KEY
ARG VITE_TAKMIR_URL=""
ENV VITE_TAKMIR_URL=$VITE_TAKMIR_URL

COPY . .
RUN npm run build

# ---- Runtime ----
FROM nginx:alpine

COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
