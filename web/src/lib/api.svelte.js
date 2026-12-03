// Whether this browser is logged in. The server says so; nothing is stored here.
export const session = $state({ checked: false, required: false, authenticated: true })

export async function api(path, { method = 'GET', body, headers = {} } = {}) {
  const options = { method, headers: { ...headers } }
  if (method !== 'GET') {
    options.headers['Content-Type'] = 'application/json'
    options.body = JSON.stringify(body ?? {})
  }
  let res
  try {
    res = await fetch('/api' + path, options)
  } catch {
    throw new Error('Server tidak bisa dihubungi')
  }
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    const error = new Error(data?.error ?? `Gagal (${res.status})`)
    error.status = res.status
    // A wrong supervisor PIN is also a 401, so only this message means "log in".
    if (res.status === 401 && data?.error === 'silakan login') session.authenticated = false
    throw error
  }
  return data
}

export const STATUS = {
  MATCH: { label: 'SESUAI', icon: '✓', tone: 'good', action: 'Lanjut masukkan ke kardus.' },
  MISMATCH: { label: 'TIDAK SESUAI', icon: '✕', tone: 'bad', action: 'Koreksi barang, lalu hitung ulang dari foto baru.' },
  NEED_REVIEW: { label: 'PERLU CEK', icon: '?', tone: 'warn', action: 'Perbaiki susunan atau cek manual.' },
  ERROR: { label: 'GANGGUAN', icon: '!', tone: 'warn', action: 'Lapor supervisor, proses manual.' },
  PENDING: { label: 'DIPROSES', icon: '…', tone: 'idle', action: '' },
}

export const REASONS = {
  ok: 'Semua SKU dan jumlah sesuai',
  qty_diff: 'Jumlah atau jenis barang berbeda dari order',
  vision_failed: 'Kamera atau vision service gagal',
  invalid_order: 'Data order tidak valid',
  sku_not_in_model: 'Ada SKU di order yang belum dilatih di model aktif',
  poor_quality: 'Kualitas foto kurang (blur, gelap, silau, atau terhalang)',
  clipped_or_overlap: 'Ada kemasan terpotong atau menumpuk',
  low_confidence: 'AI tidak yakin pada sebagian kemasan',
  frames_disagree: 'Hasil antar foto berbeda',
  interrupted: 'Proses terputus',
  save_failed: 'Hasil gagal disimpan',
  save_photo_failed: 'Foto gagal disimpan',
  roboflow_key: 'API key ditolak Roboflow',
  roboflow_model: 'Model Roboflow tidak ditemukan, cek Model ID',
  roboflow_unreachable: 'Roboflow tidak bisa dihubungi, cek koneksi internet',
  roboflow_error: 'Roboflow gagal memproses foto. Pastikan modelnya Object Detection',
}

export const when = (value) => new Date(value).toLocaleString('id-ID')
