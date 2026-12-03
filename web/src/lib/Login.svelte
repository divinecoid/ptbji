<script>
  import { api, session } from './api.svelte.js'

  let user = $state('')
  let password = $state('')
  let error = $state('')
  let busy = $state(false)

  async function submit(event) {
    event.preventDefault()
    busy = true
    error = ''
    try {
      await api('/login', { method: 'POST', body: { user, password } })
      password = ''
      session.authenticated = true
      // The phone camera page sends people here when they are not logged in.
      if (new URLSearchParams(location.search).get('next') === '/hp') location.assign('/hp')
    } catch (e) {
      error = e.message
    } finally {
      busy = false
    }
  }
</script>

<main style="max-width: 380px; margin-top: 12vh">
  <form class="card" onsubmit={submit}>
    <h2>Masuk</h2>
    <p class="muted">PTBJI Packing Verification</p>
    <label>Nama <input bind:value={user} autocomplete="username" required /></label>
    <label style="margin-top: 10px">Password <input type="password" bind:value={password} autocomplete="current-password" required /></label>
    <button style="margin-top: 14px; width: 100%" disabled={busy}>{busy ? 'Memeriksa…' : 'Masuk'}</button>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
  </form>
</main>
