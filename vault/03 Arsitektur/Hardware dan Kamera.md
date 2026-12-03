---
type: spec
status: draft
tags: [ptbji, hardware]
---

# Hardware dan Kamera

## Daftar kebutuhan

| Item | Spesifikasi awal | Harga | Vendor |
|---|---|---|---|
| Kamera | IP atau industrial, minimal 4MP, fokus dan exposure bisa dikunci | | |
| Bracket | Overhead, kaku, tidak goyang | | |
| Lampu LED | Diffused, dua sisi, mengurangi silau | | |
| PC edge | Mini PC. GPU ditentukan dari benchmark | | |
| Monitor | Dekat operator | | |
| Tombol VERIFY | USB button yang terbaca sebagai keyboard | | |
| Stack light + buzzer | 3 warna, kontrol via USB relay | | |
| Barcode scanner | USB, untuk scan nomor order dan fallback | | |
| UPS | Untuk PC dan jaringan | | |

Harga belum diisi. Minta quotation setelah survei.

## Hitung resolusi sebelum beli kamera

```
piksel_per_cm   = lebar gambar (px) / lebar area (cm)
tinggi_huruf_px = tinggi huruf (cm) x piksel_per_cm
```

Contoh untuk lebar gambar 2560 px:

| Lebar area | px/cm | Huruf 3 mm | Huruf 5 mm | Huruf 10 mm |
|---|---:|---:|---:|---:|
| 120 cm | 21 | 6 px | 11 px | 21 px |
| 80 cm | 32 | 10 px | 16 px | 32 px |
| 60 cm | 43 | 13 px | 21 px | 43 px |

Pegangan awal (asumsi, uji sendiri): OCR butuh tinggi huruf sekitar 16-20 px atau lebih. Jika pembeda SKU hanya tulisan kecil, pilihannya: area diperkecil, kamera resolusi lebih tinggi, atau dua kamera.

## Pemasangan
- [ ] Tandai batas area verifikasi di meja dengan warna polos dan matte
- [ ] Kamera tegak lurus, seluruh area masuk frame dengan sedikit margin
- [ ] Kunci fokus, exposure, white balance
- [ ] Shutter cukup cepat supaya tidak blur
- [ ] Simpan foto referensi untuk deteksi kamera bergeser
