<script>
  import { onMount } from 'svelte'
  import { api } from './api.svelte.js'

  let saved = $state(null) // what the server has; the key is never sent back
  let key = $state('')
  let model = $state('')
  let status = $state(null)
  let message = $state('')
  let error = $state('')
  let busy = $state(false)

  // Runs one action at a time and reports its outcome.
  async function run(action, done = '') {
    if (busy) return
    busy = true
    message = error = ''
    try {
      await action()
      message = done
    } catch (e) {
      error = e.message
    } finally {
      busy = false
    }
  }

  async function check() {
    status = await api('/roboflow/status')
  }

  async function put(body) {
    saved = await api('/roboflow/settings', { method: 'PUT', body })
    model = saved.model_id
    key = ''
    await check()
  }

  // Not an $effect: run() reads `busy`, so an effect would start over each time
  // an action finished.
  onMount(() => {
    run(async () => {
      saved = await api('/roboflow/settings')
      model = saved.model_id
      await check()
    })
  })

  function save(event) {
    event.preventDefault()
    // An empty key field keeps the stored key.
    run(() => put({ model_id: model, ...(key.trim() ? { api_key: key } : {}) }), 'Pengaturan disimpan.')
  }
</script>

<section class="card">
  <h2>Koneksi Roboflow</h2>
  <form class="row" onsubmit={save}>
    <label>Private API Key
      <input type="password" bind:value={key} autocomplete="off" style="width: 260px"
        placeholder={saved?.api_key_set ? `tersimpan ${saved.api_key_hint}` : 'belum diisi'} />
    </label>
    <label>Model ID (dari tombol Copy Model ID)
      <input bind:value={model} placeholder="workspace/model-id" autocomplete="off" style="width: 260px" />
    </label>
    <button disabled={busy}>Simpan</button>
    <button type="button" class="secondary" disabled={busy} onclick={() => run(check)}>Cek koneksi</button>
    {#if saved?.api_key_set}
      <button type="button" class="secondary" disabled={busy} onclick={() => run(() => put({ api_key: '' }), 'API key dihapus.')}>Hapus key</button>
    {/if}
  </form>
  <div class="row" style="align-items: center; margin-top: 12px">
    {#if status}
      <span class="pill {status.connected ? 'good' : status.configured ? 'bad' : 'idle'}">
        {status.connected ? 'TERHUBUNG' : status.configured ? 'GAGAL' : 'BELUM DIATUR'}
      </span>
      {#if status.connected}<span>Workspace <strong>{status.workspace}</strong></span>{/if}
    {/if}
    {#if message}<span class="ok" role="status">{message}</span>{/if}
  </div>
  {#if error || status?.error}<p class="error" role="alert">{error || status.error}</p>{/if}
  {#if status?.connected}
    {#if status.projects.length}
      <div class="table-wrap">
        <table>
          <thead><tr><th>Project</th><th>Tipe</th><th class="num">Foto</th></tr></thead>
          <tbody>
            {#each status.projects as p (p.id)}
              <tr><td>{p.id || p.name}</td><td>{p.type}</td><td class="num">{p.images}</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else if !status.error}
      <p class="muted">Belum ada project di workspace ini.</p>
    {/if}
  {/if}
  <p class="muted">
    API key disimpan di database aplikasi. Model harus bertipe Object Detection, dan nama class harus sama dengan
    kode SKU (contoh SKU_001). Training di aplikasi ini belum memakai Roboflow.
  </p>
</section>
