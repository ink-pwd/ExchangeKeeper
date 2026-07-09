# 💱 ExchangeKeeper

**ExchangeKeeper** is a lightweight Go microservice for retrieving currency exchange rates.

The service first checks whether the requested exchange rate is already stored in a cache service via **gRPC**. If the value is missing, it requests the latest rate from an external provider, stores it in the cache with a configurable TTL, and returns the result to the client.

The project demonstrates HTTP API development, gRPC communication between services, Docker containerization, and interaction with third-party APIs.

---

## 🚀 Features

- HTTP REST API
- gRPC client for cache communication
- External exchange rate provider integration
- Automatic caching of exchange rates
- Configurable cache TTL
- Docker support
- Clean project structure

---

## 🛠️ Tech Stack

- Go
- gRPC
- HTTP
- Docker
- Docker Compose

---

## 📁 Project Structure

```
cmd/
    api/                # Application entry point

internal/
    app/                # Application initialization
    config/             # Configuration loading
    delivery/
        http/           # HTTP handlers
        grpc/           # gRPC client wrapper
    provider/           # Exchange rate providers
    pb/                 # Generated protobuf files

api/
    proto/              # Protobuf definitions
```

---

## ⚙️ How It Works

1. Client sends an HTTP request.
2. ExchangeKeeper requests the value from the cache service using gRPC.
3. If the value exists, it is returned immediately.
4. Otherwise, the service requests the latest exchange rate from the external provider.
5. The result is stored in the cache with a TTL.
6. The exchange rate is returned to the client.

---

## 📡 API

### Get exchange rate

Example:

```
GET /exchange?from=USD&to=EUR
```

Response:

```json
{
    "rate": 0.8563
}
```

---

## 🐳 Running with Docker

Build and start the service:

```bash
docker compose up --build
```

The application will be available at:

```
http://localhost:8080
```

---

## ⚠️ Requirements

ExchangeKeeper expects a running cache service with a compatible gRPC API.

The cache service is responsible for:

- storing values by key;
- retrieving cached values;
- handling TTL expiration.

Link to the caching microservice:
```
https://github.com/ink-pwd/CacheKeeper
```

---

## 🎯 Purpose

This project was created as a portfolio microservice to demonstrate:

- clean architecture principles;
- HTTP and gRPC integration;
- communication between microservices;
- external API integration;
- caching strategy;
- Dockerized deployment.

---

## 🎥 Video Overview

[![Микросервис ExchangeKeeper. Golang.](https://github.com/user-attachments/assets/247bd394-ef29-4e15-8fb2-6ee330d4e76e)](https://youtu.be/CQgHIYB0WTs)

---

## 📄 License

This project is available for educational purposes and portfolio demonstration.