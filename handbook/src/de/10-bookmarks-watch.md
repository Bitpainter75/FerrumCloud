---
title: Lesezeichen und Beobachten
nav: Lesezeichen und Beobachten
description: Lesezeichen mit Ordnern und Schlagworten, Import, Abgleich mit Floccus, Bookmarklet und Teilen vom Handy; GitHub-Releases und Seitenvergleich
---

# Lesezeichen und Beobachten

Zwei kleine Helfer für alles, was im Netz passiert: **Lesezeichen** hält deine Lieblingsseiten für alle Browser und das Handy an einem Ort, und **Beobachten** sagt dir Bescheid, wenn ein Projekt eine neue Version herausbringt oder sich eine Webseite ändert. Beides ist privat; jede Person sieht nur ihre eigenen Einträge.

## Lesezeichen

![Lesezeichen mit Ordnerbaum, Schlagworten und Liste](images/bookmarks.png)

In der linken Leiste stehen **Alle Lesezeichen**, **Ohne Ordner**, deine **Ordner** als Baum und deine **Schlagworte**. Ein Klick auf ein Schlagwort filtert die Liste. Das Suchfeld oben durchsucht Titel, Adressen, Beschreibungen, Notizen und Schlagworte; <kbd>/</kbd> springt hinein.

### Ein Lesezeichen anlegen

**Neu** öffnet den Dialog. Du gibst die **Adresse** ein, und FerrumCloud holt **Titel**, **Beschreibung** und Symbol der Seite selbst, auch von Geräten in deinem Heimnetz wie NAS oder Router. Dazu kannst du einen **Ordner**, **Schlagworte** und eine **Notiz** vergeben, die nur du siehst, etwa warum du die Seite gespeichert hast.

Hast du die Adresse schon einmal gespeichert, fragt FerrumCloud nach: **Neues verwerfen, vorhandenes öffnen** oder **Beide behalten**. **Neu laden** im Kontextmenü holt Titel, Beschreibung und Symbol später frisch; was du selbst geändert hast, bleibt dabei stehen.

Ein Klick wählt ein Lesezeichen aus, auch auf seinen Titel. Geöffnet wird es mit einem Doppelklick, mit <kbd>Enter</kbd> oder mit **Öffnen** in der Leiste oben; ein Klick mit der mittleren Maustaste öffnet es gleich in einem neuen Tab. Mehrere Lesezeichen wählst du wie Dateien aus und kannst sie dann gemeinsam verschieben, mit Schlagworten versehen oder löschen. Ordner lassen sich per Rechtsklick umbenennen, verschachteln und löschen. Am Rechner stehen in jeder Zeile und Kachel vor **...** kleine Symbole für **Öffnen**, **Adresse kopieren** und **Lesezeichen bearbeiten**; der Name steht im Tooltip. Alle Befehle mit Beschriftung findest du weiter unter **...** und im Kontextmenü (auf dem Handy: lange drücken).

### Importieren und Exportieren

Das Zahnrad der Lesezeichen heißt **Importieren, Exportieren und mehr**. **Importieren**, **Vom Browser und vom Handy** und **Mit Browsern abgleichen (Floccus)** sind eigene Seiten; du erreichst sie über das Zahnrad oder unter **Werkzeuge** unten in der Leiste, wo die offene Seite hervorgehoben ist. **Importieren** liest die HTML-Datei ein, die jeder Browser beim Exportieren seiner Lesezeichen schreibt. Ordner und Schlagworte bleiben erhalten; ohne Wahl eines Ziels landet alles in einem neuen Ordner "Import" mit dem heutigen Datum. **Exportieren (HTML)** schreibt umgekehrt eine Datei im selben Format.

### Mit Browsern abgleichen (Floccus)

Mit der Erweiterung Floccus gleichen sich deine Lesezeichen in beide Richtungen mit Firefox, Chrome, Edge und anderen Browsern ab, und mit der Floccus-App auch mit dem Handy. FerrumCloud spricht dafür die Sprache eines Linkwarden-Servers. Abgeglichen wird immer das ganze Konto mit allen Ordnern und Schlagworten.

Unter **Werkzeuge** (oder unter dem Zahnrad) öffnet **Mit Browsern abgleichen (Floccus)** eine Seite mit einer Anleitung in drei Schritten:

![Die Seite Mit Browsern abgleichen](images/bookmarks-floccus.png)


1. **Floccus installieren**, als Erweiterung im Browser oder als App auf dem Handy.
2. **App-Kennwort anlegen**: Floccus meldet sich nie mit deinem normalen Kennwort an. Lege für jeden Browser ein eigenes App-Kennwort an; du kannst das direkt auf der Seite tun.
3. **In Floccus eintragen**: In Floccus **Profil hinzufügen** und als Art **Linkwarden** wählen. Dann die Felder ausfüllen:

| Feld in Floccus | Was hinein gehört |
|---|---|
| Die URL deines Linkwarden-Servers | Die Adresse, die die Seite zeigt (sie endet auf `/linkwarden`) |
| Benutzername | Dein Benutzername (nur zur Anzeige in Floccus) |
| Zugriffstoken | Das App-Kennwort aus Schritt 2 |
| Ziel auf dem Server | So lassen, wie es ist; ein anderer Name geht auch, nur nicht leer |

Im Browser wählst du den Ordner, der abgeglichen werden soll, etwa alle Lesezeichen, speicherst das Profil und startest den ersten Abgleich. Floccus führt vorhandene Lesezeichen auf beiden Seiten zusammen.

> **Tipp:** Die Reihenfolge der Lesezeichen wird nicht abgeglichen; jeder Browser behält seine eigene. Und weil das App-Kennwort sonst unverschlüsselt durchs Netz ginge, sollte FerrumCloud dafür über HTTPS laufen.

### Bookmarklet und Teilen vom Handy

Ohne Erweiterung geht es auch. Beides erklärt der Eintrag **Vom Browser und vom Handy** unter dem Zahnrad:

- **Am Desktop: Bookmarklet.** Blende die Lesezeichenleiste deines Browsers ein und ziehe den Knopf **In FerrumCloud merken** von der Seite **Vom Browser und vom Handy** hinein. Auf einer Seite, die du dir merken willst, klickst du ihn an, und ein kleines Fenster zum Speichern öffnet sich.
- **Auf dem Handy: Teilen.** Installiere FerrumCloud auf dem Startbildschirm (siehe [Unterwegs](12-mobile.html#als-app-installieren)). Danach erscheint FerrumCloud im Teilen-Menü jeder App, und eine geteilte Seite öffnet direkt den Dialog zum Anlegen.

## Beobachten

![Beobachten mit Liste und Verlauf einer Beobachtung](images/watch.png)

Beobachten nimmt dir das lästige Nachsehen ab. Es gibt zwei Arten:

- **GitHub-Release**: meldet neue Versionen eines Projekts und lädt passende Dateien auf Wunsch gleich in deine Ablage.
- **Seite**: vergleicht eine Webseite oder einen Teil davon und meldet Änderungen.

Neue Releases und Änderungen erscheinen in der Glocke, als Benachrichtigung auf dem Handy, als Zahl in der Symbolleiste (bis du **Beobachten** öffnest) und in der Kachel **Beobachten** der Übersicht. Ungesehene stehen in der Liste oben und sind hervorgehoben.

### GitHub-Releases

**Neu** und die Art **GitHub-Release**. Unter **Repository** gibst du `owner/name` oder einfach die Adresse des Projekts bei GitHub ein; die **Vorschau** zeigt sofort den neuesten Release mit seinen Dateien.

- **Auch Vorabversionen melden** nimmt Beta- und Testversionen mit; in der Vorgabe ist es aus.
- **Passende Dateien in die Ablage laden**: Unter **Dateien nach Muster** schreibst du je Zeile ein Muster, etwa `*linux-amd64.tar.gz`. `*` steht für beliebig viele Zeichen, `?` für eines. Die Vorschau zeigt, wie viele Dateien passen. Dann wählst du den Zielordner, in den du schreiben darfst, und auf Wunsch **Je Version ein Unterordner**.
- **Den neuesten Release gleich jetzt laden** holt die Dateien schon beim Anlegen.

Bei jedem neuen Release meldet sich FerrumCloud, und die passenden Dateien liegen schon in deinem Ordner, wenn du nachsiehst.

#### Wenn keine Datei mehr passt

Benennt ein Projekt seine Dateien um, passen deine Muster plötzlich nicht mehr, und es würde still nichts geladen. Deshalb meldet FerrumCloud in diesem Fall statt der neuen Version **Keine passende Datei** mit der Version und den Namen der vorhandenen Dateien, in der Glocke und als Benachrichtigung, einmal je Release. Im Verlauf steht beim Release deutlich **Keine Datei passt zu den Mustern, nichts geladen.**, und oben im Detail ein Hinweis, solange das für den neuesten Release gilt.

- **Muster anpassen** öffnet den Dialog gleich mit der Vorschau des neuesten Releases.
- Ein Klick auf einen Dateinamen im Verlauf übernimmt ihn als Vorlage für ein neues Muster: Version und Versionsnummern werden dabei zu `*`, aus `app-1.4.0-linux-amd64.tar.gz` wird also `app-*-linux-amd64.tar.gz`. Auch in der Vorschau des Dialogs lässt sich jede noch nicht passende Datei so anklicken. Prüfe das Muster und speichere.

Hast du mehrere Muster und findet nur eines nichts, lädt FerrumCloud den Rest wie gewohnt; der Verlauf nennt dann das Muster **Ohne Treffer**. Ein Release ganz ohne Dateien gilt nicht als dieser Fall.

### Seiten vergleichen

Für die Art **Seite** gibst du die **Adresse** an. Unter **Bereich (CSS-Selektor)** kannst du den Vergleich auf einen Teil der Seite beschränken, etwa `#version` oder `main .price`. Das hält Werbung und wechselnde Teile heraus. Leer vergleicht die ganze Seite. Die **Vorschau** zeigt dir den Text, den FerrumCloud vergleichen wird.

Mit einem **Stichwort** wird es gezielter. Unter **Wann melden** wählst du **Bei jeder Änderung**, **Wenn es auftaucht** oder **Wenn es verschwindet**, etwa wenn bei einem Artikel "lieferbar" erscheint.

Jeder neue Stand wird gespeichert. In einer geöffneten Beobachtung vergleichst du unter **Stände** zwei beliebige Stände; was weggefallen ist und was neu ist, ist farbig hervorgehoben.

Seiten, die erst im Browser per JavaScript entstehen, kann FerrumCloud nicht vergleichen; es sieht nur, was der Server der Seite ausliefert.

### Abstand und Verwaltung

Unter **Prüfen** legst du fest, wie oft nachgesehen wird, von alle 15 Minuten bis täglich; in der Vorgabe stündlich. **Jetzt prüfen** sieht sofort nach, **Im Browser öffnen** zeigt die beobachtete Seite bzw. die Releases des Repositorys in einem neuen Tab (auch im Kontextmenü der Liste), **Pausieren** hält eine Beobachtung an, ohne sie zu löschen. **Im Browser öffnen**, **Jetzt prüfen**, **Bearbeiten** und **Pausieren** bzw. **Fortsetzen** stehen am Rechner auch als Symbole in jeder Zeile der Liste, vor **...**. **Duplizieren** legt eine neue Beobachtung mit denselben Einstellungen an, etwa für ein weiteres Repository mit gleichem Muster und Zielordner; du änderst dann nur noch Name und Adresse. Der **Verlauf** zeigt alle Ereignisse. Die Liste sortierst du über **Sortieren** nach letzter Änderung (Vorgabe, Ungesehene zuerst), Name, zuletzt geprüft oder Art; ein zweiter Klick kehrt die Richtung um.

Klappt eine Prüfung mehrmals hintereinander nicht, bekommst du einen Hinweis, höchstens einmal am Tag. Löschst du eine Beobachtung, bleiben bereits geladene Dateien in der Ablage.
