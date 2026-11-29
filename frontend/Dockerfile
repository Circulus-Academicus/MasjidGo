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
#   docker build --build-arg VITE_TAKMIR_URL=https://takmir.example.com .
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
