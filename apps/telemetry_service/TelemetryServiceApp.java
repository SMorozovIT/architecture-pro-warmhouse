import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpHandler;
import com.sun.net.httpserver.HttpServer;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.Executors;

public class TelemetryServiceApp {
    public static void main(String[] args) throws IOException {
        int port = Integer.parseInt(getEnv("PORT", "8082"));
        String temperatureApiUrl = getEnv("TEMPERATURE_API_URL", "http://temperature-api:8081");

        TelemetryGateway gateway = new TelemetryGateway(temperatureApiUrl);

        HttpServer server = HttpServer.create(new InetSocketAddress(port), 0);
        server.createContext("/health", exchange -> {
            if (handleCors(exchange, "GET, OPTIONS")) {
                return;
            }
            if (!"GET".equalsIgnoreCase(exchange.getRequestMethod())) {
                sendJson(exchange, 405, "{\"error\":\"method not allowed\"}");
                return;
            }
            sendJson(exchange, 200, "{\"status\":\"ok\"}");
        });
        server.createContext("/api/v1/telemetry/latest", new LatestTelemetryHandler(gateway));
        server.setExecutor(Executors.newCachedThreadPool());
        server.start();

        System.out.printf("telemetry-service listening on :%d%n", port);
    }

    private static String getEnv(String key, String fallback) {
        String value = System.getenv(key);
        return value == null || value.isBlank() ? fallback : value;
    }

    private static void sendJson(HttpExchange exchange, int status, String body) throws IOException {
        byte[] payload = body.getBytes(StandardCharsets.UTF_8);
        exchange.getResponseHeaders().set("Content-Type", "application/json; charset=utf-8");
        exchange.getResponseHeaders().set("Access-Control-Allow-Origin", "*");
        exchange.getResponseHeaders().set("Access-Control-Allow-Headers", "Content-Type, Authorization");
        exchange.sendResponseHeaders(status, payload.length);
        try (OutputStream os = exchange.getResponseBody()) {
            os.write(payload);
        }
    }

    private static boolean handleCors(HttpExchange exchange, String methods) throws IOException {
        exchange.getResponseHeaders().set("Access-Control-Allow-Origin", "*");
        exchange.getResponseHeaders().set("Access-Control-Allow-Methods", methods);
        exchange.getResponseHeaders().set("Access-Control-Allow-Headers", "Content-Type, Authorization");

        if ("OPTIONS".equalsIgnoreCase(exchange.getRequestMethod())) {
            exchange.sendResponseHeaders(204, -1);
            exchange.close();
            return true;
        }

        return false;
    }

    static class LatestTelemetryHandler implements HttpHandler {
        private final TelemetryGateway gateway;

        LatestTelemetryHandler(TelemetryGateway gateway) {
            this.gateway = gateway;
        }

        @Override
        public void handle(HttpExchange exchange) throws IOException {
            if (handleCors(exchange, "GET, OPTIONS")) {
                return;
            }
            if (!"GET".equalsIgnoreCase(exchange.getRequestMethod())) {
                sendJson(exchange, 405, "{\"error\":\"method not allowed\"}");
                return;
            }

            Map<String, String> query = QueryString.parse(exchange.getRequestURI());
            String sensorId = query.getOrDefault("sensorId", "").trim();
            String location = query.getOrDefault("location", "").trim();

            if (sensorId.isEmpty() && location.isEmpty()) {
                sendJson(exchange, 400, "{\"error\":\"sensorId or location is required\"}");
                return;
            }

            try {
                TelemetrySnapshot snapshot = gateway.fetchLatest(sensorId, location);
                sendJson(exchange, 200, snapshot.toJson());
            } catch (IOException e) {
                String message = "{\"error\":\"failed to fetch telemetry\",\"details\":\"" + Json.escape(e.getMessage()) + "\"}";
                sendJson(exchange, 502, message);
            }
        }
    }

    static class TelemetryGateway {
        private final String temperatureApiUrl;
        private final ConcurrentHashMap<String, TelemetrySnapshot> latestBySensor = new ConcurrentHashMap<>();
        private final ConcurrentHashMap<String, List<TelemetrySnapshot>> historyBySensor = new ConcurrentHashMap<>();

        TelemetryGateway(String temperatureApiUrl) {
            this.temperatureApiUrl = temperatureApiUrl;
        }

        TelemetrySnapshot fetchLatest(String sensorId, String location) throws IOException {
            String endpoint = buildEndpoint(sensorId, location);
            HttpURLConnection connection = (HttpURLConnection) URI.create(endpoint).toURL().openConnection();
            connection.setRequestMethod("GET");
            connection.setConnectTimeout(3000);
            connection.setReadTimeout(5000);

            int status = connection.getResponseCode();
            if (status != 200) {
                throw new IOException("temperature-api returned status " + status);
            }

            try (InputStream inputStream = connection.getInputStream()) {
                String response = new String(inputStream.readAllBytes(), StandardCharsets.UTF_8);
                Map<String, String> values = Json.extractFlatObject(response);

                TelemetrySnapshot snapshot = TelemetrySnapshot.from(values);
                TelemetrySnapshot previous = latestBySensor.put(snapshot.sensorId, snapshot);

                List<TelemetrySnapshot> history = historyBySensor.computeIfAbsent(snapshot.sensorId,
                    ignored -> Collections.synchronizedList(new ArrayList<>()));
                history.add(snapshot);

                return snapshot.withMetadata(history.size(), previous == null ? "temperature-api" : "temperature-api+cache");
            }
        }

        private String buildEndpoint(String sensorId, String location) {
            if (!sensorId.isEmpty()) {
                String encodedLocation = location.isEmpty() ? "" : "?location=" + urlEncode(location);
                return temperatureApiUrl + "/temperature/" + urlEncode(sensorId) + encodedLocation;
            }

            return temperatureApiUrl + "/temperature?location=" + urlEncode(location);
        }

        private String urlEncode(String value) {
            return URLEncoder.encode(value, StandardCharsets.UTF_8);
        }
    }

    static class TelemetrySnapshot {
        final String sensorId;
        final String location;
        final double value;
        final String unit;
        final String status;
        final String sensorType;
        final String description;
        final Instant timestamp;
        final int historySize;
        final String source;

        TelemetrySnapshot(
            String sensorId,
            String location,
            double value,
            String unit,
            String status,
            String sensorType,
            String description,
            Instant timestamp,
            int historySize,
            String source
        ) {
            this.sensorId = sensorId;
            this.location = location;
            this.value = value;
            this.unit = unit;
            this.status = status;
            this.sensorType = sensorType;
            this.description = description;
            this.timestamp = timestamp;
            this.historySize = historySize;
            this.source = source;
        }

        static TelemetrySnapshot from(Map<String, String> json) {
            String rawTimestamp = json.getOrDefault("timestamp", Instant.now().toString());
            return new TelemetrySnapshot(
                json.getOrDefault("sensor_id", "0"),
                json.getOrDefault("location", "Unknown"),
                Double.parseDouble(json.getOrDefault("value", "0")),
                json.getOrDefault("unit", "C"),
                json.getOrDefault("status", "active"),
                json.getOrDefault("sensor_type", "temperature"),
                json.getOrDefault("description", "Reading received from temperature-api"),
                Instant.parse(rawTimestamp),
                0,
                "temperature-api"
            );
        }

        TelemetrySnapshot withMetadata(int historySize, String source) {
            return new TelemetrySnapshot(
                sensorId,
                location,
                value,
                unit,
                status,
                sensorType,
                description,
                timestamp,
                historySize,
                source
            );
        }

        String toJson() {
            return String.format(
                Locale.US,
                "{\"sensor_id\":\"%s\",\"location\":\"%s\",\"value\":%.2f,\"unit\":\"%s\",\"status\":\"%s\",\"sensor_type\":\"%s\",\"description\":\"%s\",\"timestamp\":\"%s\",\"history_size\":%d,\"source\":\"%s\"}",
                Json.escape(sensorId),
                Json.escape(location),
                value,
                Json.escape(unit),
                Json.escape(status),
                Json.escape(sensorType),
                Json.escape(description),
                timestamp,
                historySize,
                Json.escape(source)
            );
        }
    }

    static class QueryString {
        static Map<String, String> parse(URI uri) {
            String rawQuery = uri.getRawQuery();
            if (rawQuery == null || rawQuery.isBlank()) {
                return Map.of();
            }

            Map<String, String> values = new ConcurrentHashMap<>();
            for (String pair : rawQuery.split("&")) {
                if (pair.isBlank()) {
                    continue;
                }
                String[] parts = pair.split("=", 2);
                String key = java.net.URLDecoder.decode(parts[0], StandardCharsets.UTF_8);
                String value = parts.length > 1
                    ? java.net.URLDecoder.decode(parts[1], StandardCharsets.UTF_8)
                    : "";
                values.put(key, value);
            }
            return values;
        }
    }

    static class Json {
        static String escape(String value) {
            return value
                .replace("\\", "\\\\")
                .replace("\"", "\\\"");
        }

        static Map<String, String> extractFlatObject(String json) {
            Map<String, String> result = new ConcurrentHashMap<>();
            String trimmed = json.trim();
            if (trimmed.startsWith("{")) {
                trimmed = trimmed.substring(1);
            }
            if (trimmed.endsWith("}")) {
                trimmed = trimmed.substring(0, trimmed.length() - 1);
            }

            for (String part : trimmed.split(",")) {
                String[] entry = part.split(":", 2);
                if (entry.length != 2) {
                    continue;
                }

                String key = clean(entry[0]);
                String value = clean(entry[1]);
                result.put(key, value);
            }

            return result;
        }

        private static String clean(String value) {
            String cleaned = value.trim();
            if (cleaned.startsWith("\"")) {
                cleaned = cleaned.substring(1);
            }
            if (cleaned.endsWith("\"")) {
                cleaned = cleaned.substring(0, cleaned.length() - 1);
            }
            return cleaned;
        }
    }
}
