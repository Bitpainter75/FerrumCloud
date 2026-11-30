# Handbuch

Das Benutzerhandbuch von FerrumCloud in Deutsch und Englisch.

## Aufbau

- `src/de/*.md` und `src/en/*.md`: die Kapitel in Markdown, je Kapitel eine Datei mit
  denselben Dateinamen in beiden Sprachen. `index.md` ist die Startseite, die übrigen Kapitel
  folgen in der Reihenfolge ihrer Dateinamen (`01-welcome.md`, `02-overview.md`, ...). Jede Datei
  beginnt mit einer Kopfzeile:

  ```
  ---
  title: Die Ablage
  nav: Die Ablage
  description: Kurzbeschreibung für die Inhaltstabelle der Startseite
  ---
  ```

  `nav` ist der Name in der Kapitelliste (Vorgabe: `title`). Auf der Startseite setzt der
  Generator die Inhaltstabelle für `{{chapters}}` und die Version aus der Datei `VERSION` für
  `{{version}}` ein.
- `src/docs.css`, `src/docs.js`: Stil und das kleine Skript der Seiten (Kapitelliste auf dem
  Handy, Bild groß, Hervorhebung in "Auf dieser Seite").
- `build.mjs`: der Generator.
- `site/`: das Ergebnis. Bilder liegen je Sprache unter `site/de/images/<name>.png` und
  `site/en/images/<name>.png`; im Markdown stehen sie als `images/<name>.png`.

## Bauen

```
node handbook/build.mjs
```

oder `make handbook`. Der Generator braucht nur `marked` aus `web/node_modules` (also einmal
`npm ci` in `web/`) und die Schriften aus `@fontsource`, die dort ebenfalls liegen. Er schreibt
`site/index.html` (leitet nach der Sprache des Browsers weiter), `site/de/`, `site/en/` und
`site/assets/` mit Stil, Skript, Schriften und Symbol. Nichts wird aus dem Netz geladen.

Beim Bauen prüft er, dass beide Sprachen dieselben Seiten haben und dass jeder Verweis auf ein
Kapitel und jeder Anker existiert. Fehler bricht er mit einer Meldung ab. Fehlende Bilder sind
kein Fehler: sie erscheinen als deutlicher Platzhalter mit dem Dateinamen, und die Zahl steht am
Ende der Ausgabe.

## Screenshots

Die Bilder entstehen automatisch mit Demodaten, siehe `handbook/screenshots/README.md`.
