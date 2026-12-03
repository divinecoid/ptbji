<script>
  // Count products in an uploaded photo with the Roboflow model.
  import { api } from './api.svelte.js'

  let { order, busy, onsubmit, oncount } = $props()

  let config = $state(null)
  let photo = $state(null) // { name, url }
  let error = $state('')
  let input = $state()

  $effect(() => {
    api('/config').then((c) => (config = c.photo)).catch((e) => (error = e.message))
  })

  // Applies the camera's rotation and limits the size, so the boxes returned by
  // the model line up with the photo that is stored.
  async function prepare(file) {
    const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
    const scale = Math.min(1, 2048 / Math.max(bitmap.width, bitmap.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.round(bitmap.width * scale)
    canvas.height = Math.round(bitmap.height * scale)
    canvas.getContext('2d').drawImage(bitmap, 0, 0, canvas.width, canvas.height)
    bitmap.close()
    return canvas.toDataURL('image/jpeg', 0.9)
  }

  async function pick(event) {
    const file = event.currentTarget.files[0]
    photo = null
    error = ''
    if (!file) return
    try {
      photo = { name: file.name, url: await prepare(file) }
    } catch {
      error = 'Foto tidak bisa dibaca. Gunakan JPG atau PNG.'
    }
  }

  const encoded = () => photo.url.slice(photo.url.indexOf(',') + 1)

  function finish() {
    photo = null
    input.value = ''
  }
  function submit() {
    onsubmit(encoded())
    finish()
  }
  function count() {
    oncount(encoded())
    finish()
  }
</script>

<section class="card">
  <h2>Hitung barang dari foto</h2>
  {#if config && !config.ready}
    <p class="muted">Belum siap. Isi API key dan Model ID Roboflow di <a href="#products">Produk & Training</a>.</p>
  {:else if config}
    <div class="row" style="align-items: center">
      <input bind:this={input} type="file" accept="image/jpeg,image/png" onchange={pick} aria-label="Pilih foto meja packing" />
      <button onclick={count} disabled={!photo || busy}>{busy ? 'Menghitung…' : 'Hitung saja'}</button>
      <button class="secondary" onclick={submit} disabled={!order || !photo || busy}>Hitung dan cocokkan dengan order</button>
      {#if !order}<span class="muted">Mencocokkan butuh order yang dibuka.</span>{/if}
    </div>
    {#if photo}<img src={photo.url} alt="Pratinjau {photo.name}" style="max-width: 320px; width: 100%; margin-top: 10px; border-radius: 8px" />{/if}
    <p class="muted">
      Model {config.model_id}. {config.cloud ? 'Foto dikirim ke server Roboflow.' : 'Foto diproses di server lokal.'}
      Hasil dari foto upload tidak menandai order terverifikasi, karena foto bisa diambil kapan saja.
    </p>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</section>
