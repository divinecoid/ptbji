<script>
  import { qrPath } from './qr.js'

  let { text } = $props()
  const code = $derived(qrPath(text))
</script>

<svg class="qr" viewBox="0 0 {code.size} {code.size}" shape-rendering="crispEdges" role="img" aria-label="Kode QR untuk {text}">
  <rect width={code.size} height={code.size} fill="#fff" />
  <path d={code.path} fill="#000" />
</svg>
