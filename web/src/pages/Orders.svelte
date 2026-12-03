<script>
  import { api, when } from '../lib/api.svelte.js'

  let orders = $state([])
  let skus = $state([])
  let orderNo = $state('')
  let lines = $state([{ sku: '', qty: 1 }])
  let csv = $state('')
  let message = $state('')
  let error = $state('')

  async function load() {
    try {
      ;[orders, skus] = await Promise.all([api('/orders'), api('/skus')])
    } catch (e) {
      error = e.message
    }
  }
  $effect(() => { load() })

  async function send(path, body, done) {
    message = error = ''
    try {
      const res = await api(path, { method: 'POST', body })
      done(res)
      await load()
    } catch (e) {
      error = e.message
    }
  }

  function create(event) {
    event.preventDefault()
    send('/orders', { order_no: orderNo, items: lines.map((l) => ({ sku: l.sku, qty: Number(l.qty) })) }, (res) => {
      message = `Order ${res.order_no} dibuat.`
      orderNo = ''
      lines = [{ sku: '', qty: 1 }]
    })
  }

  function importCSV() {
    send('/orders/import', { csv }, (res) => {
      message = `${res.imported.length} order diimport.`
      csv = ''
    })
  }

  async function pickFile(event) {
    const file = event.currentTarget.files[0]
    if (file) csv = await file.text()
    event.currentTarget.value = ''
  }
</script>

{#if message}<p class="ok" role="status">{message}</p>{/if}
{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="columns">
  <section class="card">
    <h2>Buat order</h2>
    <form onsubmit={create}>
      <label style="margin-bottom: 10px">Nomor order <input bind:value={orderNo} required /></label>
      {#each lines as line, i (i)}
        <div class="row" style="margin-bottom: 8px">
          <label>SKU
            <select bind:value={line.sku} required>
              <option value="" disabled>Pilih</option>
              {#each skus.filter((s) => s.active) as s (s.code)}<option value={s.code}>{s.code} · {s.name}</option>{/each}
            </select>
          </label>
          <label>Qty <input type="number" min="1" bind:value={line.qty} required style="width: 90px" /></label>
          {#if lines.length > 1}<button type="button" class="secondary" onclick={() => lines.splice(i, 1)}>Hapus</button>{/if}
        </div>
      {/each}
      <div class="row">
        <button type="button" class="secondary" onclick={() => lines.push({ sku: '', qty: 1 })}>Tambah baris</button>
        <button>Simpan order</button>
      </div>
    </form>
  </section>

  <section class="card">
    <h2>Import CSV</h2>
    <textarea bind:value={csv} aria-label="Isi CSV" placeholder={'order_no,sku_code,qty\nBJI-00183,SKU_001,4\nBJI-00183,SKU_004,2'}></textarea>
    <div class="row">
      <input type="file" accept=".csv,text/csv" onchange={pickFile} aria-label="Pilih file CSV" />
      <button onclick={importCSV} disabled={!csv.trim()}>Import</button>
    </div>
  </section>
</div>

<section class="card">
  <h2>Daftar order</h2>
  <div class="table-wrap">
    <table>
      <thead><tr><th>Order</th><th>Status</th><th class="num">SKU</th><th class="num">Total qty</th><th>Dibuat</th></tr></thead>
      <tbody>
        {#each orders as o (o.order_no)}
          <tr>
            <td>{o.order_no}</td>
            <td><span class="pill {o.status === 'verified' ? 'good' : 'idle'}">{o.status}</span></td>
            <td class="num">{o.sku_count}</td>
            <td class="num">{o.total_qty}</td>
            <td>{when(o.created_at)}</td>
          </tr>
        {:else}
          <tr><td colspan="5" class="muted">Belum ada order.</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
</section>
