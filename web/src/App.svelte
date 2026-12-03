<script>
  import { api, session } from './lib/api.svelte.js'
  import Login from './lib/Login.svelte'
  import Packing from './pages/Packing.svelte'
  import Orders from './pages/Orders.svelte'
  import History from './pages/History.svelte'
  import Products from './pages/Products.svelte'
  import Photos from './pages/Photos.svelte'

  const pages = {
    packing: { title: 'Packing', component: Packing },
    orders: { title: 'Order', component: Orders },
    history: { title: 'Riwayat', component: History },
    products: { title: 'Produk & Training', component: Products },
    photos: { title: 'Foto', component: Photos },
  }
  const fromHash = () => (location.hash.slice(1) in pages ? location.hash.slice(1) : 'packing')

  let current = $state(fromHash())
  let health = $state(null)
  const Page = $derived(pages[current].component)
  const problems = $derived(
    health === null
      ? []
      : [!health.database && 'database'].filter(Boolean),
  )

  async function checkHealth() {
    try {
      health = await api('/health')
    } catch {
      health = { database: false }
    }
  }

  async function checkSession() {
    try {
      const s = await api('/session')
      session.required = s.required
      session.authenticated = s.authenticated
    } catch {
      // The server is down: the health banner says so.
    }
    session.checked = true
  }

  async function logout() {
    await api('/logout', { method: 'POST' }).catch(() => {})
    session.authenticated = false
  }

  $effect(() => {
    checkSession()
  })
  $effect(() => {
    if (!session.authenticated) return
    checkHealth()
    const timer = setInterval(checkHealth, 5000)
    return () => clearInterval(timer)
  })
</script>

<svelte:window onhashchange={() => (current = fromHash())} />

{#if !session.checked}
  <p class="muted" style="padding: 20px">Memuat…</p>
{:else if !session.authenticated}
  <Login />
{:else}
  <header>
    <strong>PTBJI Packing Verification</strong>
    <nav>
      {#each Object.entries(pages) as [key, page] (key)}
        <a href="#{key}" class:active={current === key} aria-current={current === key ? 'page' : undefined}>{page.title}</a>
      {/each}
    </nav>
    {#if session.required}<button class="secondary" style="margin-left: auto" onclick={logout}>Keluar</button>{/if}
  </header>

  {#if problems.length}
    <div class="banner bad" role="alert">Gangguan: {problems.join(', ')} tidak tersedia.</div>
  {/if}

  <main>
    <Page />
  </main>
{/if}
