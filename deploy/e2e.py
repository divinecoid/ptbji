#!/usr/bin/env python3
"""End-to-end test of backend + mock vision + PostgreSQL.

Starts its own throwaway database and services (ports 18080, 18090) under
deploy/.local/e2e, so development data is never touched.

    python3 deploy/e2e.py
"""

import json
import os
import secrets
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.request
import base64
import struct
import threading
import zlib
from concurrent.futures import ThreadPoolExecutor
from email import message_from_bytes
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlsplit
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
WORK = ROOT / "deploy" / ".local" / "e2e"
API = "http://127.0.0.1:18080"
SUPERVISOR = secrets.token_hex(8)
AUTH_USER, AUTH_PASSWORD = "tim", secrets.token_urlsafe(16)
COOKIE = ""  # the session cookie once logged in
FAKE_ROBOFLOW = "http://127.0.0.1:18099"
FAKE_KEY = "fake" + secrets.token_hex(10)
fake = {"predictions": [], "requests": [], "uploads": [], "upload_mode": "ok"}


class FakeRoboflow(BaseHTTPRequestHandler):
    def reply(self, status, payload):
        raw = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def authorised(self):
        return self.headers.get("Authorization") == f"Bearer {FAKE_KEY}"

    def do_GET(self):
        if not self.authorised():
            return self.reply(401, {"error": "bad key"})
        if self.path == "/":
            return self.reply(200, {"workspace": "uji"})
        self.reply(200, {"workspace": {"projects": [{"id": "uji/bji", "type": "object-detection", "images": 3}]}})

    def do_POST(self):
        url = urlsplit(self.path)
        body = self.rfile.read(int(self.headers["Content-Length"]))
        if url.path.startswith("/dataset/"):
            return self.dataset(url, body)
        fake["requests"].append({"path": url.path, "query": parse_qs(url.query), "image": base64.b64decode(body)})
        if not self.authorised():
            return self.reply(401, {"error": "bad key"})
        if url.path != "/bji/1":
            return self.reply(404, {"error": "no model"})
        self.reply(200, {"image": {"width": 1000, "height": 800}, "predictions": fake["predictions"]})

    def dataset(self, url, body):
        if not self.authorised():
            return self.reply(401, {"error": {"message": "bad key"}})
        if url.path != "/dataset/bji-packing/upload":
            return self.reply(404, {"error": {"message": "no project"}})
        head = b"Content-Type: " + self.headers["Content-Type"].encode() + b"\r\n\r\n"
        parts = {p.get_param("name", header="content-disposition"): p for p in message_from_bytes(head + body).get_payload()}
        name = parts["name"].get_payload()
        if fake["upload_mode"] == "reject":
            return self.reply(200, {"success": False, "message": "ditolak " + FAKE_KEY})
        if fake["upload_mode"] == "slow":
            time.sleep(0.4)
        duplicate = any(u["name"] == name for u in fake["uploads"])
        fake["uploads"].append({"name": name, "split": parts["split"].get_payload(), "query": parse_qs(url.query),
                                "size": len(parts["file"].get_payload(decode=True))})
        self.reply(200, {"duplicate": True} if duplicate else {"success": True, "id": "x"})

    def log_message(self, *args):
        pass


def png(width=1000, height=800):
    def chunk(kind, data):
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))
    rows = (b"\x00" + b"\x80" * width) * height
    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 0, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(rows)) + chunk(b"IEND", b""))


def boxes(counts, confidence=0.95):
    """Non-overlapping predictions, one per package."""
    names = [name for name, qty in counts.items() for _ in range(qty)]
    return [{"x": 60 + n % 8 * 110, "y": 60 + n // 8 * 110, "width": 90, "height": 90,
             "confidence": confidence, "class": name} for n, name in enumerate(names)]

passed = failed = 0


def check(name, condition, detail=""):
    global passed, failed
    if condition:
        passed += 1
        print(f"  ok    {name}")
    else:
        failed += 1
        print(f"  FAIL  {name}  {detail}")


def call(method, path, body=None, pin=None, headers=None, raw=False):
    headers = dict(headers or {})
    data = None
    if method != "GET":
        data = json.dumps(body or {}).encode()
        headers.setdefault("Content-Type", "application/json")
    if COOKIE and "Cookie" not in headers:
        headers["Cookie"] = COOKIE
    if pin == "supervisor":
        headers["X-Supervisor-PIN"] = SUPERVISOR
    request = urllib.request.Request(API + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            content = response.read()
            return response.status, content if raw else json.loads(content)
    except urllib.error.HTTPError as error:
        content = error.read()
        try:
            return error.code, json.loads(content)
        except ValueError:
            return error.code, content


def raw(method, path, body=None, headers=None, cookie=False):
    """One request without following redirects: (status, headers, body)."""
    import http.client
    headers = dict(headers or {})
    if cookie and COOKIE:
        headers["Cookie"] = COOKIE
    if isinstance(body, dict):
        body = json.dumps(body).encode()
        headers.setdefault("Content-Type", "application/json")
    connection = http.client.HTTPConnection("127.0.0.1", 18080, timeout=15)
    connection.request(method, path, body, headers)
    response = connection.getresponse()
    answer = (response.status, {k.lower(): v for k, v in response.getheaders()}, response.read())
    connection.close()
    return answer


def login(user=AUTH_USER, password=AUTH_PASSWORD, forwarded=None):
    headers = {"X-Forwarded-For": forwarded} if forwarded else {}
    return raw("POST", "/api/login", {"user": user, "password": password}, headers)


def table(items, condition="normal"):
    status, body = call("POST", "/api/sim/scene", {"items": items, "condition": condition})
    assert status == 200, body


def verify(order):
    status, body = call("POST", f"/api/orders/{order}/verify", {"station_id": 1})
    assert status == 200, (status, body)
    return body


def order_status(order):
    return call("GET", f"/api/orders/{order}")[1]["status"]


def collect(sku, purpose, count):
    status, session = call("POST", f"/api/skus/{sku}/sessions", {"purpose": purpose})
    assert status == 201, session
    table({sku: count})
    status, body = call("POST", f"/api/sessions/{session['id']}/capture")
    assert status == 200, body
    status, body = call("POST", f"/api/sessions/{session['id']}/accept-all")
    assert status == 200, body
    return session["id"]


def train(simulate):
    status, body = call("POST", "/api/models", {"simulate": simulate})
    assert status == 202, (status, body)
    for _ in range(100):
        models = call("GET", "/api/models")[1]
        model = next(m for m in models if m["version"] == body["version"])
        if model["status"] != "training":
            return model, body
        time.sleep(0.1)
    raise AssertionError("training did not finish")


def auth_scenarios():
    global COOKIE
    print("Login")
    status, _, body = raw("GET", "/api/orders")
    check("tanpa login: data ditolak", status == 401 and json.loads(body)["error"] == "silakan login", (status, body))
    check("status sesi", json.loads(raw("GET", "/api/session")[2]) == {"required": True, "authenticated": False})
    check("health publik hanya memuat database", set(json.loads(raw("GET", "/api/health")[2])) == {"database"})
    for path in ("/files/foto/training/x.jpg", "/files/captures/x.svg", "/hp/status", "/api/roboflow/settings", "/api/upload"):
        check(f"tanpa login: {path} ditolak", raw("GET", path)[0] == 401)
    status, headers, _ = raw("GET", "/hp")
    check("halaman HP mengarahkan ke login", status == 302 and headers["location"] == "/?next=/hp", (status, headers.get("location")))
    form = b'--x\r\nContent-Disposition: form-data; name="photo"; filename="a.jpg"\r\nContent-Type: image/jpeg\r\n\r\nabc\r\n--x--\r\n'
    answer = raw("POST", "/hp/photos?folder=training", form, {"Content-Type": "multipart/form-data; boundary=x"})
    check("kirim foto HP tanpa login ditolak", answer[0] == 401, answer)
    for path in ("/API/orders", "/Api/skus", "/FILES/foto/training/x.jpg", "/HP"):
        check(f"huruf besar kecil tidak melewati login: {path}", raw("GET", path)[0] in (401, 404))
    check("halaman web terbuka (tanpa data)", raw("GET", "/")[0] in (200, 404))

    check("password salah", login(password="salah")[0] == 401)
    check("nama salah", login(user="orang")[0] == 401)
    check("login dari situs lain ditolak", raw("POST", "/api/login", {"user": AUTH_USER, "password": AUTH_PASSWORD}, {"Origin": "https://jahat.example"})[0] == 403)
    status, headers, _ = login()
    cookie = headers.get("set-cookie", "")
    check("login berhasil", status == 200, status)
    check("cookie HttpOnly, Secure, SameSite=Lax", all(flag in cookie.lower() for flag in ("httponly", "secure", "samesite=lax", "path=/")), cookie)
    token = cookie.split(";")[0].split("=", 1)[1]
    check("token acak panjang", len(token) >= 40)
    COOKIE = f"ptbji_session={token}"
    check("dengan login: data terbuka", raw("GET", "/api/orders", cookie=True)[0] == 200)
    check("sesi terbaca", json.loads(raw("GET", "/api/session", cookie=True)[2])["authenticated"] is True)
    status, _, page = raw("GET", "/hp", cookie=True)
    check("halaman HP terbuka setelah login", status == 200 and b"Ambil foto" in page)
    check("tulis dari situs lain ditolak", raw("POST", "/api/orders/import", {"csv": "x"}, {"Origin": "https://jahat.example"}, cookie=True)[0] == 403)
    check("tulis dari alamat sendiri lolos penjaga", raw("POST", "/api/orders/import", {"csv": "x"}, {"Origin": "http://127.0.0.1:18080"}, cookie=True)[0] == 400)

    raw("POST", "/api/logout", {}, cookie=True)
    check("keluar mencabut sesi di server", raw("GET", "/api/orders", cookie=True)[0] == 401)
    status, headers, _ = login()
    COOKIE = headers["set-cookie"].split(";")[0]

    for _ in range(8):
        login(password="tebak", forwarded="9.9.9.9")
    check("terlalu banyak salah: diblokir walau password benar", login(forwarded="9.9.9.9")[0] == 429)
    check("alamat lain tidak ikut diblokir", login(forwarded="8.8.8.8, 7.7.7.7")[0] == 200)
    spoof = login(forwarded="1.1.1.1, 9.9.9.9")
    check("alamat palsu di depan tidak mengubah hitungan", spoof[0] == 429, spoof[0])
    check("password tidak ada di log", AUTH_PASSWORD not in (WORK / "services.log").read_text())


def scenarios():
    auth_scenarios()
    print("Verifikasi")
    no = "BJI-00182"
    exact = {"SKU_001": 10, "SKU_002": 11, "SKU_003": 5}

    table(exact)
    r = verify(no)
    check("T01 sesuai -> MATCH", r["status"] == "MATCH", r["status"])
    check("order menjadi verified", order_status(no) == "verified")
    check("3 foto tersimpan", len(r["frames"]) == 3)
    status, photo = call("GET", "/files/" + r["frames"][0]["image_path"], raw=True)
    check("foto bisa dibuka", status == 200 and b"<svg" in photo)

    table({"SKU_001": 11, "SKU_002": 10, "SKU_003": 5})
    r = verify(no)
    diffs = {i["sku"]: i["diff"] for i in r["items"]}
    check("T02 tukar qty -> MISMATCH", r["status"] == "MISMATCH", r["status"])
    check("selisih +1 dan -1", diffs == {"SKU_001": 1, "SKU_002": -1, "SKU_003": 0}, diffs)
    check("verify ulang membatalkan status verified", order_status(no) == "open")
    mismatch_id = r["id"]

    cases = [
        ("T03 kurang 1", {**exact, "SKU_001": 9}, "normal", "MISMATCH"),
        ("T04 lebih 1", {**exact, "SKU_003": 6}, "normal", "MISMATCH"),
        ("T05 SKU salah", {**exact, "SKU_003": 4, "SKU_004": 1}, "normal", "MISMATCH"),
        ("T06 SKU di luar order", {**exact, "SKU_004": 1}, "normal", "MISMATCH"),
        ("meja kosong", {}, "normal", "MISMATCH"),
        ("T07 barang asing", exact, "unknown", "NEED_REVIEW"),
        ("T08 menumpuk", exact, "overlap", "NEED_REVIEW"),
        ("T11 blur", exact, "blur", "NEED_REVIEW"),
        ("confidence rendah", exact, "low_conf", "NEED_REVIEW"),
        ("hasil antar foto beda", exact, "frame_diff", "NEED_REVIEW"),
        ("T15 kamera mati", exact, "camera_down", "ERROR"),
    ]
    for name, items, condition, want in cases:
        table(items, condition)
        r = verify(no)
        check(f"{name} -> {want}", r["status"] == want, f"{r['status']} {r['reason']}")
        check(f"{name}: order tetap open", order_status(no) == "open")

    print("Override")
    last = r["id"]
    good = {"supervisor": "Budi", "reason": "salah_deteksi"}
    check("tanpa PIN ditolak", call("POST", f"/api/verifications/{last}/override", good)[0] == 401)
    check("PIN salah ditolak", call("POST", f"/api/verifications/{last}/override", good, headers={"X-Supervisor-PIN": "salah"})[0] == 401)
    check("verifikasi lama ditolak", call("POST", f"/api/verifications/{mismatch_id}/override", good, "supervisor")[0] == 409)
    check("'lainnya' tanpa catatan ditolak", call("POST", f"/api/verifications/{last}/override", {**good, "reason": "lainnya"}, "supervisor")[0] == 400)
    status, body = call("POST", f"/api/verifications/{last}/override", good, "supervisor")
    check("override berhasil", status == 200 and body["override_by"] == "Budi", body)
    check("status asli AI tidak ditimpa", body["status"] == "ERROR")
    check("order verified lewat override", order_status(no) == "verified")
    check("override dua kali ditolak", call("POST", f"/api/verifications/{last}/override", good, "supervisor")[0] == 409)

    table(exact)
    codes = []
    with ThreadPoolExecutor(8) as pool:
        for _ in range(5):
            codes += [c for c, _ in pool.map(lambda _: call("POST", f"/api/orders/{no}/verify", {"station_id": 1}), range(16))]
    check("tombol ditekan beruntun: hanya 200 atau 409", set(codes) <= {200, 409} and 200 in codes,
          {c: codes.count(c) for c in set(codes)})
    history = call("GET", "/api/verifications?status=PENDING")[1]
    check("tidak ada verifikasi tertinggal PENDING", history == [], history)

    print("Order")
    csv = "order_no,sku_code,qty\nORD-1,SKU_001,2\nORD-1,SKU_002,1\nORD-2,SKU_003,4\n"
    status, body = call("POST", "/api/orders/import", {"csv": "﻿" + csv})
    check("import CSV", status == 201 and body["imported"] == ["ORD-1", "ORD-2"], body)
    bad = "order_no,sku_code,qty\nORD-3,SKU_001,2\nORD-4,SKU_999,1\n"
    check("CSV salah ditolak", call("POST", "/api/orders/import", {"csv": bad})[0] == 400)
    check("import bersifat semua atau tidak", call("GET", "/api/orders/ORD-3")[0] == 404)
    dup = {"order_no": "ORD-5", "items": [{"sku": "SKU_001", "qty": 1}, {"sku": "SKU_001", "qty": 2}]}
    check("SKU ganda ditolak", call("POST", "/api/orders", dup)[0] == 400)
    check("qty nol ditolak", call("POST", "/api/orders", {"order_no": "ORD-6", "items": [{"sku": "SKU_001", "qty": 0}]})[0] == 400)
    check("nomor order ganda ditolak", call("POST", "/api/orders", {"order_no": "ORD-1", "items": [{"sku": "SKU_001", "qty": 1}]})[0] == 409)

    print("Keamanan dasar")
    check("POST bukan JSON ditolak", call("POST", f"/api/orders/{no}/verify", headers={"Content-Type": "text/plain"})[0] == 415)
    check("Host asing ditolak", call("GET", "/api/orders", headers={"Host": "evil.example"})[0] == 403)
    check("halaman training terbuka tanpa PIN", call("GET", "/api/models")[0] == 200)
    check("file model tidak disajikan", call("GET", "/files/models/cls-v2.json", raw=True)[0] == 404)

    roboflow_scenarios()
    upload_scenarios()
    dataset_scenarios()

    print("Training")
    status, body = call("POST", "/api/skus", {"code": "SKU_011", "name": "Produk K"})
    check("tambah SKU ke-11", status == 201, body)
    call("POST", "/api/orders", {"order_no": "ORD-NEW", "items": [{"sku": "SKU_011", "qty": 2}]})
    table({"SKU_011": 2})
    r = verify("ORD-NEW")
    check("SKU belum dilatih -> NEED_REVIEW", r["status"] == "NEED_REVIEW" and r["reason"] == "sku_not_in_model", r["reason"])

    status, body = call("POST", "/api/models", {})
    check("training tanpa data ditolak", status == 409, body)
    for i in range(1, 12):
        collect(f"SKU_{i:03d}", "train", 4)
        collect(f"SKU_{i:03d}", "test", 3)

    table({"SKU_001": 2, "SKU_002": 1})
    _, session = call("POST", "/api/skus/SKU_001/sessions", {"purpose": "train"})
    call("POST", f"/api/sessions/{session['id']}/capture")
    _, session = call("POST", f"/api/sessions/{session['id']}/accept-all")
    states = sorted((i["suspect_sku"] or "-", i["status"]) for i in session["images"])
    check("foto SKU lain ditandai dan tidak ikut diterima",
          states == [("-", "accepted"), ("-", "accepted"), ("SKU_002", "pending")], states)

    bad_model, _ = train("bad")
    check("model buruk ditolak gerbang", bad_model["status"] == "rejected" and bad_model["reasons"], bad_model)
    status, _ = call("POST", f"/api/models/{bad_model['version']}/activate")
    check("model ditolak tidak bisa diaktifkan", status == 409)

    good_model, started = train("good")
    check("model baik lulus", good_model["status"] == "ready", good_model)
    check("11 SKU diikutkan", len(good_model["sku_codes"]) == 11 and started["skipped"] == [])
    table({"SKU_011": 2})
    check("model lama tetap dipakai sebelum aktivasi", verify("ORD-NEW")["classifier_ver"] == "cls-demo")
    status, body = call("POST", f"/api/models/{good_model['version']}/activate")
    check("aktivasi", status == 200, body)
    table({"SKU_011": 2})
    r = verify("ORD-NEW")
    check("SKU baru dikenali -> MATCH", r["status"] == "MATCH", f"{r['status']} {r['reason']}")

    status, body = call("POST", "/api/models/cls-demo/activate")
    check("rollback", status == 200, body)
    table({"SKU_011": 2})
    check("setelah rollback SKU baru kembali NEED_REVIEW", verify("ORD-NEW")["status"] == "NEED_REVIEW")


def roboflow_scenarios():
    print("Roboflow (tiruan)")
    settings, put = "/api/roboflow/settings", "/api/roboflow/settings"
    call("POST", "/api/orders", {"order_no": "FOTO-1", "items": [{"sku": "SKU_001", "qty": 10}, {"sku": "SKU_002", "qty": 11}]})
    image = base64.b64encode(png()).decode()

    def photo(predictions, order="FOTO-1"):
        fake["predictions"] = predictions
        return call("POST", f"/api/orders/{order}/verify-photo", {"station_id": 1, "image": image})

    status, body = call("GET", "/api/roboflow/status")
    check("tanpa API key: belum diatur", status == 200 and not body["configured"], body)
    check("foto ditolak sebelum diatur", photo([])[0] == 409)
    check("publishable key ditolak", call("PUT", put, {"api_key": "rf_abcdefghij"})[0] == 400)
    check("key berformat salah ditolak", call("PUT", put, {"api_key": "ada spasi di sini"})[0] == 400)
    for bad in ("bji", "../etc/1", "bji/..", "a/b/c", "http://x/1"):
        check(f"Model ID {bad!r} ditolak", call("PUT", put, {"model_id": bad})[0] == 400)

    call("PUT", put, {"api_key": FAKE_KEY + "salah", "model_id": "bji/1"})
    status, body = call("GET", "/api/roboflow/status")
    check("key salah: gagal", body["configured"] and not body["connected"] and body["error"], body)
    status, r = photo(boxes({"SKU_001": 10}))
    check("key salah: ERROR roboflow_key", r["status"] == "ERROR" and r["reason"] == "roboflow_key", r)

    status, body = call("PUT", put, {"api_key": FAKE_KEY})
    check("key tersimpan dan disamarkan", body["api_key_set"] and body["api_key_hint"] == "••••" + FAKE_KEY[-4:], body)
    check("model ID tidak ikut terhapus", body["model_id"] == "bji/1", body)
    for path in (settings, "/api/config", "/api/roboflow/status"):
        check(f"key tidak dikembalikan oleh {path}", FAKE_KEY not in json.dumps(call("GET", path)[1]))
    status, body = call("GET", "/api/roboflow/status")
    check("terhubung", body["connected"] and body["workspace"] == "uji" and body["projects"][0]["images"] == 3, body)

    status, r = photo(boxes({"SKU_001": 10, "sku_002": 11}))
    check("foto sesuai -> MATCH (nama class tidak peka huruf besar)", r["status"] == "MATCH", (r["status"], r["reason"]))
    check("MATCH dari upload tidak memverifikasi order", order_status("FOTO-1") == "open")
    sent = fake["requests"][-1]
    check("foto terkirim utuh ke model", sent["image"] == png() and sent["path"] == "/bji/1")
    check("API key tidak dikirim lewat URL", "api_key" not in sent["query"], sent["query"])
    check("foto bukti tersimpan", call("GET", "/files/" + r["frames"][0]["image_path"], raw=True)[1] == png())

    status, r = photo(boxes({"SKU_001": 11, "SKU_002": 10}))
    counts = {i["sku"]: i["detected"] for i in r["items"]}
    check("tukar qty -> MISMATCH dengan hitungan per produk",
          r["status"] == "MISMATCH" and counts == {"SKU_001": 11, "SKU_002": 10}, (r["status"], counts))
    check("tidak ada produk -> MISMATCH", photo([])[1]["status"] == "MISMATCH")
    exact = {"SKU_001": 10, "SKU_002": 11}
    check("confidence rendah -> NEED_REVIEW", photo(boxes(exact, 0.4))[1]["status"] == "NEED_REVIEW")
    r = photo(boxes({"SKU_001": 10, "ayam": 11}))[1]
    check("class tak dikenal -> NEED_REVIEW", r["status"] == "NEED_REVIEW", r["status"])
    edge = boxes(exact)
    edge[0]["x"] = 40
    check("kemasan di tepi foto -> NEED_REVIEW", photo(edge)[1]["reason"] == "clipped_or_overlap")
    double = boxes(exact)
    double.append(dict(double[0]))
    check("kotak ganda -> NEED_REVIEW", photo(double)[1]["reason"] == "clipped_or_overlap")
    side = boxes(exact)
    side[1]["x"] = side[0]["x"] + 60  # boxes 90 wide, 60 apart: overlap 0.2 of the union
    check("tumpang-tindih sedang (tongkat miring) -> MATCH", photo(side)[1]["status"] == "MATCH", photo(side)[1]["reason"])
    heavy = boxes(exact)
    heavy[1]["x"], heavy[1]["y"] = heavy[0]["x"] + 20, heavy[0]["y"] + 10  # nearly on top of each other
    check("tumpang-tindih besar -> NEED_REVIEW", photo(heavy)[1]["reason"] == "clipped_or_overlap")
    check("jawaban tanpa kotak -> ERROR", photo([{"class": "SKU_001", "confidence": 0.9}])[1]["reason"] == "roboflow_error")
    counted = lambda predictions: (fake.update(predictions=predictions), call("POST", "/api/count-photo", {"image": image}))[1]
    body = counted(boxes({"SKU_001": 2, "SKU_003": 3}))
    check("hitung tanpa order", {c["sku"]: c["qty"] for c in body[1]["counts"]} == {"SKU_001": 2, "SKU_003": 3} and body[1]["total"] == 5, body)
    check("hasil hitung memuat foto dan kotak", len(body[1]["frames"][0]["detections"]) == 5 and body[1]["frames"][0]["image_path"].startswith("captures/"))
    body = counted(boxes({"SKU_001": 2}) + boxes({"SKU_002": 1}, 0.4))
    check("kotak ragu tidak dihitung tetapi dilaporkan", body[1]["total"] == 2 and len(body[1]["uncertain"]) == 1 and body[1]["warnings"], body[1])
    body = counted(boxes({"SKU_001": 1}) + [{"x": 300, "y": 60, "width": 90, "height": 90, "confidence": 0.95, "class": "ayam"}])
    check("kelas asing tidak dihitung", body[1]["total"] == 1 and body[1]["uncertain"][0]["class"] == "ayam", body[1])
    before = len(call("GET", "/api/verifications")[1])
    counted(boxes({"SKU_001": 1}))
    check("hitung tanpa order tidak tercatat di riwayat", len(call("GET", "/api/verifications")[1]) == before)
    status, body = call("POST", "/api/count-photo", {"image": base64.b64encode(b"bukan foto").decode()})
    check("hitung: bukan foto ditolak", status == 400, body)
    status, body = call("POST", "/api/orders/FOTO-1/verify-photo", {"image": base64.b64encode(b"bukan foto").decode()})
    check("file bukan foto ditolak", status == 400, body)
    big = base64.b64encode(png() + bytes(5 << 20)).decode()
    fake["predictions"] = []
    check("foto 5 MB diterima", call("POST", "/api/orders/FOTO-1/verify-photo", {"image": big})[0] == 200)

    call("PUT", put, {"model_id": "bji/9"})
    check("model salah -> ERROR roboflow_model", photo([])[1]["reason"] == "roboflow_model")
    _, body = call("PUT", put, {"api_key": ""})
    check("hapus key", not body["api_key_set"] and body["model_id"] == "bji/9", body)
    check("key tidak muncul di log", FAKE_KEY not in (WORK / "services.log").read_text())


def send(url, photo=None, method=None):
    """Request to the phone upload server, with an optional multipart photo."""
    data, headers = None, {}
    if photo is not None:
        boundary = "x" + secrets.token_hex(12)
        data = (f"--{boundary}\r\nContent-Disposition: form-data; name=\"photo\"; filename=\"../../a.jpg\"\r\n"
                "Content-Type: image/jpeg\r\n\r\n").encode() + photo + f"\r\n--{boundary}--\r\n".encode()
        headers["Content-Type"] = f"multipart/form-data; boundary={boundary}"
    request = urllib.request.Request(url, data=data, headers=headers, method=method or ("POST" if data else "GET"))
    try:
        with urllib.request.urlopen(request, timeout=15) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, error.read()
    except OSError:
        return 0, b""  # nothing is listening


def upload_scenarios():
    print("Upload dari HP")
    host = "http://127.0.0.1:18091"
    folder = WORK / "foto"
    check("tanpa order UJI: tidak ada rencana foto", call("GET", "/api/photos")[1]["next"] is None)
    call("POST", "/api/orders/import", {"csv": "order_no,sku_code,qty\nUJI-01,SKU_001,2\nUJI-01,SKU_002,3\nUJI-02,SKU_003,3\n"})
    plan = call("GET", "/api/photos")[1]
    shot = plan["next"]
    check("petunjuk foto pertama", shot["n"] == 1 and shot["total"] == 140 and len(shot["items"]) == 1 and len(shot["leave"]) == 2, shot)
    check("susunan foto uji dari order", [i["qty"] for i in plan["slots"][0]["items"]] == [2, 3] and plan["slots"][2]["items"] == [], plan["slots"][:3])
    check("upload HP mati secara default", send(host + "/abcdefgh")[0] == 0 and not call("GET", "/api/upload")[1]["enabled"])
    status, body = call("POST", "/api/upload", {"enabled": True})
    check("dinyalakan", status == 200 and body["enabled"] and len(body["urls"]) == 1 and body["expires_at"], body)
    url = body["urls"][0]
    check("kode 8 karakter", len(url.rsplit("/", 1)[1]) == 8, url)
    status, page = send(url)
    check("halaman HP terbuka", status == 200 and b"Ambil foto" in page)
    check("kode salah ditolak", send(host + "/abcdefgh")[0] == 404)
    for path in ("/api/orders", "/api/roboflow/settings", "/files/foto/training/x.jpg"):
        check(f"{path} tidak ada di port upload", send(host + path)[0] == 404 and send(url + path)[0] == 404)

    photo = png(1600, 1600)
    status, saved = send(url + "/photos?folder=training", photo)
    name = json.loads(saved).get("name", "")
    check("foto training tersimpan utuh", status == 201 and (folder / "training" / name).read_bytes() == photo, saved)
    check("nama file dari server, bukan dari HP", name.startswith("hp_") and name.endswith(".png"), name)
    check("resolusi kecil diberi tanda", json.loads(send(url + "/photos?folder=training", png(300, 300))[1])["small"])
    check("bukan foto ditolak", send(url + "/photos?folder=training", b"halo")[0] == 400)
    check("folder lain ditolak", send(url + "/photos?folder=../x", photo)[0] == 400)
    check("terlalu besar ditolak", send(url + "/photos?folder=training", photo + bytes(15 << 20))[0] in (0, 400, 413))
    check("uji tanpa nomor ditolak", send(url + "/photos?folder=uji", photo)[0] == 400)
    send(url + "/photos?folder=uji&slot=4", photo)
    status, saved = send(url + "/photos?folder=uji&slot=4", png(1600, 1700))
    check("foto uji diberi nama sesuai nomor", json.loads(saved)["name"] == "uji-04.png", saved)
    check("foto yang diganti tidak hilang", len(list((folder / "dihapus").glob("*uji-04.png"))) == 1)
    status, state = send(url + "/status")
    state = json.loads(state)
    check("status untuk HP", state["training"] == 2 and state["slots"][3]["file"] == "uji-04.png", state["training"])
    check("petunjuk maju sesuai jumlah foto", state["next"]["n"] == 3, state["next"])
    check("daftar di aplikasi", len(call("GET", "/api/photos")[1]["training"]) == 2)
    check("foto bisa dilihat di komputer", call("GET", f"/files/foto/training/{name}", raw=True)[1] == photo)
    check("hapus dari HP", send(f"{url}/photos/training/{name}", method="DELETE")[0] == 200)
    check("dihapus berarti dipindahkan", len(list((folder / "dihapus").glob("*" + name))) == 1)
    check("hapus di luar folder ditolak", send(url + "/photos/training/..%2F..%2Fserver.jpg", method="DELETE")[0] == 404)
    check("kode tidak tercatat di log", url.rsplit("/", 1)[1] not in (WORK / "services.log").read_text())

    call("POST", "/api/upload", {"enabled": False})
    check("dimatikan: port tertutup", send(url)[0] == 0)
    new = call("POST", "/api/upload", {"enabled": True})[1]["urls"][0]
    check("kode baru setiap dinyalakan", new != url and send(url)[0] == 404)
    for _ in range(40):
        send(host + "/zzzzzzzz")
    time.sleep(0.5)
    body = call("GET", "/api/upload")[1]
    check("mati sendiri setelah banyak kode salah", not body["enabled"] and body["notice"] and send(new)[0] == 0, body)


def dataset_scenarios():
    print("Upload ke Roboflow (tiruan)")
    path = "/api/roboflow/upload"
    folder = WORK / "foto" / "training"
    for i in range(12):
        (folder / f"IMG_{i}.png").write_bytes(png(40 + i, 40))
    total = len([p for p in folder.iterdir() if not p.name.startswith(".")])
    (WORK / "foto" / "uji" / "uji-01.png").write_bytes(png())

    def run(project="bji-packing"):
        status, body = call("POST", path, {"project": project, "confirmed": True})
        assert status == 202, (status, body)
        return finish()

    def finish():
        for _ in range(200):
            body = call("GET", path + "?project=bji-packing")[1]
            if not body["job"]["running"]:
                return body
            time.sleep(0.05)
        raise AssertionError("upload did not finish")

    check("tanpa key ditolak", call("POST", path, {"project": "bji-packing", "confirmed": True})[0] == 409)
    call("PUT", "/api/roboflow/settings", {"api_key": FAKE_KEY})
    check("tanpa konfirmasi privasi ditolak", call("POST", path, {"project": "bji-packing"})[0] == 400)
    check("nama project berbahaya ditolak", call("POST", path, {"project": "../x", "confirmed": True})[0] == 400)
    body = run("salah")
    check("project salah: berhenti pada foto pertama", body["job"]["failed"] == 1 and body["job"]["done"] == 0 and body["job"]["error"], body)
    fake["upload_mode"] = "reject"
    body = run()
    check("ditolak beruntun: berhenti setelah 3", body["job"]["failed"] == 3 and body["pending"] == total, body)
    check("pesan error tidak membocorkan key", FAKE_KEY not in json.dumps(body) and "***" in body["job"]["error"], body["job"])

    fake["upload_mode"] = "slow"
    call("POST", path, {"project": "bji-packing", "confirmed": True})
    check("upload ganda bersamaan ditolak", call("POST", path, {"project": "bji-packing", "confirmed": True})[0] == 409)
    time.sleep(0.9)
    call("POST", path + "/stop")
    body = finish()
    check("bisa dihentikan", 0 < body["sent"] < total, body)
    fake["upload_mode"] = "ok"
    body = run()
    check("lanjut sampai semua terkirim", body["pending"] == 0 and body["sent"] == total, body)
    names = {u["name"] for u in fake["uploads"]}
    check("semua foto training sampai", len(names) == total, (len(names), total))
    check("foto uji tidak pernah dikirim", not any(n.startswith("uji-") for n in names))
    check("dibagi train, valid, test", {u["split"] for u in fake["uploads"]} <= {"train", "valid", "test"})
    check("file terkirim utuh", all(u["size"] == (folder / u["name"]).stat().st_size for u in fake["uploads"]))
    check("key tidak di URL", all("api_key" not in u["query"] for u in fake["uploads"]))
    check("tidak ada yang diupload dua kali", call("POST", path, {"project": "bji-packing", "confirmed": True})[0] == 409)
    check("project terakhir diingat", call("GET", path)[1]["project"] == "bji-packing")
    check("key tidak muncul di log upload", FAKE_KEY not in (WORK / "services.log").read_text())
    call("PUT", "/api/roboflow/settings", {"api_key": ""})


def main():
    sock, pgdata, data = WORK / "sock", WORK / "pgdata", WORK / "data"
    if pgdata.exists():
        subprocess.run(["pg_ctl", "-D", pgdata, "-m", "immediate", "stop"], capture_output=True)
    shutil.rmtree(WORK, ignore_errors=True)
    sock.mkdir(parents=True)
    binary = WORK / "server"
    subprocess.run(["go", "build", "-o", binary, "./cmd/server"], cwd=ROOT / "backend", check=True)
    subprocess.run(["initdb", "-D", pgdata, "-U", "ptbji", "--auth=trust", "-E", "UTF8", "--locale=C"], check=True, capture_output=True)
    options = f"-p 5434 -c listen_addresses='' -c unix_socket_directories='{sock}'"
    subprocess.run(["pg_ctl", "-D", pgdata, "-l", WORK / "postgres.log", "-w", "-o", options, "start"], check=True, capture_output=True,
                   env={**os.environ, "LC_ALL": "C"})  # macOS: postgres needs a valid locale
    processes = []
    imitation = ThreadingHTTPServer(("127.0.0.1", 18099), FakeRoboflow)
    threading.Thread(target=imitation.serve_forever, daemon=True).start()
    try:
        subprocess.run(["createdb", "-h", sock, "-p", "5434", "-U", "ptbji", "ptbji"], check=True)
        env = {
            **os.environ,
            "AUTH_USER": AUTH_USER, "AUTH_PASSWORD": AUTH_PASSWORD, "REQUIRE_AUTH": "1", "COOKIE_SECURE": "0" if os.environ.get("E2E_PLAIN") else "1", "ALLOW_INSECURE_HTTP": "1" if os.environ.get("E2E_PLAIN") else "0", "TRUST_PROXY": "1",
            "ADDR": "127.0.0.1:18080", "VISION_URL": "http://127.0.0.1:18090", "VISION_PORT": "18090",
            "DATABASE_URL": f"host={sock} port=5434 user=ptbji dbname=ptbji",
            "DATA_DIR": str(data),
            # A local imitation: tests never call the real Roboflow.
            "PHOTO_DIR": str(WORK / "foto"), "UPLOAD_ADDR": "127.0.0.1:18091",
            "ROBOFLOW_API_URL": FAKE_ROBOFLOW, "ROBOFLOW_INFERENCE_URL": FAKE_ROBOFLOW,
            "SEED_DEMO": "1", "SUPERVISOR_PIN": SUPERVISOR,
            "MIN_TRAIN_IMAGES": "4", "MIN_TEST_IMAGES": "3", "MIN_TRAIN_SESSIONS": "1", "MOCK_TRAIN_SECONDS": "0.3",
        }
        log = open(WORK / "services.log", "w")
        for command in ([sys.executable, ROOT / "vision" / "mock_service.py"], [binary]):
            processes.append(subprocess.Popen(command, env=env, cwd=ROOT / "backend", stdout=log, stderr=log))
        for _ in range(100):
            try:
                global COOKIE
                status, headers, _ = login()
                if status == 200:
                    COOKIE = headers["set-cookie"].split(";")[0]
                    health = call("GET", "/api/health")[1]
                    if health["vision"] and health["database"]:
                        break
            except OSError:
                pass
            time.sleep(0.1)
        else:
            raise SystemExit(f"services did not start, see {WORK / 'services.log'}")
        scenarios()
        processes[0].terminate()
        processes[0].wait()
        print("Gangguan")
        r = verify("BJI-00182")
        check("vision service mati -> ERROR", r["status"] == "ERROR", r["status"])
    finally:
        for process in processes:
            process.terminate()
        subprocess.run(["pg_ctl", "-D", pgdata, "-m", "fast", "stop"], capture_output=True)
    print(f"\n{passed} lulus, {failed} gagal")
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
