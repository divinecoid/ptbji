<script>
  import Frames from './Frames.svelte'

  let { result } = $props()
</script>

<section class="card">
  <h2>Hasil hitungan foto</h2>
  {#if result.counts.length}
    <p class="status good" style="padding: 12px 16px">
      <span class="icon" style="font-size: 40px">{result.total}</span>
      <span>barang terhitung di foto ini</span>
    </p>
    <div class="table-wrap">
      <table>
        <thead><tr><th>SKU</th><th>Produk</th><th class="num">Jumlah</th></tr></thead>
        <tbody>
          {#each result.counts as line (line.sku)}
            <tr><td>{line.sku}</td><td>{line.name}</td><td class="num"><strong>{line.qty}</strong></td></tr>
          {/each}
        </tbody>
      </table>
    </div>
  {:else}
    <p class="warn" style="padding: 8px 0"><strong>Tidak ada produk yang terdeteksi.</strong></p>
  {/if}
  {#each result.warnings as warning (warning)}<p class="error">⚠ {warning}</p>{/each}
  {#if result.uncertain.length}
    <p class="muted">Tidak dihitung (skor di bawah {Math.round(result.min_confidence * 100)}% atau kelas asing):
      {result.uncertain.map((u) => `${u.class} ${Math.round(u.confidence * 100)}%`).join(', ')}</p>
  {/if}
  <p class="muted">Model {result.model} · {result.duration_ms} ms · tidak tercatat di Riwayat</p>
  <Frames frames={result.frames} minConfidence={result.min_confidence} />
</section>
