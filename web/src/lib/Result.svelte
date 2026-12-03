<script>
  import { api, STATUS, REASONS, when } from './api.svelte.js'
  import Frames from './Frames.svelte'

  let { result, names = {}, onchange } = $props()

  const info = $derived(STATUS[result.status])
  const differences = $derived(
    (result.items ?? [])
      .filter((i) => i.diff !== 0)
      .map((i) => `${i.sku} ${i.diff > 0 ? 'kelebihan' : 'kurang'} ${Math.abs(i.diff)}`),
  )
  const counted = $derived((result.items ?? []).filter((i) => i.detected > 0))
  const unmatched = $derived(Object.keys(names).length ? counted.filter((i) => !(i.sku in names)).map((i) => i.sku) : [])
  const canOverride = $derived(!result.override_by && !['MATCH', 'PENDING'].includes(result.status))

  let form = $state({ supervisor: '', reason: 'salah_deteksi', note: '', pin: '' })
  let error = $state('')
  let busy = $state(false)

  async function override(event) {
    event.preventDefault()
    busy = true
    error = ''
    try {
      const { pin, ...body } = form
      const updated = await api(`/verifications/${result.id}/override`, { method: 'POST', body, headers: { 'X-Supervisor-PIN': pin } })
      form.pin = ''
      onchange?.(updated)
    } catch (e) {
      error = e.message
    } finally {
      busy = false
    }
  }
</script>

<div class="status {info.tone}" role="alert">
  <span class="icon" aria-hidden="true">{info.icon}</span>
  <div>
    <h1>{info.label}</h1>
    <p>{REASONS[result.reason] ?? result.reason}</p>
    {#if result.status === 'MISMATCH'}<p><strong>{differences.join(', ')}</strong></p>{/if}
    <p>{info.action}</p>
  </div>
</div>

{#if result.override_by}
  <div class="card">
    <strong>Disetujui manual oleh {result.override_by}</strong>
    <p class="muted">Alasan: {result.override_reason.replace('_', ' ')}{result.override_note ? ` (${result.override_note})` : ''}. Status asli AI tetap tersimpan.</p>
  </div>
{/if}

<div class="columns">
  <section class="card">
    <h2>Order {result.order_no}</h2>
    {#if result.status !== 'ERROR'}
      <p>
        <strong>Terhitung di foto:</strong>
        {counted.length ? counted.map((i) => `${names[i.sku] ?? i.sku} ${i.detected} pcs`).join(', ') : 'tidak ada produk terdeteksi'}
      </p>
    {/if}
    {#if unmatched.length}
      <p class="error">Nama class dari model tidak cocok dengan kode SKU mana pun: {unmatched.join(', ')}</p>
    {/if}
    <div class="table-wrap">
      <table>
        <thead><tr><th>SKU</th><th>Produk</th><th class="num">Order</th><th class="num">Terdeteksi</th><th class="num">Selisih</th></tr></thead>
        <tbody>
          {#each result.items ?? [] as item (item.sku)}
            <tr class:diff={result.status !== 'ERROR' && item.diff !== 0}>
              <td>{item.sku}</td>
              <td>{names[item.sku] ?? ''}</td>
              <td class="num">{item.expected}</td>
              <td class="num">{result.status === 'ERROR' ? '-' : item.detected}</td>
              <td class="num">{result.status === 'ERROR' ? '-' : item.diff > 0 ? `+${item.diff}` : item.diff}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="muted">#{result.id} · {when(result.created_at)} · {result.duration_ms ?? '-'} ms · model {result.classifier_ver ?? '-'}</p>

    {#if canOverride}
      <details>
        <summary>Override supervisor</summary>
        <form class="row" style="margin-top: 10px" onsubmit={override}>
          <label>Nama <input bind:value={form.supervisor} required /></label>
          <label>Alasan
            <select bind:value={form.reason}>
              <option value="salah_deteksi">Salah deteksi</option>
              <option value="salah_order">Salah order</option>
              <option value="lainnya">Lainnya</option>
            </select>
          </label>
          <label>Catatan <input bind:value={form.note} required={form.reason === 'lainnya'} /></label>
          <label>PIN supervisor <input type="password" bind:value={form.pin} required autocomplete="off" /></label>
          <button disabled={busy}>Setujui manual</button>
        </form>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
      </details>
    {/if}
  </section>

  <section class="card">
    <h2>Foto</h2>
    {#key result.id}<Frames frames={result.frames} minConfidence={result.thresholds?.cls_conf} />{/key}
  </section>
</div>
