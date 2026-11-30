# foliate-js in FerrumCloud

Quelle: https://github.com/johnfactotum/foliate-js, Commit
78914aef4466eb960965702401634c2cb348e9b1 (2026-05-01), Lizenz MIT (siehe LICENSE).
Das npm-Paket "foliate-js" stammt nicht vom Autor und wird deshalb nicht verwendet.

Übernommen sind nur die Module für EPUB, MOBI/KF8 (AZW3), FB2 und CBZ samt Paginator,
Fortschritt, Suche und Markierungen, dazu die gebündelten Fremdbibliotheken
`vendor/zip.js` (@zip.js/zip.js 2.7, BSD-3-Clause, Gildas Lormeau) und `vendor/fflate.js`
(fflate 0.8, MIT, Arjun Barrett).

Eigene Änderung: in `view.js` ist der PDF-Zweig entfernt (kein PDF.js), siehe Kommentar
"FerrumCloud:". In `paginator.js` zählt beim Wischen der Gesamtweg der Geste
(`swipeVelocity` in der eigenen Datei `swipe.js`, Kommentare "FerrumCloud:"). Sonst unverändert; beim Aktualisieren Commit hier eintragen.

Sicherheit: foliate-js erlaubt Skripte in den iframes (sandbox mit allow-scripts) und verlässt
sich auf die Inhaltsrichtlinie der Seite. FerrumCloud liefert die App mit script-src 'self'
aus; Skripte aus Büchern (inline und blob:) laufen damit nicht.
