FROM golang:1.24-bookworm AS api
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /operary-api ./cmd/api

FROM node:22-bookworm-slim AS web
WORKDIR /src
COPY web/package*.json ./
RUN npm install --no-audit --no-fund --package-lock=false
COPY web/ ./
ENV VITE_LOCAL_DEMO=true
RUN npm run build

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl nginx postgresql-client python3 python3-cryptography python3-jwt python3-openpyxl \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /opt/operary
COPY --from=api /operary-api /usr/local/bin/operary-api
COPY --from=web /src/dist /var/www/operary
COPY db/migrations/ db/migrations/
COPY scripts/migrate.py scripts/import_demo_workbook.py scripts/
COPY demo/start_demo.py demo/start_demo.py
COPY demo/nginx.conf /etc/nginx/nginx.conf
ENTRYPOINT ["python3", "demo/start_demo.py"]
