<script>
  import { api } from '../lib/api.svelte.js'
  import Roboflow from '../lib/Roboflow.svelte'

  let skus = $state([])
  let product = $state({ code: '', name: '', barcode: '' })
  let message = $state('')
  let error = $state('')
  let busy = $state(false)

  async function load() {
    skus = await api('/skus')
  }

  $effect(() => {
    load().catch((e) => (error = e.message))
  })

  async function addProduct(event) {
    event.preventDefault()
    if (busy) return
    busy = true
    message = error = ''
    try {
      await api('/skus', { method: 'POST', body: product })
      message = `Produk ${product.code} ditambahkan. Pakai kode ini sebagai nama class saat labeling di Roboflow.`
      product = { code: '', name: '', barcode: '' }
      await load()
    } catch (e) {
      error = e.message
    } finally {
      busy = false
    }
  }
</script>

<section class="card">
  <h2>Produk</h2>
  <p class="muted">Kode produk harus sama persis dengan nama class di model Roboflow (tidak peka huruf besar).</p>
  <div class="table-wrap">
    <table>
      <thead><tr><th>Kode</th><th>Nama</th><th>Barcode</th></tr></thead>
      <tbody>
        {#each skus as s (s.code)}
          <tr><td>{s.code}</td><td>{s.name}</td><td>{s.barcode ?? ''}</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
  <form class="row" style="margin-top: 14px" onsubmit={addProduct}>
    <label>Kode baru <input value={product.code} oninput={(e) => (product.code = e.currentTarget.value.toUpperCase())} required pattern="[A-Z0-9_\-]+" placeholder="SKU_011" /></label>
    <label>Nama <input bind:value={product.name} required /></label>
    <label>Barcode (opsional) <input bind:value={product.barcode} /></label>
    <button disabled={busy}>Tambah produk</button>
  </form>
  {#if message}<p class="ok" role="status">{message}</p>{/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<Roboflow />
