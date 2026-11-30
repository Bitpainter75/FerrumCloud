// Bildgrößen passend zur Anzeige: Vorschaubilder der Ablage (/thumb) und Cover der Musik (/cover)
// gibt es in festen Kanten. srcset mit Breitenangaben überlässt dem Browser die Wahl nach
// tatsächlicher Breite und Pixeldichte; so lädt ein Handy mit dreifacher Dichte große Bilder,
// ein gewöhnlicher Bildschirm aber nicht mehr als nötig.

// imageEdges: Kantenlängen, die der Server anbietet (Vorschaubilder und Cover).
export const imageEdges = [128, 256, 512, 1024]

// slack: ein Bild, das höchstens etwa zehn Prozent weniger Punkte hat als die Anzeige, wirkt nicht
// weicher. Die Breitenangabe wird darum um diesen Anteil größer genannt; sonst nähme etwa ein
// Handy für 176 Punkte breite Cover (528 Bildpunkte) gleich die vierfache Datenmenge mit 1024
// statt 512.
const slack = 1.1

// srcsetOf baut den Wert für srcset. urlFor(kante) liefert die Adresse einer Kante; min und max
// grenzen die Kanten ein. aspect ist Breite durch Höhe des üblichen Inhalts (A4-Seite 0,71,
// Buchcover 0,67, Cover 1): die Breitenangabe nennt die Breite des Bildes, nicht seine Kante.
export function srcsetOf(urlFor, { min = 256, max = 1024, aspect = 1 } = {}) {
  const a = aspect > 0 && aspect <= 1 ? aspect : 1
  return imageEdges
    .filter((e) => e >= min && e <= max)
    .map((e) => `${urlFor(e)} ${Math.round(e * a * slack)}w`)
    .join(', ')
}

// sizesOf: Wert für sizes. "auto" nimmt die gemessene Breite des Bildes (nur mit
// loading="lazy"); Browser ohne "auto" überspringen den Eintrag und nehmen die Schätzung.
export function sizesOf(fallback) {
  return `auto, ${fallback || '100vw'}`
}

// edgeMax: offline liegen nur die Kanten bis 512 im Speicher des Geräts (lib/offline.js).
export function edgeMax(offline) {
  return offline ? 512 : 1024
}
