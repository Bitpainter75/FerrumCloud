---
title: Dokumente
description: Eingänge, Texterkennung, Regeln, Korrespondenten, Schlagworte, Speicherpfade, Ablegen, Dubletten, Massenbearbeitung, Ansichten und Mailabruf
---

# Dokumente

Papier sortiert sich in FerrumCloud fast von selbst. Du legst einen Scan in deinen Eingang, oder FerrumCloud holt Mails aus einem Ordner deines Postfachs und macht daraus ein PDF. Die Texterkennung macht alles durchsuchbar, und deine Regeln schlagen vor, von wem es kommt, welche Schlagworte passen, welches Datum es trägt und wohin es gehört. Du bestätigst mit einem Klick, und das Dokument landet in einem Ordner wie `Versicherung/2026/Auto`.

Ein Dokument ist dabei immer eine gewöhnliche Datei in einem gewöhnlichen Ordner der Ablage. Schlagworte, Korrespondent und Datum sind zusätzliche Angaben, die an der Datei hängen und beim Umbenennen und Verschieben mitwandern.

![Die Sicht Dokumente als Tabelle mit Filtern](images/docs.png)

## Was ein Dokument ist

Als Dokument gilt alles, was durch einen Eingang gekommen ist, und jede Datei, der du von Hand ein Schlagwort gibst. Fotos und andere Dateien bleiben davon unberührt.

Die Sicht **Dokumente** öffnest du über ihr Symbol in der Symbolleiste. In ihrer linken Leiste stehen:

- **Alle Dokumente**, die Tabelle über alle Ordner hinweg
- deine gespeicherten Ansichten
- deine **Eingänge** mit der Zahl neuer Dokumente
- aufklappbar **Schlagworte** und **Korrespondenten** mit der Zahl ihrer Dokumente; ein Klick zeigt genau diese Dokumente

## Eingänge

Ein Eingang ist ein gewöhnlicher Ordner. Alles, was dort ankommt, wird durchsuchbar gemacht und bekommt einen Vorschlag für Schlagworte, Korrespondent und Ablageort.

Jede Person hat einen eigenen Eingang: den Ordner **Eingang** in **Meine Dateien**. Er entsteht von selbst und bleibt privat, bis du ein Dokument ablegst. Zusätzlich kann es gemeinsame Eingänge geben, etwa für die Haushaltspost in einem gemeinsamen Bereich. Einen weiteren Eingang legst du über das Zahnrad der Sicht Dokumente unter **Eingänge** mit **Eingang hinzufügen** an; dafür brauchst du auf dem Ordner das Recht **Rechte vergeben**.

Neue Dateien landen auf jedem Weg im Eingang: hochgeladen, hineingezogen, aus dem Mailabruf, aus dem Mail-Client oder direkt auf dem NAS abgelegt. FerrumCloud nimmt PDF, JPG, PNG und TIFF an.

### Was mit einer neuen Datei passiert

1. **Texterkennung**: Gescannte PDF bekommen eine unsichtbare Textebene, damit du sie durchsuchen und Text daraus kopieren kannst. Aus Bildern entsteht ein durchsuchbares PDF. Erkannt werden in der Vorgabe Deutsch und Englisch.
2. **Datum**: FerrumCloud sucht im Text das erste plausible Datum, etwa `31.12.2026`, `2026-12-31` oder `31. Dezember 2026`, und schlägt es als Dokumentdatum vor.
3. **Regeln**: Die erste passende Regel schlägt Korrespondent, Schlagworte, Titel und Speicherpfad vor.
4. **Hinweis**: Alle, die den Eingang lesen dürfen, bekommen einen Hinweis in der Glocke und, wenn eingeschaltet, auf dem Handy.

Solange die Erkennung läuft, steht am Dokument **Text wird erkannt...**. Schlägt sie fehl, versuchst du es mit **Erneut versuchen** noch einmal.

### Sortieren im Eingang

Ein Klick auf einen Eingang zeigt seine neuen Dokumente als Karten. Jede Karte hat links eine Vorschau und rechts die Angaben: Titel, Korrespondent, Datum, Schlagworte und Speicherpfad, jeweils vorbelegt mit dem **Vorschlag**.

![Ein Eingang mit Karten und Vorschlägen](images/docs-inbox.png)

Prüfe die Angaben, korrigiere, was nicht stimmt, und klicke auf **Ablegen**. Erst dann wird das Dokument verschoben; vorher bleibt es im Eingang, auch wenn eine Regel gepasst hat. **Später** lässt es für den Moment liegen.

- Einen **Korrespondenten** wählst du aus der Liste oder tippst einen neuen Namen und legst ihn mit **Korrespondent "..." anlegen** an.
- Ein **Schlagwort** fügst du genauso hinzu. **Privates Schlagwort "..." anlegen** macht eines, das nur du siehst.
- Ändert sich der **Titel**, heißt die Datei danach wie der Titel.

> **Tipp:** Aus jeder Karte legst du mit **Termin** gleich einen verknüpften Termin im Kalender an, etwa für die Frist einer Rechnung.

## Speicherpfade

Abgelegt wird immer über einen Speicherpfad. Er legt den ganzen Ablageort fest, samt Dateiname, zum Beispiel:

```
Anna/{{ correspondent }}/{{ created_year }}/{{ title }}
```

Schrägstriche trennen Ordner, das letzte Glied ist der Dateiname, die Endung der Datei bleibt. Leere Angaben werden zu `none`. Ist ein Name im Ziel schon vergeben, bekommt das neue Dokument "(2)" angehängt; überschrieben wird nie etwas.

![Der Dialog Speicherpfade mit Vorlage und Vorschau](images/docs-storagepaths.png)

Speicherpfade legst du über das Zahnrad unter **Speicherpfade** mit **Speicherpfad anlegen** an. Im Dialog fügst du Platzhalter mit einem Klick ein und siehst unter **Vorschau** sofort, wo ein Beispieldokument landen würde. Unter **Bereich** wählst du einen festen Bereich oder **Bereich des Dokuments**.

| Platzhalter | Bedeutung |
|---|---|
| `{{ correspondent }}` oder `{correspondent}` | Korrespondent |
| `{{ title }}` oder `{title}` | Titel |
| `{{ created_year }}`, `{{ created_month }}`, `{{ created_day }}` | Jahr, Monat, Tag des Dokumentdatums |
| `{year}`, `{month}`, `{day}` | Kurzformen dafür |
| `{{ created_month_name }}` | Monatsname |
| `{{ added_year }}`, `{{ added_month }}`, `{{ added_day }}` | Wann das Dokument eingegangen ist |
| `{{ tag_list }}` | Die gemeinsamen Schlagworte, mit Komma |
| `{{ owner_username }}` | Besitzer des persönlichen Bereichs |
| `{{ original_name }}` oder `{filename}` | Ursprünglicher Dateiname |

Welcher Speicherpfad gilt, ergibt sich in dieser Reihenfolge: der am Dokument gewählte, der Vorschlag einer Regel, der am Korrespondenten hinterlegte, der am ersten Schlagwort hinterlegte. Steht im Feld **Automatisch: ...**, siehst du, welcher es geworden ist. Darfst du überhaupt nur einen einzigen Speicherpfad verwenden, nimmt FerrumCloud ihn ohne Nachfrage.

### Dokumente ziehen mit

Das Schöne an Speicherpfaden: ein abgelegtes Dokument bleibt an dem Ort, den seine Angaben ergeben. Änderst du später den Korrespondenten, den Titel, das Datum, die Schlagworte oder den Speicherpfad eines Dokuments, wird es sofort verschoben oder umbenannt. Änderst du die Vorlage eines Speicherpfads oder den Namen eines Korrespondenten, zeigt dir FerrumCloud vorher, wie viele Dokumente betroffen sind, mit einem Beispiel, und verschiebt sie dann im Hintergrund.

Verschiebst du ein Dokument dagegen von Hand an einen anderen Ort, bleibt es dort.

## Regeln

Regeln schauen sich neue Dokumente an und machen Vorschläge. Abgelegt wird nichts ohne deine Bestätigung. Du verwaltest sie über das Zahnrad unter **Regeln**.

![Der Dialog Regeln mit Bedingungen und Vorschlag](images/docs-rules.png)

Eine Regel hat zwei Teile. Unter **Wenn** stehen die Bedingungen:

- **Text enthält** und **Dateiname enthält**, jeweils mit einer **Art der Bedingung**: **enthält Wörter** (Wörter mit Komma getrennt), **genauer Ausdruck** (genau dieser Text, Zeilenumbrüche zählen wie Leerzeichen) oder **regulärer Ausdruck** (etwa `Kundennummer \d{6}`)
- **Absender ist (nur Mails)**: eine Adresse oder Domain wie `stadtwerke.de`; gilt nur für Dokumente aus dem Mailabruf

Dazu wählst du, ob **Eine Bedingung genügt** oder **Alle Bedingungen müssen passen**.

Unter **Dann vorschlagen** legst du Korrespondent, Schlagworte, Titel und Speicherpfad fest. Mit **Regel testen** probierst du die Regel an einem vorhandenen Dokument aus und siehst sofort, ob sie passt.

Regeln gehören dir. Administratoren können zusätzlich gemeinsame Regeln anlegen, die für alle gelten.

## Korrespondenten und Schlagworte

Über das Zahnrad verwaltest du **Schlagworte** und **Korrespondenten**. Schlagworte gibt es in zwei Sorten: **Gemeinsame Schlagworte** für alle, und **Meine privaten Schlagworte**, die nur du siehst. Jedes Schlagwort hat eine Farbe. Korrespondenten und Schlagworten kannst du einen Speicherpfad als Vorgabe mitgeben.

Neue Schlagworte und Korrespondenten darf jeder anlegen. Gemeinsame umbenennen oder löschen dürfen nur Administratoren. Löschst du einen Korrespondenten, bleiben die Dokumente, nur die Zuordnung geht.

## Die Tabelle

Unter **Alle Dokumente** stehen alle Dokumente, die du lesen darfst, gleich in welchem Ordner. Oben filterst du nach **Status** (**Im Eingang** oder **Abgelegt**), Korrespondent, Schlagworten und **Zeitraum** (**Dieses Jahr**, **Letztes Jahr**, **Letzte 30 Tage** oder **Eigener Zeitraum**). **Nur Dubletten** zeigt Dokumente, deren Inhalt es schon gibt. **Filter zurücksetzen** räumt alles wieder ab.

Unter **Darstellung** wechselst du zwischen **Tabelle** und **Kacheln** mit großem Vorschaubild; die **Kachelgröße** ist **Klein**, **Mittel**, **Groß** oder **Sehr groß**. Die Vorschaubilder laden in der Schärfe, die zur Kachel und zum Bildschirm passt, auf dem Handy und auf hochauflösenden Bildschirmen also schärfer. Ein Klick auf einen Spaltenkopf sortiert. Die Detailleiste rechts zeigt alle Angaben des gewählten Dokuments und lässt dich sie ändern.

Wie in der Ablage wählt ein Klick aus, ein Doppelklick oder **Öffnen** öffnet das Dokument.

### Mehrere Dokumente auf einmal

Hast du mehrere Dokumente ausgewählt, bietet die Aktionsleiste:

| Aktion | Was sie tut |
|---|---|
| **Schlagworte** | Schlagworte hinzufügen; die vorhandenen bleiben |
| **Schlagworte entfernen** | Nur diese Schlagworte entfernen |
| **Korrespondent** | Korrespondent setzen oder entfernen |
| **Datum** | Dokumentdatum setzen oder entfernen |
| **Speicherpfad** | Speicherpfad setzen; abgelegte Dokumente ziehen sofort um |
| **Ablegen** | Dokumente aus dem Eingang ablegen, mit ihrem Speicherpfad |
| **Texterkennung erneut** | Erkennung und Vorschlag noch einmal laufen lassen |
| **Löschen** | In den Papierkorb |

### Gespeicherte Ansichten

Eine Kombination aus Filtern, Sortierung und Darstellung, die du oft brauchst, speicherst du über **Ansichten** mit **Ansicht speichern**. Sie erscheint dann auf Wunsch in der linken Leiste mit der Zahl ihrer Treffer. Änderst du später die Filter, fragt FerrumCloud **Filter geändert: Ansicht aktualisieren?**. Unter **Ansichten verwalten** benennst du Ansichten um, sortierst sie und legst fest, welche **In der Leiste** stehen. Gespeicherte Ansichten sind privat.

## Dubletten

Bevor die Texterkennung beginnt, vergleicht FerrumCloud den Inhalt einer neuen Datei mit den vorhandenen Dokumenten. Gibt es denselben Inhalt schon, trägt die Karte das Kennzeichen **Dublette** mit **Vorhandenes öffnen** und **Dublette löschen**. Legst du sie trotzdem ab, fragt FerrumCloud noch einmal nach.

## Mails in den Eingang

FerrumCloud kann Mails aus einem Ordner deines Postfachs abholen und daraus PDF machen, die dem Original so nah wie möglich kommen: mit Kopf (Von, An, Cc, Datum, Betreff), Tabellen, Farben und eingebetteten Bildern. Alle Anhänge landen als eigene Dateien daneben im Eingang.

Postfächer verwaltest du über das Zahnrad unter **Postfächer** (oder in Mail unter **Postfächer verwalten**, es ist derselbe Dialog). Für den Abruf wichtig sind:

| Feld | Bedeutung |
|---|---|
| **IMAP-Server**, **Port**, **Verschlüsselung**, **Benutzername**, **Kennwort** | Der Zugang zu deinem Postfach |
| **Automatisch in den Eingang abrufen** | Schaltet den Abruf ein |
| **Abzurufender Ordner** | Nur Mails aus diesem Ordner werden geholt, in der Vorgabe `Consume` |
| **Nach dem Abruf** | **In einen anderen Ordner verschieben** (Vorgabe `Consume/Erledigt`), **Als gelesen markieren und behalten** oder **Löschen (nur wenn etwas abgelegt wurde)** |
| **Ablegen im Eingang** | **Mein Eingang** oder ein gemeinsamer Eingang |
| **Bilder aus dem Internet laden** | Damit sieht das PDF aus wie die Mail; der Absender kann dann bemerken, dass sie geöffnet wurde |

Mit **Verbindung testen** prüfst du den Zugang, **Jetzt abrufen** holt sofort. Sonst ruft FerrumCloud alle 10 Minuten ab. Klappt der Abruf nicht, bekommst du höchstens einmal je Stunde einen Hinweis.

> **Tipp:** Lege dir bei deinem Mailanbieter eine Filterregel an, die Rechnungen bestimmter Absender gleich in den Ordner `Consume` verschiebt. Dann landen sie ganz ohne dein Zutun im Eingang, und mit der Bedingung **Absender ist** in einer Regel bekommen sie auch gleich den richtigen Korrespondenten.

Kennwörter speichert FerrumCloud verschlüsselt, und sie verlassen den Server nie. Jede Person sieht und ändert nur ihre eigenen Postfächer, auch Administratoren.
