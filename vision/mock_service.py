"""MOCK vision and trainer service. It contains NO artificial intelligence.

It implements the contract the backend expects (see vault "Kontrak API") so the
rest of the application can be built before product photos exist:

* the "camera" sees whatever was set through /sim/scene,
* photos and crops are generated SVG drawings,
* "training" waits a few seconds and returns made-up accuracy figures.

Standard library only. Replace with the real service in Fase 2 and 6.
"""

import json
import math
import os
import re
import threading
import time
import uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from xml.sax.saxutils import escape

HOST = "127.0.0.1"
PORT = int(os.environ.get("VISION_PORT", "8090"))
DATA_DIR = Path(os.environ.get("DATA_DIR", Path(__file__).resolve().parent.parent / "data"))
TRAIN_SECONDS = float(os.environ.get("MOCK_TRAIN_SECONDS", "3"))

WIDTH = 1280
CELL = 160
MAX_PACKAGES = 64
DEMO_SKUS = [f"SKU_{i:03d}" for i in range(1, 11)]  # the seeded "cls-demo" model
CONDITIONS = {"normal", "blur", "overlap", "low_conf", "frame_diff", "unknown", "camera_down"}
SKU_RE = re.compile(r"^[A-Z0-9_-]{1,32}$")
VERSION_RE = re.compile(r"^cls-[A-Za-z0-9-]{1,32}$")

lock = threading.Lock()
scene = {"items": {}, "condition": "normal"}


class BadRequest(Exception):
    def __init__(self, message, status=400):
        super().__init__(message)
        self.status = status


def colour(sku):
    return f"hsl({sum(map(ord, sku)) * 47 % 360} 65% 45%)"


def package_svg(sku, x, y):
    return (
        f'<g transform="translate({x},{y})">'
        '<rect width="130" height="130" rx="10" fill="#f4efe6" stroke="#8a8175" stroke-width="2"/>'
        f'<rect x="10" y="38" width="110" height="54" rx="4" fill="{colour(sku)}"/>'
        f'<text x="65" y="71" font-size="17" text-anchor="middle" fill="#fff">{escape(sku)}</text>'
        "</g>"
    )


def svg(width, height, body):
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" '
        f'viewBox="0 0 {width} {height}" font-family="sans-serif">{body}</svg>'
    )


def save(relative, content):
    path = DATA_DIR / relative
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")
    return relative


def known_skus(version):
    if not VERSION_RE.match(version):
        raise BadRequest("versi model tidak valid")
    path = DATA_DIR / "models" / f"{version}.json"
    if path.exists():
        return set(json.loads(path.read_text())["skus"])
    if version == "cls-demo":
        return set(DEMO_SKUS)
    raise BadRequest(f"file model {version} tidak ditemukan", 500)


def packages(items):
    return [sku for sku in sorted(items) for _ in range(items[sku])]


def render_frame(table, condition, index, known, relative):
    """Return one frame of the contract for the packages on the table."""
    table = list(table)
    if condition == "unknown":
        table.append("BARANG_ASING")
    if condition == "frame_diff" and index == 1 and table:
        table.pop()

    columns = WIDTH // CELL
    height = max(720, math.ceil(len(table) / columns) * CELL + 60)
    drawing = [f'<rect width="{WIDTH}" height="{height}" fill="#56606b"/>']
    detections = []
    for n, sku in enumerate(table):
        x, y = n % columns * CELL + 15, n // columns * CELL + 45
        if condition == "overlap" and n == 1:
            x, y = 55, 45
        drawing.append(package_svg(sku, x, y))
        seen = sku if sku in known else "unknown"
        score = 0.55 if condition == "low_conf" and n == 0 else 0.99
        detections.append({
            "box": [x, y, x + 130, y + 130],
            "det_conf": 0.98,
            "sku": seen,
            "cls_conf": score,
            "cls_margin": 0.12 if score < 0.9 else 0.97,
            "clipped": False,
        })
    drawing.append('<text x="15" y="28" font-size="20" fill="#fff">SIMULASI - bukan foto kamera</text>')
    content = svg(WIDTH, height, "".join(drawing))
    if condition == "blur":
        content = content.replace('font-family="sans-serif">', 'font-family="sans-serif" style="filter:blur(6px)">', 1)
    blurred = condition == "blur"
    return {
        "image_path": save(relative, content),
        "width": WIDTH,
        "height": height,
        "quality_ok": not blurred,
        "quality_note": "gambar blur" if blurred else "",
        "detections": detections,
    }


def infer(body):
    verification = int(body["verification_id"])
    frames = min(max(int(body.get("frames", 3)), 1), 10)
    version = str(body["classifier_version"])
    known = known_skus(version)
    with lock:
        table, condition = packages(scene["items"]), scene["condition"]
    if condition == "camera_down":
        raise BadRequest("kamera tidak tersambung", 503)
    stamp = f"{time.strftime('%Y-%m-%d')}/{verification}_{uuid.uuid4().hex[:8]}"
    return {
        "verification_id": verification,
        "detector_version": "det-mock",
        "classifier_version": version,
        "frames": [
            render_frame(table, condition, i, known, f"captures/{stamp}_{i + 1}.svg")
            for i in range(frames)
        ],
    }


def capture(body):
    session, target = int(body["session_id"]), str(body["sku"])
    with lock:
        table, condition = packages(scene["items"]), scene["condition"]
    if condition == "camera_down":
        raise BadRequest("kamera tidak tersambung", 503)
    if condition == "blur":
        raise BadRequest("gambar blur, ulangi capture", 422)
    if not table:
        raise BadRequest("tidak ada kemasan di meja", 422)
    crops = []
    for sku in table:
        relative = f"training/{session}/{uuid.uuid4().hex}.svg"
        save(relative, svg(130, 130, package_svg(sku, 0, 0)))
        crops.append({"image_path": relative, "suspect_sku": sku if sku != target else ""})
    return {"crops": crops}


def train(body):
    version = str(body["version"])
    if not VERSION_RE.match(version):
        raise BadRequest("versi model tidak valid")
    skus = [str(s) for s in body["skus"]]
    if not all(SKU_RE.match(s) for s in skus):
        raise BadRequest("kode SKU tidak valid")
    samples = {s: 0 for s in skus}
    for image in body.get("test") or []:
        samples[image["sku"]] += 1
    time.sleep(TRAIN_SECONDS)

    def perfect(codes):
        return {"per_sku": {s: {"accuracy": 1.0, "samples": samples.get(s, 0)} for s in codes}, "confusions": []}

    candidate = perfect(skus)
    if body.get("simulate") == "bad" and len(skus) >= 2:
        first, second = skus[0], skus[1]
        n = max(samples[first], 1)
        wrong = min(2, n)
        candidate["per_sku"][first]["accuracy"] = (n - wrong) / n
        candidate["confusions"].append({"actual": first, "predicted": second, "count": wrong})

    path = save(f"models/{version}.json", json.dumps({"mock": True, "skus": skus}))
    return {"file_path": path, "candidate": candidate, "baseline": perfect(body.get("baseline_skus") or [])}


def set_scene(body):
    items, condition = body.get("items") or {}, body.get("condition") or "normal"
    if condition not in CONDITIONS:
        raise BadRequest("kondisi tidak dikenal")
    if not isinstance(items, dict) or not all(
        SKU_RE.match(k) and type(v) is int and 0 <= v <= MAX_PACKAGES for k, v in items.items()
    ):
        raise BadRequest("isi meja tidak valid")
    if sum(items.values()) > MAX_PACKAGES:
        raise BadRequest(f"maksimal {MAX_PACKAGES} kemasan di meja")
    with lock:
        scene.update(items={k: v for k, v in items.items() if v}, condition=condition)
        return dict(scene)


class Handler(BaseHTTPRequestHandler):
    def reply(self, status, payload):
        raw = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def local_request(self):
        # Refuse requests aimed here through another host name (DNS rebinding).
        return self.headers.get("Host", "").split(":")[0] in {"127.0.0.1", "localhost"}

    def do_GET(self):
        if not self.local_request():
            return self.reply(403, {"error": "host tidak diizinkan"})
        with lock:
            snapshot = dict(scene)
        if self.path == "/health":
            return self.reply(200, {"mode": "mock", "camera": snapshot["condition"] != "camera_down"})
        if self.path == "/sim/scene":
            return self.reply(200, snapshot)
        self.reply(404, {"error": "tidak ditemukan"})

    def do_POST(self):
        if not self.local_request():
            return self.reply(403, {"error": "host tidak diizinkan"})
        if not self.headers.get("Content-Type", "").startswith("application/json"):
            return self.reply(415, {"error": "gunakan application/json"})
        route = {"/infer": infer, "/capture": capture, "/train": train, "/sim/scene": set_scene}.get(self.path)
        if route is None:
            return self.reply(404, {"error": "tidak ditemukan"})
        try:
            length = int(self.headers.get("Content-Length", 0))
            if not 0 < length <= 16 << 20:
                raise BadRequest("ukuran request tidak valid")
            self.reply(200, route(json.loads(self.rfile.read(length))))
        except BadRequest as error:
            self.reply(error.status, {"error": str(error)})
        except (KeyError, TypeError, ValueError, AttributeError):
            self.reply(400, {"error": "request tidak valid"})


if __name__ == "__main__":
    print(f"MOCK vision service on http://{HOST}:{PORT}, data in {DATA_DIR}", flush=True)
    ThreadingHTTPServer((HOST, PORT), Handler).serve_forever()
