<script>
  import { api, STATUS, REASONS, when } from '../lib/api.svelte.js'
  import Result from '../lib/Result.svelte'

  let status = $state('')
  let date = $state('')
  let list = $state([])
  let selected = $state(null)
  let names = $state({})
  let error = $state('')

  async function load() {
    const query = new URLSearchParams({ status, date })
    try {
      list = await api(`/verifications?${query}`)
      error = ''
    } catch (e) {
      error = e.message
    }
  }
  $effect(() => { load() })
  $effect(() => {
    api('/skus').then((s) => (names = Object.fromEntries(s.map((x) => [x.code, x.name])))).catch(() => {})
  })

  async function open(id) {
    try {
      selected = await api(`/verifications/${id}`)
    } catch (e) {
      error = e.message
    }
  }
</script>

<section class="card">
  <div class="row">
    <label>Status
      <select bind:value={status}>
        <option value="">Semua</option>
        {#each ['MATCH', 'MISMATCH', 'NEED_REVIEW', 'ERROR'] as s (s)}<option value={s}>{STATUS[s].label}</option>{/each}
      </select>
    </label>
    <label>Tanggal <input type="date" bind:value={date} /></label>
    <button class="secondary" onclick={load}>Muat ulang</button>
  </div>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

{#if selected}
  <div><button class="secondary" onclick={() => (selected = null)}>Tutup detail</button></div>
  <Result result={selected} {names} onchange={(r) => { selected = r; load() }} />
{/if}

<section class="card">
  <h2>Riwayat verifikasi</h2>
  <div class="table-wrap">
    <table>
      <thead><tr><th>#</th><th>Waktu</th><th>Order</th><th>Status</th><th>Keterangan</th><th>Override</th><th></th></tr></thead>
      <tbody>
        {#each list as v (v.id)}
          <tr>
            <td>{v.id}</td>
            <td>{when(v.created_at)}</td>
            <td>{v.order_no}</td>
            <td><span class="pill {STATUS[v.status].tone}">{STATUS[v.status].label}</span></td>
            <td>{REASONS[v.reason] ?? v.reason ?? ''}</td>
            <td>{v.override_by ?? ''}</td>
            <td><button class="secondary" onclick={() => open(v.id)}>Detail</button></td>
          </tr>
        {:else}
          <tr><td colspan="7" class="muted">Belum ada verifikasi.</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
</section>
