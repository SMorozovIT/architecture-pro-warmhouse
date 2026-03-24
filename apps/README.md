# Smart Home Sensor Management API

## Prerequisites

- Docker and Docker Compose

## Getting Started

### Option 1: Using Docker Compose (Recommended)

The easiest way to start the application is to use Docker Compose:

```bash
./init.sh
```

This script will:

1. Build and start the PostgreSQL, `temperature-api`, `telemetry-service`, `device-control-service`, and application containers
2. Wait for the services to be ready
3. Display information about how to access the API

Alternatively, you can run Docker Compose directly:

```bash
docker-compose up -d
```

The API will be available at http://localhost:8080
The temperature API will be available at http://localhost:8081
The telemetry service will be available at http://localhost:8082
The device control service will be available at http://localhost:8083

Swagger UI will be available at:

- http://localhost:8080/swagger
- http://localhost:8080/swagger/app
- http://localhost:8080/swagger/temperature-api
- http://localhost:8080/swagger/telemetry-service
- http://localhost:8080/swagger/device-control-service

### Option 2: Manual setup

If you prefer to run the application without Docker:

1. Start the PostgreSQL database:

```bash
docker-compose up -d postgres
```

2. Start the temperature API:

```bash
docker-compose up -d temperature-api
```

3. Start the new microservices:

```bash
docker-compose up -d telemetry-service device-control-service
```

4. Build and run the application:

```bash
go build -o smarthome
./smarthome
```

## API Testing

A Postman collection is provided for testing the API. Import the `smarthome-api.postman_collection.json` file into Postman to get started.

## API Endpoints

- `GET /health` - Health check
- `GET /api/v1/sensors` - Get all sensors
- `GET /api/v1/sensors/:id` - Get a specific sensor
- `POST /api/v1/sensors` - Create a new sensor
- `PUT /api/v1/sensors/:id` - Update a sensor
- `DELETE /api/v1/sensors/:id` - Delete a sensor
- `PATCH /api/v1/sensors/:id/value` - Update a sensor's value and status
- `GET /api/v1/devices` - Get all registered heating devices
- `GET /api/v1/devices/:id` - Get a specific heating device
- `POST /api/v1/devices` - Register a new heating device
- `POST /api/v1/devices/:id/commands` - Send `turn_on` or `turn_off` command to a heating device

## Temperature API

- `GET /health` - Health check
- `GET /temperature?location=Living%20Room` - Random temperature by location
- `GET /temperature/1` - Random temperature by sensor ID

## Telemetry Service

- `GET /health` - Health check
- `GET /api/v1/telemetry/latest?sensorId=1` - Latest snapshot for sensor
- `GET /api/v1/telemetry/latest?location=Living%20Room` - Latest snapshot by location

## Device Control Service

- `GET /health` - Health check
- `GET /api/v1/devices` - List managed devices
- `GET /api/v1/devices/heater-1` - Read a device state
- `POST /api/v1/devices/heater-1/commands` - Apply command to a device
