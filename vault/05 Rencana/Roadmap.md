---
type: roadmap
status: draft
tags: [ptbji, rencana]
---

# Roadmap Pilot

| Fase | Isi | Estimasi (hari kerja) | Gate keluar |
|---|---|---:|---|
| [[Fase 0 - Discovery]] | Survei, uji foto, keputusan lanjut | 3-5 | SKU bisa dibedakan dari foto |
| [[Fase 1 - Dataset]] | Foto dan labeling | 3-5 | Dataset v1 siap |
| [[Fase 2 - Training]] | Eksperimen model | 3-5 | Pipeline terpilih |
| [[Fase 3 - Backend]] | API dan verification engine | 3-5 | Test logika lulus |
| [[Fase 4 - Dashboard dan Hardware]] | UI dan perangkat | 3-5 | Alur end-to-end jalan |
| [[Fase 6 - Training di App]] | Tambah produk dan latih ulang | 5-8 | Gerbang aktivasi jalan |
| [[Fase 5 - UAT]] | Uji lapangan dan tuning | 3-5 | [[Acceptance Test]] |
| **Total** | berurutan | **23-38** | |

Estimasi perencanaan, bukan komitmen delivery.

```mermaid
flowchart LR
    F0[F0 Discovery] --> G{Lanjut?}
    G -->|ya| F1[F1 Dataset] --> F2[F2 Training] --> F6[F6 Training di App]
    G -->|ya| F3[F3 Backend] --> F4[F4 Dashboard + HW] --> F6
    F6 --> F5[F5 UAT]
    G -->|tidak| X[Ubah desain: barcode / kamera]
```

Fase 3 dan 4 bisa paralel dengan Fase 1 dan 2 memakai vision service tiruan, sehingga durasi kalender lebih pendek jika ada dua orang.

## Peran
| Peran | PIC |
|---|---|
| Project lead DIVINE | |
| AI / vision | |
| Backend dan frontend | |
| Hardware | |
| PIC PT BJI | |
| Operator uji | |
