---
type: spec
status: draft
tags: [ptbji, arsitektur, api]
---

# Kontrak API

## Backend (Go Fiber)

| Method | Path | Fungsi |
|---|---|---|
| POST | `/api/orders` | Buat order manual |
| POST | `/api/orders/import` | Import CSV |
| GET | `/api/orders/:orderNo` | Detail order |
| POST | `/api/orders/:orderNo/verify` | Mulai verifikasi |
| GET | `/api/verifications` | Riwayat, filter tanggal dan status |
| GET | `/api/verifications/:id` | Detail dan foto |
| POST | `/api/verifications/:id/override` | Override supervisor (header `X-Supervisor-PIN`) |
| GET | `/api/skus` | Daftar SKU |
| GET | `/api/orders` | Daftar order |
| GET | `/api/config` | Ambang dan syarat training |
| GET / POST | `/api/roboflow/upload` | Status, mulai upload foto training |
| POST | `/api/roboflow/upload/stop` | Hentikan upload |
| GET | `/api/roboflow/status` | Cek API key, workspace, daftar project (hanya baca) |
| GET / PUT | `/api/roboflow/settings` | API key (disamarkan) dan Model ID |
| POST | `/api/orders/:orderNo/verify-photo` | Hitung dari foto upload lewat Roboflow |
| GET | `/api/health` | Status backend, vision, kamera, DB |

## Training (tanpa PIN, lihat D10)

| Method | Path | Fungsi |
|---|---|---|
| POST | `/api/skus` | Tambah SKU |
| POST | `/api/skus/:code/sessions` | Mulai sesi foto (`train` atau `test`) |
| GET | `/api/training/summary` | Jumlah foto per SKU |
| GET | `/api/sessions/:id` | Isi sesi |
| POST | `/api/sessions/:id/capture` | Ambil foto dan potong kemasan |
| POST | `/api/sessions/:id/accept-all` | Terima crop tanpa peringatan |
| PATCH | `/api/training-images/:id` | Terima atau tolak crop |
| POST | `/api/models` | Mulai training |
| GET | `/api/models` | Daftar versi, progres, hasil uji |
| POST | `/api/models/:version/activate` | Aktifkan, juga untuk rollback |

## Foto

| Method | Path | Fungsi |
|---|---|---|
| GET | `/api/photos` | Daftar foto training dan uji |
| DELETE | `/api/photos/:folder/:name` | Pindahkan foto ke `foto/dihapus` |
| GET / POST | `/api/upload` | Status, nyalakan atau matikan upload HP |

Server upload HP (port 8091, alamat `/:kode`): halaman, `/status`, `POST /photos?folder=&slot=`, `DELETE /photos/:folder/:name`.

## Format CSV order
```csv
order_no,sku_code,qty
BJI-00182,SKU_001,10
BJI-00182,SKU_002,11
BJI-00182,SKU_003,5
```

## Vision Service (internal)

`POST /infer`

Request:
```json
{ "verification_id": 123, "station_id": 1, "frames": 3, "classifier_version": "cls-v1" }
```

Request tidak memuat isi order, supaya model tidak tahu apa yang diharapkan. Backend menolak jawaban dengan `verification_id` atau versi model yang berbeda. Vision service mengirim juga deteksi berskor rendah, ambang diterapkan backend.

Response (tiap frame juga memuat `width` dan `height`):
```json
{
  "verification_id": 123,
  "detector_version": "det-v1",
  "classifier_version": "cls-v1",
  "frames": [
    {
      "image_path": "captures/2026-12-01/123_1.jpg",
      "quality_ok": true,
      "quality_note": null,
      "detections": [
        {
          "box": [120, 88, 410, 330],
          "det_conf": 0.97,
          "sku": "SKU_001",
          "cls_conf": 0.99,
          "cls_margin": 0.98,
          "clipped": false
        }
      ]
    }
  ]
}
```

`POST /capture`, `POST /train`, dan `GET /health`: lihat `backend/internal/vision/vision.go`.

Semua request tulis wajib `Content-Type: application/json`.

## Hasil verifikasi

```json
{
  "id": 123,
  "order_no": "BJI-00182",
  "status": "MISMATCH",
  "reason": "qty_diff",
  "items": [
    { "sku": "SKU_001", "expected": 10, "detected": 11, "diff": 1 },
    { "sku": "SKU_002", "expected": 11, "detected": 10, "diff": -1 },
    { "sku": "SKU_003", "expected": 5, "detected": 5, "diff": 0 }
  ]
}
```

Aturan status ada di [[Logika Verifikasi]].
