---
type: phase
phase: 3
status: in-progress
estimate_days: 3-5
tags: [ptbji, rencana, fase]
---

# Fase 3 - Backend

## Tugas
- [x] Setup Go Fiber dan migrasi [[Database]]
- [ ] CRUD SKU dan order, import CSV — baru tambah dan lihat, belum ubah atau hapus
- [x] Vision service tiruan sesuai [[Kontrak API]]
- [x] Verification engine sebagai fungsi murni ([[Logika Verifikasi]])
- [x] Unit test tiap aturan status
- [x] Penanganan timeout dan error
- [x] Override dengan login supervisor — memakai PIN bersama, belum akun per orang
- [x] Health check
- [ ] WebSocket status — tidak dipakai, hasil langsung dari request VERIFY

## Kasus test wajib
- [x] Order A10 B11, aktual A11 B10 → MISMATCH
- [x] Sesuai persis → MATCH
- [x] SKU asing di meja → tidak boleh MATCH
- [x] Satu confidence rendah → NEED_REVIEW
- [x] Hitungan antar frame beda → NEED_REVIEW
- [x] Nol deteksi → tidak boleh MATCH
- [x] Vision service mati → ERROR
- [x] Tombol ditekan dua kali → satu verifikasi
