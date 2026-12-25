<script lang="ts">
  import { t } from './i18n.svelte'

  let { value, save }: { value?: string; save: (corner: string) => Promise<void> } = $props()
  let saving = $state(false)
  let error = $state('')
  const corners = ['custom', 'top-left', 'top-center', 'top-right', 'bottom-left', 'bottom-right']

  async function change(select: HTMLSelectElement) {
    saving = true
    error = ''
    try {
      await save(select.value)
    } catch (e) {
      select.value = value || 'custom'
      error = String(e)
    } finally {
      saving = false
    }
  }
</script>

<label>{t('hud.position')}
  <select value={value || 'custom'} disabled={saving} onchange={(e) => change(e.currentTarget)}>
    {#each corners as corner (corner)}
      <option value={corner}>{t('hud.' + corner)}</option>
    {/each}
  </select>
</label>
{#if error}<span role="alert">{error}</span>{/if}
