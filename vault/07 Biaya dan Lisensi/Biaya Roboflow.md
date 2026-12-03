---
type: cost
status: checked
checked: 2026-12-01
tags: [ptbji, biaya]
---

# Biaya Roboflow

Dicek 1 Desember 2026. Cek ulang sebelum masuk proposal.

## Paket
| Paket | Harga | Credit |
|---|---|---|
| Free | $0 | 10 per bulan |
| Core | mulai $39/bulan | 20 per bulan |
| Enterprise | custom | custom |

Credit tambahan: prepaid mulai $4, on-demand $6. Credit bawaan tidak diakumulasi.

## Tarif cloud inference (per 1.000 gambar, 250 ribu pertama)
| Model | Credit |
|---|---:|
| RF-DETR Nano | 0,125 |
| RF-DETR Small - Large | 0,1875 |
| Classification ViT / ResNet | 0,0625 |

Inference di hardware sendiri **tidak memakai credit**.

## Simulasi pilot jika inference di cloud
Asumsi: 100 order/hari, 26 hari, 21 item per order, 3 frame, tiap crop dihitung 1 inference, tanpa VERIFY ulang.

| Pipeline | Gambar per bulan | Credit | Muat di Free? |
|---|---:|---:|---|
| A: detector 10 class | 7.800 | 0,98 | Ya |
| B: classifier semua frame | 7.800 + 163.800 | 11,2 | **Tidak** |
| B: classifier 1 frame terbaik | 7.800 + 54.600 | 4,4 | Ya |

Koreksi atas perkiraan awal "pilot masuk Free": pada pipeline dua tahap, tiap crop kemasan menambah inference. Training juga memakai kuota credit yang sama.

Dengan inference lokal, ketiga baris di atas menjadi 0 credit.

## Biaya yang harus dihitung untuk proposal
| Komponen | Estimasi | Catatan |
|---|---|---|
| Hardware per station | | [[Hardware dan Kamera]] |
| Development pilot | | [[Roadmap]] |
| Credit training | | |
| Lisensi model | | [[Lisensi Model]] |
| Maintenance bulanan | | retraining, support |
| Tambah SKU | | per SKU atau per batch |

## Sumber
- https://roboflow.com/pricing
- https://roboflow.com/credits
- https://docs.roboflow.com/deployment/roboflow-cloud/serverless-api/model-pricing
