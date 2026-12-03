<script>
  import { onMount } from 'svelte'
  import { api, when } from '../lib/api.svelte.js'
  import QrCode from '../lib/QrCode.svelte'
  import RoboflowUpload from '../lib/RoboflowUpload.svelte'

  let upload = $state(null)
  let photos = $state(null)
  let folder = $state('training')
  let confirming = $state('') // photo waiting for a second click
  let error = $state('')
  let busy = $state(false)

  const list = $derived(photos ? photos[folder] : [])
  const filled = $derived(photos?.slots.filter((s) => s.file).length ?? 0)

  async function load() {
    try {
      ;[upload, photos] = await Promise.all([api('/upload'), api('/photos')])
      error = ''
    } catch (e) {
      error = e.message
    }
  }

  // Keeps showing photos as they arrive from the phone.
  onMount(() => {
    load()
    const timer = setInterval(load, 3000)
    return () => clearInterval(timer)
  })

  async function toggle(enabled) {
    busy = true
    try {
      upload = await api('/upload', { method: 'POST', body: { enabled } })
      error = ''
    } catch (e) {
      error = e.message
    } finally {
      busy = false
    }
  }

  async function remove(name) {
    if (confirming !== name) {
      confirming = name
      return
    }
    confirming = ''
    try {
      await api(`/photos/${folder}/${encodeURIComponent(name)}`, { method: 'DELETE' })
      await load()
    } catch (e) {
      error = e.message
    }
  }
</script>

{#if error}<p class="error" role="alert">{error}</p>{/if}

<section class="card">
  <h2>Upload dari HP</h2>
  {#if upload && !upload.available}
    <p>Buka kamera HP, arahkan ke kode QR ini, lalu ketuk tautan yang muncul. Masuk dengan akun yang sama.</p>
    <figure>
      <QrCode text={`${location.origin}/hp`} />
      <figcaption class="address">{location.origin}/hp</figcaption>
    </figure>
    <p class="muted">Foto langsung masuk ke server ini lewat koneksi aman. Tidak perlu satu Wi-Fi dengan komputer.</p>
  {:else if upload?.enabled}
    <p>1. Sambungkan HP ke <strong>Wi-Fi yang sama</strong> dengan komputer ini.</p>
    <p>2. Buka kamera HP, arahkan ke kode QR ini, lalu ketuk tautan yang muncul.</p>
    {#if upload.urls.length > 1}<p class="muted">Ada beberapa jaringan. Kalau satu tidak bisa dibuka, coba yang lain.</p>{/if}
    <div class="row" style="align-items: start; gap: 24px">
      {#each upload.urls as url (url)}
        <figure>
          <QrCode text={url} />
          <figcaption class="address">{url}</figcaption>
        </figure>
      {/each}
    </div>
    <p class="muted">Kalau tidak bisa di-scan, ketik alamatnya di browser HP.</p>
    <p class="muted">
      Mati otomatis pada {when(upload.expires_at)}. Siapa pun di jaringan yang sama dan tahu alamat ini bisa mengirim foto,
      jadi matikan setelah selesai. Kalau macOS bertanya soal koneksi masuk, pilih Allow.
    </p>
    <button class="secondary" onclick={() => toggle(false)} disabled={busy}>Matikan upload HP</button>
  {:else}
    <p class="muted">Mati. Saat dinyalakan, komputer ini menerima foto dari jaringan lokal lewat alamat khusus. Bagian lain aplikasi tetap hanya bisa dibuka di komputer ini.</p>
    {#if upload?.notice}<p class="error">Upload HP {upload.notice}.</p>{/if}
    <button onclick={() => toggle(true)} disabled={busy || !upload}>Nyalakan upload HP</button>
  {/if}
</section>

<RoboflowUpload />

{#if photos}
  <section class="card">
    <h2>Yang harus difoto</h2>
    <div class="row" style="margin-bottom: 12px">
      <button class={folder === 'training' ? '' : 'secondary'} onclick={() => (folder = 'training')}>
        Training {photos.training.length} / {photos.training_target}
      </button>
      <button class={folder === 'uji' ? '' : 'secondary'} onclick={() => (folder = 'uji')}>Uji {filled} / {photos.slots.length}</button>
    </div>
    {#if folder === 'training'}
      {#if photos.next}
        {@const shot = photos.next}
        <p><strong>Foto ke-{shot.n} dari {shot.total}</strong> · {shot.series}</p>
        <ul class="shot">
          {#each shot.items as item (item.name)}<li>{item.qty} × {item.name}</li>{:else}<li>Tanpa produk</li>{/each}
        </ul>
        {#if shot.leave.length && shot.items.length}<p class="error">Jangan masukkan: {shot.leave.join(', ')}</p>{/if}
        <p class="tip">{shot.tip}</p>
      {:else if photos.training.length >= photos.training_target}
        <p class="ok">Target foto training tercapai.</p>
      {:else}
        <p class="muted">Belum ada order UJI di aplikasi, jadi susunan tiap foto tidak bisa ditampilkan.</p>
      {/if}
    {:else}
      <p class="muted">Ambil di waktu berbeda dari foto training, dan jangan diupload ke Roboflow.</p>
      <div class="table-wrap">
        <table>
          <thead><tr><th class="num">No</th><th>Susunan</th><th>Status</th></tr></thead>
          <tbody>
            {#each photos.slots as slot (slot.n)}
              <tr>
                <td class="num">{slot.n}</td>
                <td>{slot.known ? slot.items.map((i) => `${i.qty} × ${i.name}`).join(', ') || 'Tanpa produk (meja kosong)' : 'Lihat Lembar Uji'}</td>
                <td><span class="pill {slot.file ? 'good' : 'idle'}">{slot.file ? 'SUDAH' : 'BELUM'}</span></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
    <details>
      <summary>Aturan memotret</summary>
      <ul>
        <li>Dari atas, tegak lurus, HP tegak (portrait), tinggi kamera selalu sama</li>
        <li>Beri jarak antar barang; semua utuh dan tidak menyentuh tepi foto</li>
        <li>Label menghadap atas, tanpa flash, tanpa bayangan HP atau badan</li>
        <li>Tidak ada kabel, kartu nama, atau barang lain (kecuali diminta)</li>
      </ul>
    </details>
    <p class="muted">File ada di folder <code>foto/{folder}</code>. Foto yang dihapus dipindahkan ke <code>foto/dihapus</code>.</p>
    <div class="crops">
      {#each list as photo (photo.name)}
        <div class="crop">
          <a href="/files/foto/{folder}/{encodeURIComponent(photo.name)}" target="_blank" rel="noopener">
            <img src="/files/foto/{folder}/{encodeURIComponent(photo.name)}?v={Date.parse(photo.modified)}" alt={photo.name} loading="lazy" />
          </a>
          <div class="muted">{photo.name}</div>
          <button class="secondary" onclick={() => remove(photo.name)}>{confirming === photo.name ? 'Klik lagi' : 'Hapus'}</button>
        </div>
      {:else}
        <p class="muted">Belum ada foto.</p>
      {/each}
    </div>
  </section>
{/if}
