<script>
  let { frames = [], minConfidence = 0.9 } = $props()
  let index = $state(0)
  const frame = $derived(frames[Math.min(index, frames.length - 1)])
  const doubtful = (d) => d.sku === 'unknown' || d.cls_conf < minConfidence || d.clipped
  // Line and text sizes follow the photo's resolution.
  const unit = $derived(frame ? frame.width / 1280 : 1)
</script>

{#if frame}
  <div class="row" style="margin-bottom: 8px">
    {#each frames as f, i (f.image_path)}
      <button class={i === index ? '' : 'secondary'} onclick={() => (index = i)}>
        Foto {i + 1}{f.quality_ok ? '' : ' (ditolak)'}
      </button>
    {/each}
  </div>
  {#if frame.quality_note}<p class="error">{frame.quality_note}</p>{/if}
  <svg viewBox="0 0 {frame.width} {frame.height}" style="width: 100%; display: block; border-radius: 8px" role="img" aria-label="Foto meja packing dengan hasil deteksi">
    <image href="/files/{frame.image_path}" width={frame.width} height={frame.height} />
    {#each frame.detections as d, i (i)}
      {@const [x1, y1, x2, y2] = d.box}
      <rect x={x1} y={y1} width={x2 - x1} height={y2 - y1} fill="none" stroke={doubtful(d) ? '#ffb000' : '#35e06f'} stroke-width={4 * unit} stroke-dasharray={doubtful(d) ? `${10 * unit} ${6 * unit}` : undefined} />
      <rect x={x1} y={y2 - 26 * unit} width={x2 - x1} height={26 * unit} fill="#000" opacity="0.75" />
      <text x={x1 + 5 * unit} y={y2 - 8 * unit} font-size={15 * unit} fill="#fff">{d.sku} {Math.round(d.cls_conf * 100)}%</text>
    {/each}
  </svg>
{:else}
  <p class="muted">Tidak ada foto.</p>
{/if}
