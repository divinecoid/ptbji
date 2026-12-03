---
type: test-sheet
status: todo
tags: [ptbji, pengujian, roboflow]
---

# Lembar Uji Foto

20 foto yang **tidak diupload** ke Roboflow. Urutan jumlah: **botol / rol / lem**.

Otomatis: setelah 20 foto ada di `foto/uji`, jalankan `python3 deploy/uji_foto.py`. Hasilnya masuk ke catatan **Hasil Uji Foto**.

Manual: halaman **Packing** → buka order → **Hitung dari foto** → catat hasilnya.

Order UJI sudah dibuat di aplikasi dari `foto/order-uji.csv`. Hasil yang benar adalah **SESUAI** untuk semua foto, kecuali nomor 19 (meja kosong).

| No | File | Order | Jumlah asli | Terhitung | Status | Catatan |
|---:|---|---|---|---|---|---|
| 01 | `uji-01.jpg` | UJI-01 | 1 / 1 / 1 | | | |
| 02 | `uji-02.jpg` | UJI-02 | 2 / 3 / 3 | | | |
| 03 | `uji-03.jpg` | UJI-03 | 1 / 3 / 2 | | | |
| 04 | `uji-04.jpg` | UJI-04 | 1 / 2 / 3 | | | |
| 05 | `uji-05.jpg` | UJI-05 | 2 / 1 / 3 | | | |
| 06 | `uji-06.jpg` | UJI-06 | 2 / 0 / 0 | | | |
| 07 | `uji-07.jpg` | UJI-07 | 0 / 3 / 0 | | | |
| 08 | `uji-08.jpg` | UJI-08 | 0 / 0 / 3 | | | |
| 09 | `uji-09.jpg` | UJI-09 | 2 / 2 / 0 | | | |
| 10 | `uji-10.jpg` | UJI-10 | 2 / 0 / 2 | | | |
| 11 | `uji-11.jpg` | UJI-11 | 0 / 2 / 2 | | | |
| 12 | `uji-12.jpg` | UJI-12 | 1 / 0 / 3 | | | |
| 13 | `uji-13.jpg` | UJI-13 | 2 / 1 / 0 | | | |
| 14 | `uji-14.jpg` | UJI-14 | 0 / 1 / 3 | | | |
| 15 | `uji-15.jpg` | UJI-15 | 2 / 3 / 1 | | | |
| 16 | `uji-16.jpg` | UJI-16 | 2 / 1 / 2 | | | |
| 17 | `uji-17.jpg` | UJI-17 | 1 / 3 / 1 | | | |
| 18 | `uji-18.jpg` | UJI-18 | 1 / 1 / 0 | | | |
| 19 | `uji-19.jpg` | UJI-01 (harus TIDAK SESUAI) | 0 / 0 / 0 | | | |
| 20 | `uji-20.jpg` | UJI-20 | 2 / 3 / 2 | | | |

## Uji salah packing
Pakai foto yang sama dengan order yang salah. Semua **tidak boleh SESUAI**.

| Foto | Order | Alasan salah | Status |
|---|---|---|---|
| `uji-03.jpg` (1/3/2) | UJI-04 (1/2/3) | rol dan lem tertukar | |
| `uji-02.jpg` (2/3/3) | UJI-20 (2/3/2) | lem lebih 1 | |
| `uji-18.jpg` (1/1/0) | UJI-01 (1/1/1) | lem kurang 1 | |

## Ringkasan
| Ukuran | Hasil |
|---|---|
| Foto dengan hitungan tepat | /20 |
| Salah tetapi SESUAI (paling berbahaya) | |
| PERLU CEK | |

Angka dari 20 foto hanya gambaran awal, bukan bukti akurasi ([[Acceptance Test]]).
