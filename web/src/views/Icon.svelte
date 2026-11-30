<script>
  // Symbole aus Phosphor Icons (Gewicht regular, wie in FerrumPix), die ihre Farbe von der Schrift
  // übernehmen. Die Namen der App und ihre Zuordnung stehen in lib/iconmap.js, die Zeichnungen
  // erzeugt `npm run icons` nach lib/phosphor.js. weight="fill" nimmt die gefüllte Fassung, wo
  // es sie gibt (etwa star-fill, heart-fill für gesetzte Bewertungen). Unbekannte Namen ergeben
  // ein leeres Symbol statt eines Fehlers.
  import { phosphor } from '../lib/phosphor.js'

  let { name, size = 20, weight = 'regular' } = $props()

  let inner = $derived.by(() => {
    const key = weight === 'fill' && phosphor[name + '-fill'] ? name + '-fill' : name
    const svg = phosphor[key]
    if (svg === undefined && import.meta.env?.DEV) console.warn('Icon: unbekanntes Symbol', name)
    return svg ?? ''
  })
</script>

<svg width={size} height={size} viewBox="0 0 256 256" fill="currentColor" aria-hidden="true">
  {@html inner}
</svg>

<style>
  /* In Flex-Zeilen (Leisten, Listen, Knöpfe) nie schrumpfen: ein langer Text daneben drückte das
     Symbol sonst kleiner. */
  svg {
    flex: none;
  }
</style>
