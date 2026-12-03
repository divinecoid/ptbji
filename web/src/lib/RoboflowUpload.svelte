<script>
  // Sends the training photos to a Roboflow project. Test photos stay here.
  import { onMount } from 'svelte'
  import { api } from './api.svelte.js'

  let connection = $state(null)
  let info = $state(null)
  let project = $state('')
  let confirmed = $state(false)
  let error = $state('')
  let busy = $state(false)

  const slug = (p) => p.id.split('/').pop()
  const chosen = $derived(connection?.projects.find((p) => slug(p) === project))
  const job = $derived(info?.job)

  async function refresh() {
    try {
      info = await api(`/roboflow/upload?project=${encodeURIComponent(project)}`)
    } catch (e) {
      error = e.message
    }
  }

  async function connect() {
    error = ''
    try {
      ;[connection, info] = await Promise.all([api('/roboflow/status'), api('/roboflow/upload')])
      // Keep the last choice; with a single project there is nothing to choose.
      if (connection.projects.some((p) => slug(p) === info.project)) project = info.project
      else if (connection.projects.length === 1) project = slug(connection.projects[0])
      await refresh()
    } catch (e) {
      error = e.message
    }
  }

  onMount(() => {
    connect()
    const timer = setInterval(refresh, 2000)
    return () => clearInterval(timer)
  })

  async function act(path, body) {
    busy = true
    error = ''
    try {
      info = await api(path, { method: 'POST', body })
    } catch (e) {
      error = e.message
    } finally {
      busy = false
    }
  }
</script>

<section class="card">
  <h2>Upload foto training ke Roboflow</h2>
  {#if connection && !connection.configured}
    <p class="muted">API key belum diisi. Buka <a href="#products">Produk & Training</a>, kartu Koneksi Roboflow.</p>
  {:else if connection && !connection.connected}
    <p class="error">{connection.error}</p>
    <button class="secondary" onclick={connect}>Coba lagi</button>
  {:else if connection && !connection.projects.length}
    <p class="muted">Belum ada project. Buat dulu di app.roboflow.com (tipe Object Detection, Private), lalu muat ulang.</p>
    <button class="secondary" onclick={connect}>Muat ulang</button>
  {:else if connection}
    <div class="row">
      <label>Project di workspace {connection.workspace}
        <select bind:value={project} onchange={() => { confirmed = false; refresh() }} disabled={job?.running}>
          <option value="" disabled>Pilih</option>
          {#each connection.projects as p (p.id)}<option value={slug(p)}>{p.name || slug(p)} ({p.type})</option>{/each}
        </select>
      </label>
      <button class="secondary" onclick={connect}>Muat ulang</button>
    </div>
    {#if chosen && chosen.type && chosen.type !== 'object-detection'}
      <p class="error">Project ini bukan Object Detection. Hitungan per produk membutuhkan tipe Object Detection.</p>
    {/if}
    {#if project && info}
      <p>Belum diupload: <strong>{info.pending}</strong> foto · Sudah diupload: {info.sent} foto</p>
    {/if}
    {#if job?.running}
      <p role="status">Mengunggah ke {job.project}: {job.done + job.failed} / {job.total}</p>
      <progress max={job.total} value={job.done + job.failed} style="width: 100%"></progress>
      <button class="secondary" onclick={() => act('/roboflow/upload/stop')} disabled={busy}>Hentikan</button>
    {:else if project && info?.pending}
      <label style="display: flex; gap: 8px; align-items: start; margin-bottom: 10px; color: var(--text)">
        <input type="checkbox" bind:checked={confirmed} />
        <span>Project ini Private, lisensi data sudah saya matikan, dan saya berhak mengirim foto ini ke Roboflow.</span>
      </label>
      <button onclick={() => act('/roboflow/upload', { project, confirmed })} disabled={busy || !confirmed}>
        Upload {info.pending} foto ke Roboflow
      </button>
    {/if}
    {#if job && !job.running && job.total}
      <p class={job.failed ? 'error' : 'ok'}>
        Upload terakhir ke {job.project}: {job.done} berhasil{job.duplicate ? ` (${job.duplicate} sudah ada di Roboflow)` : ''},
        {job.failed} gagal, dari {job.total}.
      </p>
    {/if}
    {#if job?.error}<p class="error" role="alert">{job.error}</p>{/if}
    {#if info?.sent}
      <p>Langkah berikutnya di <a href="https://app.roboflow.com" target="_blank" rel="noopener">app.roboflow.com</a>:
        labeling (kotaki tiap barang) → training → salin Model ID ke aplikasi.</p>
    {/if}
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <p class="muted">Hanya folder foto/training yang dikirim, dibagi sekitar 70% train, 20% valid, 10% test. Foto uji tidak pernah diupload.</p>
</section>
