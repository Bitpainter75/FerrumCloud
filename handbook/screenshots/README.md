# Screenshots für das Handbuch

`make handbook-shots` (oder direkt `handbook/screenshots/run.sh`) erzeugt alle Bilder des
Handbuchs automatisch und wiederholbar:

1. `make build` (überspringen mit `NO_BUILD=1`).
2. Ein frischer Temp-Ordner (`mktemp -d`) als Datenordner, Server `bin/ferrumcloud` auf
   `127.0.0.1` mit freiem Port.
3. `shots.mjs --phase setup`: die Ersteinrichtung, solange es noch kein Konto gibt.
4. `seed.mjs`: legt Demodaten über die normale HTTP-API an, wie es Benutzer täten.
5. `shots.mjs --phase main` je Sprache (`de`, `en`): alle übrigen Bilder.
6. Server beenden, Temp-Ordner löschen (behalten mit `KEEP_TMP=1`).

Ergebnis: `handbook/site/de/images/<name>.png` und `handbook/site/en/images/<name>.png`
(Desktop 1600 x 1000, Handy 390 x 844 mit doppelter Pixeldichte). Ist `pngquant` installiert,
werden die Bilder damit verkleinert.

## Nur Demodaten

Das Skript fasst nie echte Daten an: kein `./data`, keine Freigaben des NAS, keine echten
Postfächer. Der Server läuft nur mit dem Temp-Ordner, `lib.mjs` weigert sich, mit etwas anderem
als `127.0.0.1` oder `localhost` zu sprechen, und `seed.mjs` bricht ab, wenn die Ersteinrichtung
schon erledigt ist (also kein frischer Server).

Alle Inhalte sind erfunden und werden selbst erzeugt:

- Konten `anna` (Administratorin, zweiter Faktor mit einem im Skript erzeugten Code), `ben`,
  `clara`, Gruppe `Familie`, gemeinsame Bereiche `Familie` und `Archiv`.
- Fotos, Cover, Kontaktbilder: gezeichnet von `scene.py` (Pillow), ohne Pillow Farbverläufe aus
  ffmpeg.
- Dokumente: Rechnungen erfundener Firmen (etwa "Stadtwerke Musterstadt") als PDF mit
  WeasyPrint, ohne WeasyPrint als schlichtes PDF; dazu Korrespondenten, Schlagworte,
  Speicherpfade, Regeln und gespeicherte Ansichten.
- Musik: kurze Sinustöne mit ffmpeg, Tags erfundener Interpreten und Alben.
- E-Books: kleine EPUBs mit selbst geschriebenem Text, gepackt mit `zip`.
- Wiki mit Veröffentlichung, Kontakte, Kalender, Lesezeichen (Adressen unter `example.org`
  und ähnlichen), Beobachtungen (ausgeschaltet), ein Backup auf ein lokales Borg-Repository im
  Temp-Ordner (nur wenn `borg` installiert ist).

## Vorgetäuscht statt abgerufen

Was ins Netz ginge, beantwortet `fakes.mjs` im Browser (playwright `route`), der Server fragt
dann gar nicht erst:

- Mail-Client: Postfach `anna@example.org`, Ordner, Mails, eine geöffnete HTML-Mail, Antwort
  (kein IMAP- oder SMTP-Server).
- Wetter: feste Vorhersage für "Musterstadt" (keine Anfrage bei Open-Meteo).
- Beobachten: Zustand und Verlauf der angelegten Beobachtungen (keine Anfrage bei GitHub oder
  fremden Seiten).

Lesezeichen werden per Import mit eingebetteten Symbolen angelegt, also ohne Abruf von Titel
und Symbol.

## Voraussetzungen

- Go und Node wie für `make build`.
- ffmpeg, zip, python3; empfohlen Pillow und WeasyPrint (beide ohnehin für den Container
  vorgesehen), `ocrmypdf` und `pdftotext` wie bei `make run`, `borg` für die Backup-Seite,
  `pngquant` für kleinere Bilder.
- Ein Chromium-Browser. Gesucht werden `/usr/bin/brave-origin`, `brave`, `chromium`,
  `google-chrome`; ein anderer über `FC_BROWSER=/pfad/zum/browser`.
- `playwright-core` (nur die Steuerung, ohne mitgelieferte Browser) steht in
  `handbook/screenshots/package.json` und wird beim ersten Lauf mit `npm install` in
  `handbook/screenshots/node_modules` geholt. Es ist bewusst keine Abhängigkeit von `web/`.

## Einzelne Bilder

```
LANGS=de handbook/screenshots/run.sh                 # nur Deutsch
ONLY=files,docs-inbox handbook/screenshots/run.sh    # nur diese Bilder
NO_BUILD=1 KEEP_TMP=1 handbook/screenshots/run.sh    # ohne Bauen, Temp-Ordner behalten
```

Die Namen der Bilder und was sie zeigen stehen in `scenes.mjs`.
