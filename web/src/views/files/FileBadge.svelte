<script>
  // Kürzel-Abzeichen statt Dateisymbol in der dichten Liste der Gestaltung "Werkbank": "DIR" für
  // Ordner, sonst die Endung, eingefärbt nach Art (lib/filebadge.js). small: für die kompakte
  // Liste der Zwei-Fenster-Ansicht.
  import { badgeFor } from '../../lib/filebadge.js'

  let { item, small = false } = $props()
  let b = $derived(badgeFor(item))
</script>

<span class="badge {b.tone}" class:small aria-hidden="true">{b.label}</span>

<style>
  /* Farben je Art: Grund halb durchsichtig, Schrift kräftig genug für dunkle Themen; helle Themen
     bekommen unten dunklere Schrift. */
  .badge {
    --b-image: #6aa5ff;
    --b-image-bg: rgb(59 130 246 / 0.16);
    --b-audio: #b597ff;
    --b-audio-bg: rgb(139 92 246 / 0.18);
    --b-video: #ff7ab3;
    --b-video-bg: rgb(240 59 136 / 0.16);
    --b-archive: #a9b4bf;
    --b-archive-bg: rgb(139 151 163 / 0.18);
    --b-note: #4fd17f;
    --b-note-bg: rgb(34 197 94 / 0.16);
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 22px;
    border-radius: 5px;
    font-family: var(--font-mono, monospace);
    font-size: 10px;
    font-weight: 500;
    letter-spacing: 0.02em;
    line-height: 1;
    background: var(--surface-3);
    color: var(--text-dim);
    overflow: hidden;
  }

  :global(html[data-theme='light']) .badge,
  :global(html[data-theme='gray-light']) .badge {
    --b-image: #1d5fd1;
    --b-audio: #6a3fd6;
    --b-video: #be2468;
    --b-archive: #56636f;
    --b-note: #15803d;
  }

  .small {
    width: 30px;
    height: 18px;
    font-size: 9px;
    border-radius: 4px;
  }

  .doc {
    background: var(--accent-soft);
    color: var(--accent);
  }

  .note {
    background: var(--b-note-bg);
    color: var(--b-note);
  }

  .image {
    background: var(--b-image-bg);
    color: var(--b-image);
  }

  .audio {
    background: var(--b-audio-bg);
    color: var(--b-audio);
  }

  .video {
    background: var(--b-video-bg);
    color: var(--b-video);
  }

  .archive {
    background: var(--b-archive-bg);
    color: var(--b-archive);
  }
</style>
