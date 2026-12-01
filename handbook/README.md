# Handbuch

Das Benutzerhandbuch von FerrumCloud in Deutsch und Englisch. Veröffentlicht unter
https://ferrumpix.app/cloud/ (Inhalt von `site/`).

Dasselbe `site/` steckt auch in der App: der Bau des Frontends (`npm run build` in `web/`, also
`make build` und das Container-Abbild) kopiert es nach `web/dist/help`, das Programm liefert es
öffentlich unter `/help/` aus (`/help/` leitet nach der Sprache des Browsers weiter). Nach jeder
Änderung am Handbuch also auch `make build` bzw. das Abbild neu bauen. Die App öffnet die Hilfe
über das Kontomenü, "Mehr" auf dem Handy und <kbd>F1</kbd>, jeweils beim Kapitel der offenen
Seite (`web/src/lib/help.js`). Unter `/help/` zeigt `docs.js` zusätzlich "Zurück zu
FerrumCloud", auf der Website nicht; es gibt nur eine Fassung. Weil die App keine Inline-Skripte
erlaubt, stehen alle Skripte in Dateien (`docs.js`, `lang.js`).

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
  Handy, Bild groß, Hervorhebung in "Auf dieser Seite", "Zurück zu FerrumCloud" nur unter
  `/help/`); `src/lang.js` leitet die Startseite ganz oben nach der Sprache des Browsers weiter.
  Keine Inline-Skripte (Inhaltsrichtlinie der App).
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

## Handbuch aktualisieren

Ändert sich eine Funktion, ziehen Text und Bilder mit. Alles dafür liegt in diesem Ordner, nichts
außerhalb des Repositorys wird gebraucht.

1. **Text:** das betroffene Kapitel in `src/de/` UND `src/en/` ändern. Bezeichnungen von Knöpfen,
   Menüs und Feldern genau aus `web/src/lib/locales/de.js` bzw. `en.js` übernehmen. Nur
   beschreiben, was gebaut ist.
2. **Neues Kapitel:** in beiden Sprachen eine Datei mit Nummer im Namen (`14-....md`) und
   Kopfzeile anlegen; Kapitelliste, Inhaltstabelle und Weiter/Zurück entstehen von selbst.
3. **Neues oder geändertes Bild:** in `screenshots/scenes.mjs` eine Szene mit dem Namen des
   Bildes anlegen oder anpassen (Seite öffnen, Zustand herstellen, warten, aufnehmen). Fehlen
   dafür Inhalte, sie in `screenshots/demo.mjs` (Namen und Texte, beide Sprachen) und
   `screenshots/seed.mjs` (Anlegen) ergänzen, immer erfunden und selbst erzeugt; was
   ins Netz ginge, in `screenshots/fakes.mjs` vortäuschen. Im Markdown als
   `![Beschreibung](images/<name>.png)` einbinden.
4. **Bilder erzeugen:** `ONLY=<name>,<name> handbook/screenshots/run.sh` für einzelne Bilder,
   `make handbook-shots` für alle (etwa 5 Minuten, je Sprache ein eigener Server mit Demodaten in dieser Sprache). Danach einige Bilder ansehen: keine
   Ladekreisel, keine Fehlermeldungen.
5. **Bauen:** `make handbook`. Die Ausgabe nennt fehlende Bilder; tote Links brechen ab. Danach
   `make build` (bzw. das Abbild), damit die Hilfe in der App den neuen Stand hat.
6. **Prüfen vor dem Commit:** keine Gedankenstriche, Pfeile, Symbole oder Emoji im Text; keine
   fremden Produkte als Vorbild nennen (erlaubt sind Programme, mit denen FerrumCloud
   zusammenarbeitet, etwa Floccus, DAVx5, Thunderbird, Lyrion, Borg); keine echten Namen,
   Adressen oder Daten, Beispiele immer mit den Demo-Konten `anna`, `ben`, `clara` und Adressen
   unter `example.org`.
7. `src/`, `build.mjs`, `screenshots/` und das fertige `site/` samt Bildern werden committet, damit
   das Handbuch ohne Bauen lesbar ist (`site/index.html` öffnen). `screenshots/node_modules`
   bleibt draußen.

### Stil

Aufbau und Ton wie das Handbuch von FerrumPix: Du-Ansprache, freundlich, erklärend, nicht
technisch; je Kapitel ein Einstiegsbild, Abschnitte mit kurzen Absätzen, Tipps als
`> **Tipp:** ...`, Tasten als `<kbd>`. Das Aussehen steckt vollständig in `src/docs.css`
(dunkel, Akzent `#F08A1A`, IBM Plex) und `src/docs.js`; Vorlage war das Stylesheet des
FerrumPix-Handbuchs. Die Screenshots zeigen das dunkle Design mit der orangen
Standard-Akzentfarbe, Desktop 1600 x 1000, Handy 390 x 844.
