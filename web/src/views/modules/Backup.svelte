<script>
  // Abschnitt "Backup" (nur Administratoren): verteilt auf die Unterseiten Übersicht, Pläne,
  // Repositorys, Archive, SSH-Schlüssel und die Anleitung zum Wiederherstellen ohne FerrumCloud. Die Unterseite steht im Rest der Adresse.
  import '../backup/backup.css'
  import { pageOf } from '../../lib/backup.js'
  import Overview from '../backup/Overview.svelte'
  import Plans from '../backup/Plans.svelte'
  import Repositories from '../backup/Repositories.svelte'
  import Archives from '../backup/Archives.svelte'
  import ArchiveDiff from '../backup/ArchiveDiff.svelte'
  import Keys from '../backup/Keys.svelte'
  import Guide from '../backup/Guide.svelte'

  let { me, rest = '' } = $props()
  let p = $derived(pageOf(rest))
</script>

{#if p.page === 'plans'}
  <Plans query={p.query.toString()} />
{:else if p.page === 'repositories'}
  <Repositories />
{:else if p.page === 'archives' && p.sub === 'diff'}
  {#key p.query.toString()}<ArchiveDiff repoId={Number(p.query.get('repo')) || 0} older={p.query.get('older') || ''} newer={p.query.get('newer') || ''} />{/key}
{:else if p.page === 'archives'}
  {#key p.query.get('repo')}<Archives repoId={Number(p.query.get('repo')) || 0} {me} />{/key}
{:else if p.page === 'keys'}
  <Keys />
{:else if p.page === 'guide'}
  <Guide />
{:else}
  <Overview query={p.query.toString()} />
{/if}
