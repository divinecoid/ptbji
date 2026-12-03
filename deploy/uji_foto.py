#!/usr/bin/env python3
"""Runs the 20 test photos in foto/uji through the app and writes a report.

    python3 deploy/uji_foto.py

Each photo is checked against its own order (uji-04.jpg against UJI-04), then a
few photos against a deliberately wrong order. The photos are sent to the
Roboflow model for counting. They are not added to the dataset.

Needs the app running, and the Roboflow key and Model ID saved in it. Every run
leaves its verifications in the app's history, as evidence.
"""

import argparse
import base64
import json
import statistics
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from datetime import datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SLOTS = 20
EMPTY_TABLE = 19  # has no order of its own
# Wrong packing: (photo number, order it is wrongly checked against, why).
WRONG = [
    (3, "UJI-04", "rol dan lem tertukar"),
    (2, "UJI-20", "lem lebih 1"),
    (18, "UJI-01", "lem kurang 1"),
]


def call(api, method, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(api + path, data=data, method=method, headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(request, timeout=120) as response:
            return json.load(response)
    except urllib.error.HTTPError as error:
        try:
            message = json.load(error).get("error", "")
        except ValueError:
            message = ""
        raise SystemExit(f"{method} {path}: {error.code} {message}")
    except OSError as error:
        raise SystemExit(f"Aplikasi tidak bisa dihubungi di {api}: {error}")


def find_photo(folder, n):
    for extension in ("jpg", "jpeg", "png", "JPG", "JPEG", "PNG"):
        path = folder / f"uji-{n:02d}.{extension}"
        if path.exists():
            return path
    return None


def encode(path, scratch):
    """The same preparation as the app's upload: at most 2048 px, as JPEG."""
    out = Path(scratch) / (path.stem + ".jpg")
    done = subprocess.run(["sips", "-Z", "2048", "-s", "format", "jpeg", str(path), "--out", str(out)], capture_output=True)
    source = out if done.returncode == 0 else path
    return base64.b64encode(source.read_bytes()).decode()


def counts_of(items, skus, key):
    return {sku: next((i[key] for i in items if i["sku"] == sku), 0) for sku in skus}


def run_one(api, order, photo_b64, skus, truth):
    result = call(api, "POST", f"/api/orders/{order}/verify-photo", {"station_id": 1, "image": photo_b64})
    detected = counts_of(result["items"], skus, "detected") if result["status"] != "ERROR" else None
    boxes = [d for frame in result.get("frames", []) for d in frame["detections"]]
    return {
        "order": order, "status": result["status"], "reason": result["reason"], "detected": detected,
        "truth": truth, "ms": result.get("duration_ms") or 0,
        "min_conf": min((d["cls_conf"] for d in boxes), default=None), "id": result["id"],
    }


def line(counts, skus):
    return " / ".join(str(counts[s]) for s in skus) if counts else "-"


def report(rows, wrong_rows, skus, model, started, limits):
    exact = [r for r in rows if r["detected"] == r["truth"]]
    items_true = sum(sum(r["truth"].values()) for r in rows)
    found = sum(min(r["truth"][s], r["detected"][s]) for r in rows if r["detected"] for s in skus)
    extra = sum(max(r["detected"][s] - r["truth"][s], 0) for r in rows if r["detected"] for s in skus)
    # SESUAI is wrong when the photo does not show what was counted: the empty
    # table against an order, or any photo against a deliberately wrong order.
    false_match = [r for r in rows if r["status"] == "MATCH" and r["detected"] != r["truth"]] + \
                  [r for r in wrong_rows if r["status"] == "MATCH"]
    review_ok = [r for r in exact if r["status"] == "NEED_REVIEW"]
    review_wrong = [r for r in rows if r["status"] == "NEED_REVIEW" and r["detected"] != r["truth"]]
    wrong = [r for r in rows if r["detected"] != r["truth"]]
    errors = [r for r in rows + wrong_rows if r["status"] == "ERROR"]
    times = [r["ms"] for r in rows + wrong_rows if r["ms"]]
    trials = len(rows) + len(wrong_rows)

    out = [f"---\ntype: test-result\ndate: {started:%Y-%m-%d}\ntags: [ptbji, pengujian, roboflow]\n---\n",
           f"# Hasil Uji Foto, {started:%d-%m-%Y %H:%M}\n",
           f"Model: `{model}`. Susunan dan cara uji: [[Lembar Uji Foto]].\n",
           f"Batas yang dipakai: skor kotak minimal {limits['min_confidence'] * 100:.0f}%, tumpang-tindih antar kotak maksimal {limits['max_iou'] * 100:.0f}%.\n",
           "## Ringkasan\n", "| Ukuran | Hasil |", "|---|---|",
           f"| Foto dengan hitungan **tepat** semua produk | **{len(exact)} / {len(rows)}** |",
           f"| Barang asli yang ditemukan | {found} / {items_true} |",
           f"| Barang kelebihan (terhitung tetapi tidak ada di foto) | {extra} |",
           f"| **Salah tetapi SESUAI** (paling berbahaya) | **{len(false_match)}** dari {trials} uji |",
           f"| PERLU CEK pada foto yang hitungannya **benar** (bikin repot) | {len(review_ok)} / {len(exact)} |",
           f"| Foto yang hitungannya salah dan ditandai PERLU CEK | {len(review_wrong)} / {len(wrong)} |",
           f"| ERROR | {len(errors)} |"]
    if times:
        out.append(f"| Waktu per foto (median / terlama) | {statistics.median(times) / 1000:.1f} s / {max(times) / 1000:.1f} s |")
    out += ["", f"Urutan jumlah: {' / '.join(skus)}.\n", "## Tiap foto\n",
            "| No | Order | Susunan asli | Terhitung | Status | Skor terendah | Hasil |", "|---:|---|---|---|---|---:|---|"]
    for n, r in enumerate(rows, 1):
        ok = "✅ tepat" if r["detected"] == r["truth"] else "❌ salah"
        conf = f"{r['min_conf'] * 100:.0f}%" if r["min_conf"] is not None else "-"
        out.append(f"| {n:02d} | {r['order']} | {line(r['truth'], skus)} | {line(r['detected'], skus)} | {r['status']} | {conf} | {ok} |")
    out += ["", "## Uji salah packing (tidak boleh SESUAI)\n", "| Foto | Order yang salah | Alasan | Status | Hasil |", "|---|---|---|---|---|"]
    for r in wrong_rows:
        out.append(f"| {r['photo']} | {r['order']} | {r['why']} | {r['status']} | {'❌ lolos' if r['status'] == 'MATCH' else '✅ tertangkap'} |")
    out += ["", "## Cara membaca", "",
            f"- Dari {trials} uji tanpa satu pun salah SESUAI, batas atas risiko salah SESUAI (tingkat keyakinan 95%) masih sekitar **{300 / max(trials, 1):.0f}%**. Contoh ini terlalu sedikit untuk membuktikan keamanan, hanya untuk gambaran awal."
            if not false_match else
            f"- Ada {len(false_match)} kasus salah tetapi SESUAI. Ini harus nol sebelum dipakai: periksa foto dan kotaknya, tambah data latih, lalu ulangi.",
            "- Hasil ini sahih hanya jika foto uji **tidak ikut** di foto latih (tidak diupload ke Roboflow) dan diambil di sesi terpisah.",
            "- Barang ini sangat berbeda bentuknya. Hasilnya tidak menggambarkan akurasi untuk produk PT BJI yang hanya beda label."]
    return "\n".join(out) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--api", default="http://127.0.0.1:8080", help="alamat backend aplikasi")
    parser.add_argument("--folder", type=Path, default=ROOT / "foto" / "uji")
    parser.add_argument("--output", type=Path, default=ROOT / "vault" / "06 Pengujian" / "Hasil Uji Foto.md")
    args = parser.parse_args()

    photos = {n: find_photo(args.folder, n) for n in range(1, SLOTS + 1)}
    missing = [f"uji-{n:02d}" for n, p in photos.items() if p is None]
    if missing:
        raise SystemExit(f"Foto uji belum lengkap, belum ada: {', '.join(missing)}\nPeriksa: python3 deploy/cek_foto.py")
    config = call(args.api, "GET", "/api/config")["photo"]
    if not config["ready"]:
        raise SystemExit("API key atau Model ID Roboflow belum diisi di aplikasi.")
    skus = sorted({i["sku"] for n in range(1, SLOTS + 1) if n != EMPTY_TABLE
                   for i in call(args.api, "GET", f"/api/orders/UJI-{n:02d}")["items"]})
    print(f"Model {config['model_id']} | produk: {', '.join(skus)}", flush=True)

    started = datetime.now()
    rows, wrong_rows = [], []
    with tempfile.TemporaryDirectory() as scratch:
        for n in range(1, SLOTS + 1):
            photo = encode(photos[n], scratch)
            if n == EMPTY_TABLE:
                order, truth = "UJI-01", {s: 0 for s in skus}
            else:
                order = f"UJI-{n:02d}"
                truth = {i["sku"]: i["qty"] for i in call(args.api, "GET", f"/api/orders/{order}")["items"]}
                truth = {s: truth.get(s, 0) for s in skus}
            row = run_one(args.api, order, photo, skus, truth)
            rows.append(row)
            print(f"  uji-{n:02d} {order}: asli {line(truth, skus)} | terhitung {line(row['detected'], skus)} | {row['status']}", flush=True)
            if row["status"] == "ERROR" and row["reason"] in ("roboflow_key", "roboflow_model", "roboflow_unreachable"):
                raise SystemExit(f"Dihentikan: {row['reason']}. Periksa koneksi Roboflow di aplikasi.")
        for n, order, why in WRONG:
            truth = rows[n - 1]["truth"]
            row = run_one(args.api, order, encode(photos[n], scratch), skus, truth)
            row.update(photo=f"uji-{n:02d}", why=why)
            wrong_rows.append(row)
            print(f"  salah packing uji-{n:02d} vs {order} ({why}): {row['status']}", flush=True)

    text = report(rows, wrong_rows, skus, config["model_id"], started, config)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(text)
    exact = sum(r["detected"] == r["truth"] for r in rows)
    print(f"\nTepat: {exact}/{SLOTS} | salah SESUAI: {sum(r['status'] == 'MATCH' for r in wrong_rows)} dari {len(wrong_rows)} uji salah packing")
    print(f"Laporan: {args.output}")


if __name__ == "__main__":
    sys.exit(main())
