# Build the React frontend
FROM node:22 AS frontend-build

WORKDIR /app/frontend

COPY frontend/package*.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build


# Build the Go backend
FROM golang:1.27.5 AS backend-build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /veto .


# Production image
FROM debian:bookworm-slim

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=backend-build /veto ./veto
COPY --from=frontend-build /app/frontend/dist ./frontend/dist

USER 10001:10001

EXPOSE 8080

ENTRYPOINT ["/app/veto"]
CMD ["serve"]