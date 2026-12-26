# Frontend assets for the welcome and error pages
FROM node:24-bookworm-slim AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
RUN useradd --system app
WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=assets /app/public ./public
COPY docker/entrypoint.sh /usr/local/bin/entrypoint
RUN mkdir -p storage/app/public storage/app/private storage/logs storage/framework/sessions && chown -R app storage
USER app
EXPOSE 8000
ENTRYPOINT ["sh", "/usr/local/bin/entrypoint"]
