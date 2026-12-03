#!/usr/bin/env python3
"""Checks the photos in foto/training and foto/uji before upload (macOS).

    python3 deploy/cek_foto.py             # report only
    python3 deploy/cek_foto.py --konversi  # also make JPG copies of HEIC files

Original files are never changed or deleted.
"""

import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent / "foto"
TARGET = {"training": 140, "uji": 20}  # 100 first round + 40 second round
ACCEPTED = {".jpg", ".jpeg", ".png"}
# Phone originals are far larger; smaller usually means a chat app shrank them.
MIN_SHORT_SIDE = 1500


def short_side(path):
    out = subprocess.run(["sips", "-g", "pixelWidth", "-g", "pixelHeight", str(path)],
                         capture_output=True, text=True).stdout
    sizes = [int(n) for n in re.findall(r"pixel(?:Width|Height): (\d+)", out)]
    return min(sizes) if len(sizes) == 2 else None


def convert(path):
    target = path.with_suffix(".jpg")
    if target.exists():
        return
    done = subprocess.run(["sips", "-s", "format", "jpeg", str(path), "--out", str(target)], capture_output=True)
    print(f"  {'dibuat' if done.returncode == 0 else 'GAGAL membuat'}: {target.name}")


def main():
    problems = 0
    for folder, target in TARGET.items():
        directory = ROOT / folder
        files = sorted(p for p in directory.glob("*") if p.is_file() and not p.name.startswith("."))
        heic = [p for p in files if p.suffix.lower() in {".heic", ".heif"}]
        if heic and "--konversi" in sys.argv:
            for path in heic:
                convert(path)
            files = sorted(p for p in directory.glob("*") if p.is_file() and not p.name.startswith("."))
        photos = [p for p in files if p.suffix.lower() in ACCEPTED]
        print(f"\n{folder}: {len(photos)} foto JPG/PNG (target {target})")
        problems += len(photos) < target

        waiting = [p for p in heic if not p.with_suffix(".jpg").exists()]
        if waiting:
            problems += 1
            print(f"  {len(waiting)} file HEIC belum dikonversi, jalankan dengan --konversi")
        for path in files:
            if path.suffix.lower() not in ACCEPTED | {".heic", ".heif"}:
                problems += 1
                print(f"  format tidak dipakai: {path.name}")
        for path in photos:
            side = short_side(path)
            if side is None:
                problems += 1
                print(f"  tidak bisa dibaca: {path.name}")
            elif side < MIN_SHORT_SIDE:
                problems += 1
                print(f"  resolusi kecil ({side} px): {path.name}")

        if folder == "uji":
            names = {p.stem.lower() for p in photos}
            missing = [f"uji-{i:02d}" for i in range(1, 21) if f"uji-{i:02d}" not in names]
            if missing:
                problems += 1
                print(f"  belum ada: {', '.join(missing)}")

    print("\nSemua foto siap." if not problems else "\nMasih ada yang perlu dibereskan (lihat di atas).")


if __name__ == "__main__":
    main()
