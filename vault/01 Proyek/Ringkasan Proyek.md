---
type: overview
status: draft
tags: [ptbji, proyek]
---

# Ringkasan Proyek

## Masalah
Tukang packing bisa menukar jumlah antar barang. Contoh:

| SKU | Order | Aktual | Status |
|---|---:|---:|---|
| A | 10 | 11 | Lebih 1 |
| B | 11 | 10 | Kurang 1 |
| **Total** | **21** | **21** | **Mismatch** |

Totalnya sama, jadi hitung total atau timbang total (jika berat per kemasan sama) tidak akan menangkap kesalahan ini. Sistem **harus mengenali SKU per kemasan**.

## Posisi produk
**AI Order-to-Packing Verification System**, bukan proyek pemasangan CCTV.

Value proposition:
> Mengurangi human error saat packing, memastikan jenis dan jumlah barang sesuai order, dan mencegah salah kirim sebelum barang keluar gudang.

## Alur kerja operator
1. Operator memilih atau scan nomor order
2. Barang disusun berjajar di area verifikasi
3. Operator menekan **VERIFY**
4. Sistem mengambil 3 foto dan menghitung per SKU
5. Lampu dan monitor menampilkan hasil
6. Barang masuk kardus hanya jika hasilnya MATCH, atau sudah diverifikasi manual

## Potensi replikasi
Distributor, gudang FMCG, food manufacturing, fulfillment center, wholesale lain.

## Terkait
[[Scope Pilot]] · [[Arsitektur Sistem]] · [[Roadmap]]
