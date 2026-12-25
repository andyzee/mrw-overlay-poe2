<script lang="ts">
  import { onMount } from 'svelte'
  import { placeTip } from './affinity'
  import { hideAffinity, loadAffinities, tip } from './affinityHover.svelte'
  import { currentLang, t } from './i18n.svelte'

  // What an Affinity modifier does, beside the line the pointer is on (see
  // affinityTip). The jewel and the trade site only name it.
  let box = $state<HTMLElement | null>(null)
  let place = $state<{ x: number; y: number } | null>(null)

  $effect(() => {
    const line = tip.line
    if (!tip.affinity || !line || !box) { place = null; return }
    // A page zoomed with CSS measures in window pixels but is laid out in its own.
    const zoom = Number(document.documentElement.style.zoom) || 1
    const size = box.getBoundingClientRect()
    const at = placeTip(line, size.width, size.height, window.innerWidth, window.innerHeight)
    place = { x: at.x / zoom, y: at.y / zoom }
  })

  onMount(() => {
    loadAffinities()
    window.addEventListener('scroll', hideAffinity, true)
    window.addEventListener('blur', hideAffinity)
    return () => {
      window.removeEventListener('scroll', hideAffinity, true)
      window.removeEventListener('blur', hideAffinity)
    }
  })
</script>

{#if tip.affinity}
  <aside bind:this={box} role="tooltip" style:left="{place?.x ?? 0}px" style:top="{place?.y ?? 0}px" style:visibility={place ? 'visible' : 'hidden'}>
    <header><strong>{tip.affinity.name}</strong><span class="tag">{tip.affinity.tag}</span></header>
    <p lang={currentLang()}>{t('aff.count', tip.affinity.tag)}</p>
    <ol>{#each tip.affinity.bonuses ?? [] as line, i (i)}<li><b>{i + 1}</b><span>{line}</span></li>{/each}</ol>
    <footer lang={currentLang()}>{t('aff.equipped')}</footer>
  </aside>
{/if}

<style>
  aside { position:fixed; z-index:200; box-sizing:border-box; width:300px; max-width:calc(100% - 12px); padding:9px 11px; border:1px solid var(--gold-dim,#8c7b50); background:var(--ui-item-bg-solid,#0b0c0b); box-shadow:0 8px 26px rgba(0,0,0,.65); pointer-events:none; }
  header { display:flex; align-items:baseline; justify-content:space-between; gap:8px; }
  header strong { color:var(--gold-bright,#e2cf9b); font-family:var(--serif); font-size:12px; font-weight:600; }
  .tag { flex:0 0 auto; padding:0 5px; border:1px solid var(--ui-line-strong,#6d5f3e); border-radius:2px; color:var(--ui-gold-bright,#ddd4b5); font-size:9.5px; line-height:1.5; }
  p { margin:5px 0 6px; color:var(--ui-muted,#8b9080); font-size:10px; line-height:1.35; }
  ol { margin:0; padding:0; list-style:none; }
  li { display:grid; grid-template-columns:15px minmax(0,1fr); gap:6px; padding:3px 0; border-top:1px solid var(--ui-line,#262822); color:var(--ui-item-text,#aeb9e0); font-size:11px; line-height:1.35; }
  li b { color:var(--gold-bright,#e2cf9b); font-weight:600; text-align:right; font-variant-numeric:tabular-nums; }
  footer { margin-top:5px; padding-top:5px; border-top:1px solid var(--ui-line,#262822); color:var(--ui-muted,#777d76); font-size:9.5px; line-height:1.35; }
</style>
