<script>
  // Dialoge der Musik-Aktionen (Tags bearbeiten, Umwandeln, Einstellungen), einmal mit dem Player
  // eingebunden, damit Kontextmenüs der Warteschlange sie auf jeder Seite öffnen können.
  import TagEditor from './TagEditor.svelte'
  import ConvertDialog from './ConvertDialog.svelte'
  import TagPrefsDialog from './TagPrefsDialog.svelte'
  import { navigate } from '../../lib/router.svelte.js'
  import { musicDialogs, musicChanged } from '../../lib/musicactions.svelte.js'
</script>

{#if musicDialogs.tags}
  {@const d = musicDialogs.tags}
  <TagEditor
    area={d.area}
    dir={d.dir}
    path={d.path}
    paths={d.paths || null}
    onclose={() => (musicDialogs.tags = null)}
    ondone={(res) => musicChanged({ kind: 'tags', area: d.area, dir: d.dir, moved: res?.moved || {} })}
  />
{/if}

{#if musicDialogs.convert}
  {@const d = musicDialogs.convert}
  <ConvertDialog area={d.area} dir={d.dir} items={d.items} onclose={() => (musicDialogs.convert = null)} onstarted={() => navigate('/music?tab=conversions')} />
{/if}

{#if musicDialogs.prefs}
  <TagPrefsDialog section={musicDialogs.prefs} onclose={() => (musicDialogs.prefs = null)} />
{/if}
