---
type: decision-log
status: active
tags: [ptbji, keputusan]
---

# Log Keputusan

| ID | Tanggal | Keputusan | Alasan | Status |
|---|---|---|---|---|
| D01 | 2026-12-01 | Trigger manual, bukan video terus-menerus | Murah, sederhana | Diusulkan |
| D02 | 2026-12-01 | Pilot 1 station, 10 SKU | Validasi dulu sebelum scale | Diusulkan |
| D03 | 2026-12-01 | Roboflow untuk dataset dan training, inference lokal | Tanpa credit inference, bisa offline | Diusulkan |
| D04 | 2026-12-01 | RF-DETR + ViT/ResNet, bukan YOLO | [[Lisensi Model]] | Diusulkan |
| D05 | 2026-12-01 | OCR ditunda sampai ada bukti perlu | [[Strategi Model]] | Diusulkan |
| D06 | 2026-12-01 | Status NEED_REVIEW dan ERROR, tidak pernah hijau saat ragu | [[Logika Verifikasi]] | Diusulkan |
| D07 | 2026-12-01 | Backend Go Fiber, web Svelte, PostgreSQL | Stack DIVINE | Diusulkan |
| D08 | 2026-12-01 | Fitur tambah foto dan latih ulang di app **masuk scope pilot** | [[Fitur Training di App]] | Disetujui |
| D09 | 2026-12-01 | Training classifier di PC lokal (melengkapi D03) | Tanpa credit, bisa offline | Diusulkan |
| D10 | 2026-12-01 | Halaman Produk & Training tanpa PIN admin. PIN supervisor untuk override tetap | Permintaan user, lebih praktis. Risiko R15 | Disetujui |
| D11 | 2026-12-01 | Nama admin juga dihapus, aktivasi model dan sesi foto dicatat sebagai "admin" | Permintaan user. Tidak bisa ditelusuri per orang | Disetujui |
| D12 | 2026-12-01 | API key Roboflow disimpan di database, diisi lewat aplikasi, bukan `.env` | Permintaan user | Disetujui |
| D13 | 2026-12-01 | Uji model lewat upload foto (satu model object detection), hasil upload tidak memverifikasi order | Cara tercepat menguji model sebelum ada kamera | Diusulkan |
| D14 | 2026-12-01 | Foto diambil dari HP lewat server upload terpisah di jaringan lokal, mati secara default | Permintaan user. Aplikasi utama tetap tidak dibuka ke jaringan | Disetujui |
| D15 | 2026-12-02 | Foto training diupload ke Roboflow dari aplikasi, dipicu manual dengan konfirmasi privasi. Foto uji tidak dikirim | Permintaan user | Disetujui |
| D16 | 2026-12-02 | Batas tumpang-tindih antar kotak di jalur foto Roboflow dinaikkan dari 15% ke 40% (`ROBOFLOW_MAX_IOU`) | Uji 20 foto: kotak tegak dua lem miring tumpang tindih 22–37% tanpa bersentuhan. Roboflow sudah membuang kotak ganda di atas 50%. Hasil: foto benar yang diminta cek turun dari 7 ke 2, salah SESUAI tetap 0 | Disetujui |

Ubah status menjadi **Disetujui** atau **Ditolak** setelah dibahas.
