---
type: risk
status: open
tags: [ptbji, risiko]
---

# Risiko

| ID | Risiko | Dampak | Kemungkinan | Mitigasi |
|---|---|---|---|---|
| R01 | Label terlalu mirip atau huruf terlalu kecil | Tinggi | Belum diketahui | Uji di Fase 0, perkecil area, barcode |
| R02 | Barang diubah setelah VERIFY | Tinggi | Sedang | SOP verify ulang, deteksi perubahan di area |
| R03 | Kemasan menumpuk atau tersembunyi | Tinggi | Sedang | SOP satu lapis, area ditandai |
| R04 | Silau plastik | Sedang | Tinggi | Lampu diffused, atur sudut |
| R05 | Embun atau bunga es | Sedang | Belum diketahui | Cek di survei |
| R06 | Order besar tidak muat di meja | Tinggi | Belum diketahui | Verifikasi bertahap (fitur tambahan) atau area diperluas |
| R07 | Desain label berubah | Sedang | Sedang | Klien wajib info sebelumnya, biaya retraining di kontrak |
| R08 | Operator melewati sistem | Tinggi | Sedang | Order tidak bisa selesai tanpa verifikasi, audit |
| R09 | Terlalu banyak NEED_REVIEW | Sedang | Sedang | Kalibrasi, tambah data |
| R10 | Weight model tidak bisa dijalankan lokal | Tinggi | Rendah | Uji sejak model pertama |
| R11 | Kamera bergeser | Sedang | Sedang | Bracket kaku, cek foto referensi |
| R12 | Ekspektasi akurasi 100% | Tinggi | Sedang | Sepakati [[Acceptance Test]] di awal |
| R13 | Admin memberi label SKU yang salah saat tambah foto | Tinggi | Sedang | Satu capture satu SKU, review grid, uji regresi, rollback |
| R14 | Model baru menurunkan akurasi SKU lama | Tinggi | Sedang | Gerbang aktivasi |
| R15 | Siapa pun yang bisa membuka aplikasi dapat melatih dan mengganti model, tanpa jejak siapa pelakunya | Tinggi | Sedang | Akses hanya dari PC station, tambah login sebelum dibuka ke jaringan |
| R16 | API key Roboflow tersimpan sebagai teks biasa di database, dan bisa diganti siapa pun yang membuka aplikasi | Tinggi | Sedang | Tidak pernah dikirim balik ke browser, database hanya lewat socket lokal, lindungi backup, tambah login |
| R17 | Foto lama diupload ulang supaya hasilnya sesuai | Sedang | Rendah | MATCH dari upload tidak memverifikasi order |
| R18 | Orang lain di Wi-Fi yang sama mengirim atau menyadap foto saat upload HP menyala | Sedang | Rendah | Mati secara default, kode alamat, mati otomatis, matikan setelah selesai |

## Review
Tinjau di akhir setiap fase.
