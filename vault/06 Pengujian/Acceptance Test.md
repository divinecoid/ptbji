---
type: test
status: draft
tags: [ptbji, pengujian]
---

# Acceptance Test

> [!important] Usulan, belum disepakati
> Angka di bawah adalah target uji untuk dibahas dengan PT BJI, bukan klaim kemampuan model.

## Metrik

| Metrik | Definisi | Target usulan | Hasil |
|---|---|---|---|
| False MATCH | Order salah tetapi hijau | 0 dari minimal 300 skenario salah | |
| False MISMATCH | Order benar tetapi merah | maksimal 2% | |
| NEED_REVIEW | Porsi verifikasi diminta cek manual | maksimal 5% | |
| Akurasi per item | SKU benar per kemasan | 99,9% atau lebih | |
| Waktu hasil | Tombol sampai status | maksimal 3 detik | |
| Audit | Order ID, waktu, foto tersimpan | 100% | |

Ketiga metrik pertama harus dibaca bersama. False MATCH nol mudah dicapai kalau semua dijawab NEED_REVIEW.

## Arti "0 false MATCH"
Nol kejadian bukan berarti risikonya nol. Dengan 0 kegagalan dari N uji independen, batas atas 95% kira-kira 3/N:

| Skenario salah diuji | Batas atas false MATCH |
|---:|---:|
| 100 | sekitar 3% |
| 300 | sekitar 1% |
| 1.000 | sekitar 0,3% |
| 3.000 | sekitar 0,1% |

## Matriks skenario

| ID | Skenario | Harapan |
|---|---|---|
| T01 | Order sesuai | MATCH |
| T02 | Tukar qty, total sama (A11 B10) | MISMATCH |
| T03 | Kurang 1 | MISMATCH |
| T04 | Lebih 1 | MISMATCH |
| T05 | SKU salah menggantikan SKU benar | MISMATCH |
| T06 | SKU di luar order | MISMATCH |
| T07 | Barang asing (di luar 10 SKU) | NEED_REVIEW |
| T08 | Kemasan menumpuk | NEED_REVIEW |
| T09 | Kemasan terbalik | NEED_REVIEW |
| T10 | Tangan menutupi label | NEED_REVIEW |
| T11 | Silau kuat | NEED_REVIEW atau benar |
| T12 | Kemasan di tepi area | NEED_REVIEW |
| T13 | Order terbesar (qty maksimal) | Benar |
| T14 | Pasangan SKU paling mirip | Benar |
| T15 | Kamera mati | ERROR |

> [!danger] T08
> Kemasan yang tertutup penuh di bawah kemasan lain tidak terlihat kamera. Dari atas, sistem hanya bisa mendeteksi tumpukan yang masih terlihat. SOP satu lapis wajib.

## Tanda tangan
| Pihak | Nama | Tanggal |
|---|---|---|
| DIVINE | | |
| PT BJI | | |
