FROM node:22-alpine AS web-build
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS go-build
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/waferline ./cmd/server

FROM alpine:3.21
RUN addgroup -S waferline && adduser -S waferline -G waferline \
    && mkdir -p /app/data /app/web/dist \
    && chown -R waferline:waferline /app
WORKDIR /app
COPY --from=go-build /out/waferline ./waferline
COPY --from=web-build /src/web/dist ./web/dist
USER waferline
EXPOSE 8080
VOLUME ["/app/data"]
ENTRYPOINT ["./waferline"]
