# syntax=docker/dockerfile:1

# 前端构建阶段负责产出静态资源，供 Go 在运行时直接托管。
# syntax=docker/dockerfile:1.7

FROM node:22-bookworm AS frontend-builder

WORKDIR /src/fronted

ENV CI=true
ENV PNPM_HOME=/pnpm
ENV PATH=$PNPM_HOME:$PATH

RUN corepack enable

COPY fronted/package.json fronted/pnpm-lock.yaml fronted/pnpm-workspace.yaml ./

# 缓存 pnpm store，减少重复下载依赖。
RUN --mount=type=cache,id=pnpm-store,target=/pnpm/store \
    pnpm install --frozen-lockfile

COPY fronted/ ./

RUN pnpm type-check && pnpm build-only


# 构建阶段负责编译后端服务，保留 CGO 以兼容 sqlite 驱动。
FROM golang:1.26-bookworm AS builder

WORKDIR /src/backend

# 先复制依赖清单，利用 Docker 层缓存加速后续构建。
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# 再复制项目源码，避免源码变更导致依赖层失效。
COPY backend/ ./

# 输出 Linux 可执行文件，供运行阶段直接启动。
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /out/cowdisk-server ./cmd/server

# 运行阶段只保留最小运行环境，降低镜像体积。
FROM debian:bookworm-slim AS runtime

WORKDIR /app

# 安装证书并创建运行目录，保证 HTTPS 请求和 sqlite 落盘可用。
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /app/data /app/logs \
    && useradd --system --create-home --home-dir /app --shell /usr/sbin/nologin cowdisk \
    && chown -R cowdisk:cowdisk /app

COPY --from=builder /out/cowdisk-server /app/cowdisk-server
COPY --from=builder /src/backend/docs /app/docs
COPY --from=frontend-builder /src/fronted/dist /app/fronted/dist

USER cowdisk

# 默认使用 sqlite 落盘，并由 Go 直接托管前端 dist。
ENV APP_BIND=0.0.0.0 \
    APP_PORT=8080 \
    APP_ENV=release \
    SERVE_FRONTEND=true \
    FRONTEND_DIST_DIR=/app/fronted/dist \
    DB_DRIVER=sqlite \
    DB_DSN=/app/data/cowdisk.db \
    REDIS_ENABLED=false

EXPOSE 8080

# 直接启动服务主进程，便于容器编排平台接管生命周期。
ENTRYPOINT ["/app/cowdisk-server"]
