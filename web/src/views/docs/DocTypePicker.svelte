<script>
  // Auswahl eines Dokumententyps (etwa Rechnung, Angebot). Neue Typen entstehen unter
  // "Verwalten", Dokumententypen.
  import { docData } from '../../lib/docstore.svelte.js'
  import { t } from '../../lib/i18n.js'

  let { value = 0, onchange, disabled = false, label = '' } = $props()
</script>

<select value={value || 0} {disabled} aria-label={label || t('doctypes.type')} onchange={(e) => onchange?.(Number(e.currentTarget.value) || 0)}>
  <option value={0}>{t('doctypes.none')}</option>
  {#each docData.types as x (x.id)}<option value={x.id}>{x.name}</option>{/each}
</select>
