# --- Builder Stage ---
FROM golang:1.25-alpine AS builder

WORKDIR /app

# proxy.golang.org is blocked on the corporate network, so use the internal Nexus Go proxy
ENV GOPROXY=https://nexus.in.spdigital.sg/repository/go-proxy
ENV GOSUMDB="sum.golang.org https://nexus.in.spdigital.sg/repository/go-sum-proxy"

# Trust the corporate (Zscaler) CA so `go mod download` works behind the TLS-intercepting proxy
COPY test/e2e/zscaler-ca.crt /usr/local/share/ca-certificates/zscaler-ca.crt
RUN update-ca-certificates

# 拷贝 go.mod 和 go.sum 文件并下载依赖
COPY go.mod go.sum ./
RUN go mod download

# 拷贝所有源代码
COPY . .

# 编译应用，生成静态链接的二进制文件
RUN CGO_ENABLED=0 go build -o /shortlink-server ./cmd/server

# --- Final Stage ---
# alpine is used instead of gcr.io/distroless because gcr.io is blocked on some corporate networks
FROM alpine:3.22

# 从 builder 阶段拷贝二进制文件
COPY --from=builder /shortlink-server /

# 暴露端口
EXPOSE 8080

# 启动命令
CMD ["/shortlink-server"]
