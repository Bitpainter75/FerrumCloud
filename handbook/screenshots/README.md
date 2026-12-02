# Screenshots für das Handbuch

`make handbook-shots` (oder direkt `handbook/screenshots/run.sh`) erzeugt alle Bilder des
Handbuchs automatisch und wiederholbar:

1. `make build` (überspringen mit `NO_BUILD=1`).
2. Je Sprache (`de`, `en`) nacheinander:
   1. ein frischer Temp-Ordner (`mktemp -d`) als Datenordner, Server `bin/ferrumcloud` auf
      `127.0.0.1` mit freiem Port;
   2. `shots.mjs --phase setup`: die Ersteinrichtung, solange es noch kein Konto gibt;
   3. `seed.mjs --lang <sprache>`: legt Demodaten dieser Sprache über die normale HTTP-API an,
      wie es Benutzer täten;
   4. `shots.mjs --phase main`: alle übrigen Bilder;
   5. Server beenden.
3. Temp-Ordner löschen (behalten mit `KEEP_TMP=1`).

Die englischen Bilder zeigen also englische Inhalte (Ordner "Photos", Rechnungen von
"Maplewood Utilities", Kontakte, Wiki, Musik, Bücher), die deutschen deutsche.

Ergebnis: `handbook/site/de/images/<name>.png` und `handbook/site/en/images/<name>.png`
(Desktop 1600 x 1000, Handy 390 x 844 mit doppelter Pixeldichte). Ist `pngquant` installiert,
werden die Bilder damit verkleinert.

## Nur Demodaten

Das Skript fasst nie echte Daten an: kein `./data`, keine Freigaben des NAS, keine echten
Postfächer. Der Server läuft nur mit dem Temp-Ordner, `lib.mjs` weigert sich, mit etwas anderem
als `127.0.0.1` oder `localhost` zu sprechen, und `seed.mjs` bricht ab, wenn die Ersteinrichtung
schon erledigt ist (also kein frischer Server).

Alle Inhalte sind erfunden und werden selbst erzeugt. Namen, Texte und Ordner stehen je Sprache
in `demo.mjs`; `seed.mjs` legt sie an, `scenes.mjs` klickt sie, `fakes.mjs` passt Mail, Wetter
und Beobachten dazu an. Wer Demo-Inhalte ändert, ändert sie dort in beiden Sprachen.

- Konten `anna` (Administratorin, zweiter Faktor mit einem im Skript erzeugten Code), `ben`,
  `clara`, Gruppe `Familie`/`Family`, gemeinsame Bereiche `Familie` und `Archiv` bzw. `Family`
  und `Archive`.
- Was der Server selbst deutsch anlegt, benennt der englische Seed um: den persönlichen
  Eingang (Ordner umbenannt, Markierung neu als "Inbox"), das Hauptadressbuch ("Contacts");
  der Notizzettel zeigt auf `Notes/Pinboard.md`, der erste Kalender heißt nach der Sprache
  des Kontos ohnehin "Calendar".
- Fotos, Cover, Kontaktbilder: gezeichnet von `scene.py` (Pillow), ohne Pillow Farbverläufe aus
  ffmpeg.
- Dokumente: Rechnungen erfundener Firmen (etwa "Stadtwerke Musterstadt" bzw. "Maplewood
  Utilities") als PDF mit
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
- Wetter: feste Vorhersage für "Musterstadt" bzw. "Maplewood" (keine Anfrage bei Open-Meteo).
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
- Für das Bild `office-sheet` (Tabelleneditor) das Umwandlungsprogramm `sheetconv`: entweder
  `FERRUMCLOUD_SHEETCONV=/pfad/zu/sheetconv` setzen oder einmal in `docker/sheetconv` mit
  `cargo build --release` bauen (dann findet `run.sh` es selbst). Ohne es fehlen die
  Beispieltabelle und dieses Bild; die übrigen entstehen wie sonst. Die Tabelle füllt `seed.mjs`
  mit der Engine aus `web/node_modules/@ironcalc/wasm`.

## Einzelne Bilder

```
LANGS=de handbook/screenshots/run.sh                 # nur Deutsch (ein Server)
ONLY=files,docs-inbox handbook/screenshots/run.sh    # nur diese Bilder
NO_BUILD=1 KEEP_TMP=1 handbook/screenshots/run.sh    # ohne Bauen, Temp-Ordner behalten
```

Die Namen der Bilder und was sie zeigen stehen in `scenes.mjs`.
