FROM node:20-alpine AS web-builder
WORKDIR /app/web
COPY web/package.json ./
RUN npm install --no-package-lock
COPY web/ ./
RUN npm run build

FROM golang:1.22-alpine AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -o /out/traceglass ./cmd/traceglass

FROM alpine:3.20
WORKDIR /app
COPY --from=go-builder /out/traceglass /usr/local/bin/traceglass
COPY --from=web-builder /app/web/dist /app/web/dist
EXPOSE 4318
ENV TRACEGLASS_ADDR=":4318"
ENV TRACEGLASS_WAL="/data/traceglass.wal"
ENV TRACEGLASS_STATIC_DIR="/app/web/dist"
VOLUME ["/data"]
ENTRYPOINT ["traceglass"]
