✅ README: Running Application with Docker & Docker Compose
# 🚀 Application Deployment Guide

This guide explains how to build and run the application using **Dockerfile** and **Docker Compose**.

---

## 📦 Requirements

Before starting, ensure you have installed:

- ✅ Docker Engine 20+
- ✅ Docker Compose v2+

Check versions:

```bash
docker -v
docker compose version

```

⚙️ Run Using Docker Compose
🔹 Build & Start Services
```
docker compose up -d --build
```

This will:
- ✅ Build image
- ✅ Start containers
- ✅ Run dependencies (e.g. PostgreSQL, Redis, MQTT Broker — if configured)

🔹 View Logs
```
docker compose logs -f
```
🔹 Stop All Services
```
docker compose down
```

Add --volumes if you want to delete DB volumes too:
```
docker compose down --volumes
```
🔍 Verify Service is Running

Check container status:
```
docker ps
```

♻️ Rebuild When Code Changes
```
docker compose up -d --build
```
## Application Flow (Worker → RabbitMQ)

```mermaid
sequenceDiagram
        participant worker
        participant MQTT
        participant consumer
        participant  PostgreSQL
        participant RabbitMQ
        worker->>MQTT: Sending mock data location 
        MQTT->>consumer: mock data location
        consumer->>consumer: validate data location 
        consumer->>PostgreSQL: save data location
        PostgreSQL --> consumer: response from DB
        consumer->>consumer: check distance 
        consumer->>RabbitMQ: publish message alert if distance <= 50 m
        RabbitMQ -->consumer: response from Queue
```
