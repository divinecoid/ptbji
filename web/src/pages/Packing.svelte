<script>
  import { api } from '../lib/api.svelte.js'
  import Result from '../lib/Result.svelte'
  import PhotoVerify from '../lib/PhotoVerify.svelte'
  import CountResult from '../lib/CountResult.svelte'

  let skus = $state([])
  let orderNo = $state('')
  let order = $state(null)
  let result = $state(null)
  let counted = $state(null) // answer of the count-only mode
  let error = $state('')
  let busy = $state(false)
  let recent = $state([])
  let request = 0 // answers for an order the operator has left are dropped

  const names = $derived(Object.fromEntries(skus.map((s) => [s.code, s.name])))

  async function loadLists() {
    try {
      ;[skus, recent] = await Promise.all([api('/skus'), api('/orders')])
    } catch (e) {
      error = e.message
    }
  }
  $effect(() => { loadLists() })

  async function open(event) {
    event?.preventDefault()
    const mine = ++request
    order = result = null
    error = ''
    if (!orderNo.trim()) return
    try {
      const found = await api(`/orders/${encodeURIComponent(orderNo.trim())}`)
      if (mine === request) order = found
    } catch (e) {
      if (mine === request) error = e.message
    }
  }

  // Short tones: one long low buzz for a mismatch, two beeps when unsure.
  function sound(status) {
    if (status === 'MATCH') return
    try {
      const audio = new AudioContext()
      const tones = status === 'MISMATCH' ? [[220, 0, 0.8]] : [[660, 0, 0.15], [660, 0.25, 0.15]]
      for (const [hz, start, length] of tones) {
        const o = audio.createOscillator()
        o.type = 'square'
        o.frequency.value = hz
        o.connect(audio.destination)
        o.start(audio.currentTime + start)
        o.stop(audio.currentTime + start + length)
      }
      setTimeout(() => audio.close(), 1500)
    } catch {
      // No audio device: the screen still shows the status.
    }
  }

  async function verifyPhoto(image) {
    if (!order || busy) return
    const mine = ++request
    const number = order.order_no
    busy = true
    result = counted = null
    error = ''
    try {
      const answer = await api(`/orders/${encodeURIComponent(number)}/verify-photo`, {
        method: 'POST',
        body: { station_id: 1, image },
      })
      if (mine !== request) return
      result = answer
      sound(answer.status)
      const refreshed = await api(`/orders/${encodeURIComponent(number)}`)
      if (mine === request) order = refreshed
    } catch (e) {
      if (mine === request) error = e.message
    } finally {
      busy = false
      loadLists()
    }
  }

  async function countOnly(image) {
    if (busy) return
    busy = true
    result = counted = null
    error = ''
    try {
      counted = await api('/count-photo', { method: 'POST', body: { image } })
    } catch (e) {
      error = e.message
    } finally {
      busy = false
    }
  }
</script>

<section class="card">
  <form class="row" onsubmit={open}>
    <label>Nomor order (ketik atau scan)
      <input bind:value={orderNo} list="orders" autocomplete="off" placeholder="BJI-00182" />
    </label>
    <datalist id="orders">
      {#each recent.filter((o) => o.status === 'open') as o (o.order_no)}<option value={o.order_no}></option>{/each}
    </datalist>
    <button class="secondary">Buka order</button>
  </form>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if order}
    <p>
      <strong>{order.order_no}</strong> ·
      <span class="pill {order.status === 'verified' ? 'good' : 'idle'}">{order.status === 'verified' ? 'TERVERIFIKASI' : 'BELUM'}</span>
      · {order.items.map((i) => `${i.sku} × ${i.qty}`).join(', ')}
    </p>
  {/if}
</section>

{#if result}
  <Result {result} {names} onchange={async (r) => { result = r; order = await api(`/orders/${encodeURIComponent(r.order_no)}`) }} />
  <p class="muted">Jika susunan barang diubah setelah ini, wajib dihitung ulang dari foto baru.</p>
{/if}

<PhotoVerify {order} {busy} onsubmit={verifyPhoto} oncount={countOnly} />

{#if counted}<CountResult result={counted} />{/if}
