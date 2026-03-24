import json
import os
import time
from http import HTTPStatus
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from threading import Lock
from urllib.parse import urlparse


class DeviceRegistry:
    def __init__(self) -> None:
        self._lock = Lock()
        self._devices = {
            "heater-1": self._build_device("heater-1", "Living Room Heater", "Living Room", "off"),
            "heater-2": self._build_device("heater-2", "Bedroom Heater", "Bedroom", "off"),
            "heater-3": self._build_device("heater-3", "Kitchen Heater", "Kitchen", "off"),
        }

    def list_devices(self) -> list[dict]:
        with self._lock:
            return list(self._devices.values())

    def get_device(self, device_id: str) -> dict | None:
        with self._lock:
            return self._devices.get(device_id)

    def create_device(self, payload: dict) -> dict:
        name = payload.get("name", "").strip()
        location = payload.get("location", "").strip()
        if not name or not location:
            raise ValueError("name and location are required")

        device_id = payload.get("id", "").strip() or self._slugify(name)
        with self._lock:
            if device_id in self._devices:
                raise ValueError("device already exists")
            device = self._build_device(device_id, name, location, "off")
            self._devices[device_id] = device
            return device

    def execute_command(self, device_id: str, payload: dict) -> dict:
        command = payload.get("command", "").strip().lower()
        if command not in {"turn_on", "turn_off"}:
            raise ValueError("command must be turn_on or turn_off")

        with self._lock:
            device = self._devices.get(device_id)
            if device is None:
                raise KeyError("device not found")

            device["state"] = "on" if command == "turn_on" else "off"
            device["status"] = "applied"
            device["last_command"] = {
                "command": command,
                "executed_at": self._now(),
            }
            return device

    def _build_device(self, device_id: str, name: str, location: str, state: str) -> dict:
        return {
            "id": device_id,
            "name": name,
            "location": location,
            "type": "heater",
            "state": state,
            "status": "ready",
            "last_command": None,
        }

    def _slugify(self, value: str) -> str:
        return value.lower().replace(" ", "-")

    def _now(self) -> str:
        return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())


class DeviceControlHandler(BaseHTTPRequestHandler):
    registry = DeviceRegistry()

    def do_OPTIONS(self) -> None:
        self.send_response(HTTPStatus.NO_CONTENT)
        self._send_cors_headers("GET, POST, OPTIONS")
        self.end_headers()

    def do_GET(self) -> None:
        parsed = urlparse(self.path)
        if parsed.path == "/health":
            self._send_json(HTTPStatus.OK, {"status": "ok"})
            return
        if parsed.path == "/api/v1/devices":
            self._send_json(HTTPStatus.OK, self.registry.list_devices())
            return
        if parsed.path.startswith("/api/v1/devices/"):
            device_id = parsed.path.removeprefix("/api/v1/devices/")
            device = self.registry.get_device(device_id)
            if device is None:
                self._send_json(HTTPStatus.NOT_FOUND, {"error": "device not found"})
                return
            self._send_json(HTTPStatus.OK, device)
            return
        self._send_json(HTTPStatus.NOT_FOUND, {"error": "not found"})

    def do_POST(self) -> None:
        parsed = urlparse(self.path)
        payload = self._read_json()

        if parsed.path == "/api/v1/devices":
            try:
                device = self.registry.create_device(payload)
            except ValueError as exc:
                self._send_json(HTTPStatus.BAD_REQUEST, {"error": str(exc)})
                return
            self._send_json(HTTPStatus.CREATED, device)
            return

        if parsed.path.endswith("/commands") and parsed.path.startswith("/api/v1/devices/"):
            device_id = parsed.path.removeprefix("/api/v1/devices/").removesuffix("/commands")
            try:
                device = self.registry.execute_command(device_id, payload)
            except ValueError as exc:
                self._send_json(HTTPStatus.BAD_REQUEST, {"error": str(exc)})
                return
            except KeyError:
                self._send_json(HTTPStatus.NOT_FOUND, {"error": "device not found"})
                return
            self._send_json(HTTPStatus.OK, device)
            return

        self._send_json(HTTPStatus.NOT_FOUND, {"error": "not found"})

    def log_message(self, format: str, *args) -> None:
        return

    def _send_cors_headers(self, methods: str) -> None:
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Access-Control-Allow-Methods", methods)
        self.send_header("Access-Control-Allow-Headers", "Content-Type, Authorization")

    def _read_json(self) -> dict:
        content_length = int(self.headers.get("Content-Length", "0"))
        if content_length == 0:
            return {}
        raw = self.rfile.read(content_length).decode("utf-8")
        return json.loads(raw)

    def _send_json(self, status: HTTPStatus, payload: dict | list) -> None:
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self._send_cors_headers("GET, POST, OPTIONS")
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


def main() -> None:
    port = int(os.getenv("PORT", "8083"))
    server = ThreadingHTTPServer(("0.0.0.0", port), DeviceControlHandler)
    print(f"device-control-service listening on :{port}")
    server.serve_forever()


if __name__ == "__main__":
    main()
