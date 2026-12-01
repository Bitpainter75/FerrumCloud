---
title: Die Übersicht
nav: Die Übersicht
description: Kacheln mit allem, was auf dich wartet, die Suche über alles, Anpassen, Spalten und die Helfer-Kacheln
---

# Die Übersicht

Die Übersicht ist der Ort, an dem du siehst, was heute los ist: Briefe, die in deinem Eingang angekommen sind, die neuesten Mails, die nächsten Termine und Geburtstage, eine neue Version eines Projekts, das du beobachtest, und ob die Sicherung heute Nacht geklappt hat. Du erreichst sie über das erste Symbol der Symbolleiste.

![Die Übersicht mit dem Suchfeld oben, Eingängen, Mails, Terminen und Backup](images/overview.png)

## Die Kacheln

Jede Kachel fasst einen Bereich zusammen. Ein Klick auf einen Eintrag öffnet ihn direkt an seinem Ort; der kleine Knopf **Öffnen** rechts im Kopf einer Kachel führt in den ganzen Abschnitt.

| Kachel | Was sie zeigt |
|---|---|
| **Eingänge** | Je Eingang die Zahl neuer Dokumente, darunter die zuletzt eingegangenen mit ihrem Vorschlag |
| **Neueste Mails** | Die acht neuesten Mails aus den Posteingängen aller deiner Postfächer; ungelesene sind fett |
| **Termine** | Die Termine der nächsten zwei Wochen und Geburtstage aus deinen Kontakten |
| **Beobachten** | Neue Releases und Seitenänderungen, ungesehene zuerst, dazu Beobachtungen mit Fehler |
| **Backup** | Nur für Administratoren: je Plan Zustand, letzter und nächster Lauf, Alter des neuesten Archivs |
| **Zuletzt geändert** | Die zuletzt geänderten Dateien und Wiki-Seiten, die du lesen darfst |
| **Weiterlesen** | Das Buch, in dem du gerade liest, mit Fortschritt |
| **System** | Nur für Administratoren: freier Platz, Jobs mit Fehlern, Version |

Kacheln für Bereiche, die deine Installation nicht anbietet, erscheinen gar nicht erst. Oben rechts neben dem Suchfeld lädt **Neu laden** alle Kacheln frisch.

> **Tipp:** Die Kachel **Backup** warnt deutlich, solange kein Plan FerrumCloud selbst sichert. Wie du das änderst, steht unter [Backup](12-administration.html#backup).

## Überall suchen

Das Suchfeld **Überall suchen** steht oben in der Kopfleiste der Übersicht, auf dem Handy in der Reihe direkt darunter. Ab zwei Zeichen erscheint über den Kacheln je Bereich eine Gruppe mit den ersten fünf Treffern: **Dateien und Dokumente**, **Mail** (alle Ordner aller Postfächer), **Musik**, **Bücher**, **Kontakte**, **Lesezeichen** und **Beobachten**. Jede Gruppe erscheint, sobald ihr Bereich geantwortet hat; Bereiche ohne Treffer bleiben weg.

![Die Suche über alles mit Treffern aus mehreren Bereichen](images/overview-search.png)

**Alle anzeigen** öffnet den jeweiligen Bereich mit demselben Suchwort. Mit <kbd>Esc</kbd> leerst du die Suche wieder, und mit <kbd>/</kbd> springst du von überall auf der Übersicht in das Suchfeld.

Gefunden wird nur, was du auch lesen darfst. In Dateien sucht FerrumCloud nicht nur im Namen, sondern auch im Text: in Markdown- und Textdateien direkt, in PDF über die Textebene oder die Texterkennung.

## Anpassen

Welche Kacheln du siehst und in welcher Reihenfolge, legst du selbst fest. Klicke oben auf **Anpassen**. Auf der Seite **Anpassen** schaltest du jede Kachel ein oder aus und änderst die Reihenfolge, indem du sie mit der Maus ziehst oder die Knöpfe **Nach oben** und **Nach unten** nutzt. **Vorgabe** stellt die ursprüngliche Anordnung wieder her, **Speichern** übernimmt deine und führt zurück zur Übersicht, **Abbrechen** verwirft die Änderungen.

![Die Seite Anpassen der Übersicht](images/overview-customize.png)

Die Anordnung gehört zu deinem Konto und gilt auf jedem Gerät.

### Spalten

Unter **Spalten** wählst du, wie die Kacheln verteilt werden:

- **Automatisch** (Vorgabe): so viele Spalten, wie in die Breite des Fensters passen.
- **1** bis **4**: eine feste Zahl von Spalten. Für jede Kachel wählst du dann unter **Spalte der Kachel**, in welcher Spalte sie steht, und die Reihenfolge gilt je Spalte.

Ist das Fenster für deine feste Zahl zu schmal, legt FerrumCloud Spalten zusammen, statt Kacheln abzuschneiden.

## Die Helfer-Kacheln

Vier kleine Helfer sind von Haus aus ausgeschaltet. Du schaltest sie unter **Anpassen** ein. Ihre Einstellungen erreichst du über das Zahnrad im Kopf der Kachel.

### Uhr und Datum

Zeigt Uhrzeit, Wochentag, Datum und die Kalenderwoche. Über das Zahnrad fügst du eine **Zweite Zeitzone** hinzu, etwa für Verwandte im Ausland, und gibst ihr auf Wunsch einen eigenen Namen.

### Wetter

Zeigt das aktuelle Wetter und eine Vorhersage für fünf Tage. Über das Zahnrad wählst du mit **Ort suchen** deinen Ort. Die Wetterdaten fragt der Server ab, nicht dein Browser, und er gibt dabei nur den Ort weiter, auf zwei Nachkommastellen gerundet. Die Quelle der Daten steht in der Kachel.

### Notizzettel

Ein kleiner Zettel für schnelle Notizen in Markdown, etwa eine Einkaufsliste mit `- [ ] Milch kaufen`. Klicke hinein, um zu schreiben; gespeichert wird nach einer kurzen Pause von selbst und beim Verlassen, mit <kbd>Strg</kbd>+<kbd>S</kbd> sofort.

Der Notizzettel ist eine gewöhnliche Datei in deiner Ablage, in der Vorgabe `Notizen/Pinnwand.md` in deinem eigenen Bereich, mit Versionen wie jede andere Datei. Über das Zahnrad wählst du eine andere Datei oder legst eine neue an. Hat jemand die Datei inzwischen woanders geändert, fragt dich der Zettel, ob du **Neu laden** oder **Trotzdem speichern** möchtest.

### Taschenrechner

Rechnet, was du eintippst, mit Klammern, Potenzen und Prozent wie auf dem Tischrechner: `200 + 10 %` ergibt 220. Komma und Punkt gehen beide als Dezimalzeichen. Mit <kbd>Enter</kbd> oder <kbd>=</kbd> rechnest du aus, mit <kbd>Esc</kbd> leerst du das Feld. Der **Verlauf** merkt sich die letzten zehn Rechnungen in diesem Browser; **Ergebnis übernehmen** setzt ein früheres Ergebnis wieder ein.
