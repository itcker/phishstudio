# ---- 前端资源 ----
FROM node:20-bookworm AS assets
WORKDIR /src
COPY package.json package-lock.json gulpfile.js ./
RUN npm ci --no-audit --no-fund
COPY static ./static
RUN npm run build

# ---- 构建二进制 ----
FROM golang:1.27-bookworm AS build
WORKDIR /src
ENV CGO_ENABLED=1
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
COPY --from=assets /src/static/js/dist ./static/js/dist
COPY --from=assets /src/static/css/dist ./static/css/dist
RUN go build -mod=vendor -trimpath -ldflags "-s -w" -o /out/gophish .

# ---- 运行镜像 ----
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/gophish /app/gophish
COPY config.example.json /app/config.json
VOLUME ["/app/data"]
EXPOSE 8443 80
ENTRYPOINT ["/app/gophish", "--config=/app/config.json"]
