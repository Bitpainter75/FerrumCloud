---
title: Dokumente
description: Eingänge, Texterkennung, Regeln, Korrespondenten, Dokumententypen, Schlagworte, Speicherpfade, Zugriff über Kategorien, Ablegen, Dubletten, Detailleiste, Massenbearbeitung, Ansichten und Mailabruf
---

# Dokumente

Papier sortiert sich in FerrumNix fast von selbst. Du legst einen Scan in deinen Eingang, oder FerrumNix holt Mails aus einem Ordner deines Postfachs und macht daraus ein PDF. Die Texterkennung macht alles durchsuchbar, und deine Regeln schlagen vor, von wem es kommt, welche Schlagworte passen, welches Datum es trägt und wohin es gehört. Du bestätigst mit einem Klick, und das Dokument landet in einem Ordner wie `Versicherung/2026/Auto`.

Ein Dokument ist dabei immer eine gewöhnliche Datei in einem gewöhnlichen Ordner der Ablage. Schlagworte, Korrespondent, Dokumententyp und Datum sind zusätzliche Angaben, die an der Datei hängen und beim Umbenennen und Verschieben mitwandern.

![Die Sicht Dokumente als Tabelle mit Filtern](images/docs.png)

## Was ein Dokument ist

Als Dokument gilt alles, was durch einen Eingang gekommen ist, und jede Datei, der du von Hand ein Schlagwort gibst. Fotos und andere Dateien bleiben davon unberührt.

Die Sicht **Dokumente** öffnest du über ihr Symbol in der Symbolleiste. In ihrer linken Leiste stehen:

- **Alle Dokumente**, die Tabelle über alle Ordner hinweg
- deine gespeicherten Ansichten
- deine **Eingänge** mit der Zahl neuer Dokumente
- aufklappbar **Schlagworte**, **Korrespondenten** und **Dokumententypen** mit der Zahl ihrer Dokumente; ein Klick zeigt genau diese Dokumente
- aufklappbar **Verwalten** mit je einer Seite für Korrespondenten, Schlagworte, Dokumententypen, Speicherpfade, Regeln, Eingänge, Postfächer und Ansichten (siehe [Verwalten](#verwalten))

## Eingänge

Ein Eingang ist ein gewöhnlicher Ordner. Alles, was dort ankommt, wird durchsuchbar gemacht und bekommt einen Vorschlag für Schlagworte, Korrespondent und Ablageort.

Jede Person hat einen eigenen Eingang: den Ordner **Eingang** in **Meine Dateien**. Er entsteht von selbst und bleibt privat, bis du ein Dokument ablegst. Zusätzlich kann es gemeinsame Eingänge geben, etwa für die Haushaltspost in einem gemeinsamen Bereich. Einen weiteren Eingang legst du unter **Verwalten**, **Eingänge** mit **Eingang hinzufügen** an; dafür brauchst du auf dem Ordner das Recht **Rechte vergeben**.

Neue Dateien landen auf jedem Weg im Eingang: hochgeladen, hineingezogen, aus dem Mailabruf, aus dem Mail-Client oder direkt auf dem NAS abgelegt. FerrumNix nimmt an:

- **PDF**
- **Bilder**: JPG, PNG und TIFF, dazu HEIC und HEIF (Fotos vom iPhone), AVIF, WebP, BMP und GIF (bei bewegten GIF das erste Bild). Diese weiteren Formate wandelt FerrumNix vor der Texterkennung um, gedreht so, wie das Foto aufgenommen wurde.
- **Office- und Textdateien**: DOCX, XLSX, PPTX, ODT, ODS, ODP, RTF sowie TXT, CSV, TSV, Markdown (MD), JSON, XML und LOG. Sie bringen ihren Text selbst mit, brauchen keine Texterkennung und bleiben, wie sie sind; Datum, Regeln und Suche arbeiten mit ihrem Text.

### Was mit einer neuen Datei passiert

1. **Texterkennung**: Gescannte PDF bekommen eine unsichtbare Textebene, damit du sie durchsuchen und Text daraus kopieren kannst. Aus Bildern entsteht ein durchsuchbares PDF daneben, das Bild selbst geht in den Papierkorb (gelöscht vom System). Erkannt werden in der Vorgabe Deutsch und Englisch. Office- und Textdateien überspringen diesen Schritt.
2. **Datum**: FerrumNix sucht im Text das erste plausible Datum, etwa `31.12.2026`, `2026-12-31` oder `31. Dezember 2026`, und schlägt es als Dokumentdatum vor.
3. **Regeln**: Die erste passende Regel schlägt Korrespondent, Dokumententyp, Schlagworte, Titel und Speicherpfad vor.
4. **Hinweis**: Alle, die den Eingang lesen dürfen, bekommen einen Hinweis in der Glocke und, wenn eingeschaltet, auf dem Handy.

Solange die Erkennung läuft, steht am Dokument **Text wird erkannt...**.

### Wenn die Texterkennung fehlschlägt

Klappt die Erkennung nicht, bleibt die Datei, wie sie war, und das Dokument wartet trotzdem im Eingang. Karte und Detailleiste zeigen dann **Texterkennung fehlgeschlagen** mit dem Grund, etwa "Das PDF ist verschlüsselt.", "Hat länger als 10 Minuten gedauert.", "Das Bild ließ sich für die Texterkennung nicht umwandeln (Format nicht unterstützt oder Datei beschädigt)." oder "Sprachdaten der Texterkennung fehlen.". Unter **Meldung des Programms** klappst du die genaue Zeile der Texterkennung auf; sie hilft, wenn du den Fehler deiner Administration meldest. Derselbe Grund steht im Hinweis in der Glocke.

Mit **Erneut versuchen** läuft die Erkennung sofort noch einmal, etwa nachdem du ein verschlüsseltes PDF entsperrt oder die Seiten im PDF-Editor bearbeitet hast. Was du an der Karte schon eingetragen hast (Titel, Korrespondent, Datum, Schlagworte), bleibt dabei stehen; nur der Vorschlag wird neu berechnet. Auch ein bereits abgelegtes Dokument ohne Text lässt sich so erneut versuchen; dann läuft nur die Erkennung, und es bleibt, wo es ist. In der Tabelle tragen solche Dokumente das Kennzeichen **Ohne Text**, und der Filter **Texterkennung fehlgeschlagen** zeigt sie alle.

### Sortieren im Eingang

Ein Klick auf einen Eingang zeigt seine neuen Dokumente als Karten. Jede Karte hat links eine Vorschau und rechts die Angaben: Titel, Korrespondent, Datum, Dokumententyp, Schlagworte und Speicherpfad, jeweils vorbelegt mit dem **Vorschlag**.

![Ein Eingang mit Karten und Vorschlägen](images/docs-inbox.png)

Prüfe die Angaben, korrigiere, was nicht stimmt, und klicke auf **Ablegen**. Unter dem Speicherpfad steht **Wird abgelegt unter:** mit Bereich, Ordner und Dateiname, die sich aus den Angaben der Karte ergeben; ändern sich die Angaben, zieht die Zeile sofort mit. Ist der Name schon belegt, steht der hochgezählte Name dort, etwa "Rechnung (2).pdf". Erst dann wird das Dokument verschoben; vorher bleibt es im Eingang, auch wenn eine Regel gepasst hat. **Später** lässt es für den Moment liegen.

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

![Ein Speicherpfad mit Vorlage und Vorschau](images/docs-storagepaths.png)

Speicherpfade legst du unter **Verwalten**, **Speicherpfade** mit **Speicherpfad anlegen** an. Im Dialog fügst du Platzhalter mit einem Klick ein und siehst unter **Vorschau** sofort, wo ein Beispieldokument landen würde. Unter **Bereich** wählst du einen festen Bereich oder **Bereich des Dokuments**.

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
| `{{ document_type }}` | Dokumententyp |

Welcher Speicherpfad gilt, ergibt sich in dieser Reihenfolge: der am Dokument gewählte, der Vorschlag einer Regel, der am Korrespondenten hinterlegte, der am Dokumententyp hinterlegte, der am ersten Schlagwort hinterlegte. Steht im Feld **Automatisch: ...**, siehst du, welcher es geworden ist. Darfst du überhaupt nur einen einzigen Speicherpfad verwenden, nimmt FerrumNix ihn ohne Nachfrage.

### Gemeinsam oder privat

Speicherpfade gibt es wie Schlagworte in zwei Sorten. **Gemeinsame** sehen und verwenden alle; nur sie lassen sich an Korrespondenten, Dokumententypen, gemeinsamen Schlagworten und gemeinsamen Regeln als Vorgabe hinterlegen und für **Zugriff vergeben** nutzen. **Private** sieht nur ihr Besitzer; er kann sie an seinen Dokumenten, privaten Schlagworten und eigenen Regeln wählen. Gibt es noch keinen gemeinsamen Speicherpfad, steht in der Spalte **Speicherpfad als Vorgabe** und im Regel-Dialog statt einer leeren Liste **Nur gemeinsame Speicherpfade möglich**, mit einem Link zu den Speicherpfaden.

Konten ohne Verwaltungsrechte legen nur private Speicherpfade an. Ein Administrator schaltet beim Bearbeiten mit dem Kästchen **privat** um: Aus einem eigenen privaten Speicherpfad wird ein gemeinsamer, der danach allen gehört. Umgekehrt wird ein gemeinsamer nur dann privat, wenn ihn nichts anderes mehr nutzt, also kein Korrespondent, Dokumententyp, fremdes Schlagwort, fremde oder gemeinsame Regel, kein Zugriff und kein Dokument außerhalb deines eigenen Bereichs. Sonst nennt FerrumNix, was ihn noch nutzt; löse diese Verweise zuerst.

### Dokumente ziehen mit

Das Schöne an Speicherpfaden: ein abgelegtes Dokument bleibt an dem Ort, den seine Angaben ergeben. Änderst du später den Korrespondenten, den Dokumententyp, den Titel, das Datum, die Schlagworte oder den Speicherpfad eines Dokuments, wird es sofort verschoben oder umbenannt. Änderst du die Vorlage eines Speicherpfads oder den Namen eines Korrespondenten oder Dokumententyps, zeigt dir FerrumNix vorher, wie viele Dokumente betroffen sind, mit einem Beispiel, und verschiebt sie dann im Hintergrund.

Verschiebst du ein Dokument dagegen von Hand an einen anderen Ort, bleibt es dort.

## Regeln

Regeln schauen sich neue Dokumente an und machen Vorschläge. Abgelegt wird nichts ohne deine Bestätigung. Du verwaltest sie unter **Verwalten**, **Regeln**: die Tabelle zeigt je Regel, ob sie **Aktiv** ist, ihre Bedingungen und was sie vorschlägt. **Neue Regel** oder der Stift öffnen das Formular.

![Eine Regel mit Bedingungen und Vorschlag](images/docs-rules.png)

Eine Regel hat zwei Teile. Unter **Wenn** stehen die Bedingungen:

- **Text enthält** und **Dateiname enthält**, jeweils mit einer **Art der Bedingung**: **enthält Wörter** (Wörter mit Komma getrennt), **genauer Ausdruck** (genau dieser Text, Zeilenumbrüche zählen wie Leerzeichen) oder **regulärer Ausdruck** (etwa `Kundennummer \d{6}`)
- **Absender ist (nur Mails)**: eine Adresse oder Domain wie `stadtwerke.de`; gilt nur für Dokumente aus dem Mailabruf

Dazu wählst du, ob **Eine Bedingung genügt** oder **Alle Bedingungen müssen passen**.

Unter **Dann vorschlagen** legst du Korrespondent, Dokumententyp, Schlagworte, Titel und Speicherpfad fest. Mit **Regel testen** probierst du die Regel an einem vorhandenen Dokument aus und siehst sofort, ob sie passt.

Regeln gehören dir. Administratoren können zusätzlich gemeinsame Regeln anlegen, die für alle gelten.

## Verwalten

Alles, was die Dokumente ordnet, hat in der linken Leiste unter **Verwalten** eine eigene Seite: **Korrespondenten**, **Schlagworte**, **Dokumententypen**, **Speicherpfade**, **Regeln**, **Eingänge**, **Postfächer** und **Ansichten**. Jede Seite hat oben die gewohnte Leiste mit **Neu**, dem Namen der Seite, **Sortieren** und **Aktualisieren**. Das Suchfeld oben in der Leiste sucht auf der offenen Seite.

![Die Seite Korrespondenten unter Verwalten](images/docs-manage.png)

Die Tabelle zeigt je Eintrag den Namen, die Zahl der **Dokumente**, den **Speicherpfad als Vorgabe** und für Administratoren, wie viele Konten und Gruppen **Zugriff** haben. Den Namen änderst du direkt in der Zeile, ebenso die Vorgabe für den Speicherpfad. Am Ende jeder Zeile stehen:

| Knopf | Was er tut |
|---|---|
| **Dokumente zeigen** | Öffnet die Tabelle, gefiltert auf diesen Eintrag |
| **Zugriff vergeben** | Wer die Dokumente dieses Eintrags sehen und bearbeiten darf (nur Administratoren) |
| **Löschen** | Nach Rückfrage; die Dokumente bleiben, nur die Zuordnung geht |

Auf dem Handy werden die Tabellen zu Listen.

### Korrespondenten, Schlagworte und Dokumententypen

Ein **Korrespondent** sagt, von wem ein Dokument kommt, ein **Dokumententyp**, was es ist: etwa Rechnung, Angebot, Information oder E-Mail. Schlagworte ergänzen beides frei. Allen dreien kannst du einen Speicherpfad als Vorgabe mitgeben, damit etwa alle Rechnungen von selbst im richtigen Ordner landen.

Schlagworte gibt es in zwei Sorten: gemeinsame für alle und private, die nur du siehst. **Neu** fragt deshalb bei Schlagworten nach **Gemeinsames Schlagwort** oder **Privates Schlagwort**. Jedes Schlagwort hat eine Farbe, die du in der Zeile änderst.

Neue Korrespondenten, Schlagworte und Dokumententypen darf jeder anlegen. Gemeinsame umbenennen oder löschen dürfen nur Administratoren.

### Zugriff über Kategorien

Wer welche Dokumente sieht, regelt in der Sicht Dokumente nicht der Ordner, sondern die Kategorie: Korrespondent, Dokumententyp, gemeinsames Schlagwort oder gemeinsamer Speicherpfad. Ein Administrator klickt dazu in der Zeile auf **Zugriff vergeben** und trägt Konten oder Gruppen ein, jeweils mit **Lesen** oder **Bearbeiten**.

![Der Dialog Zugriff mit Konten, Gruppen und Stufen](images/docs-grants.png)

- **Lesen** zeigt alle Dokumente dieser Kategorie in der Tabelle, auch wenn ihr Ordner für das Konto gar nicht sichtbar ist.
- **Bearbeiten** erlaubt zusätzlich, Angaben zu ändern und Dokumente abzulegen.
- Administratoren sehen immer alle Dokumente.
- Private Schlagworte und private Speicherpfade haben keine Rechte.

So gibst du etwa der Gruppe "Familie" Zugriff auf den Dokumententyp **Rechnung**, ohne ihr deinen ganzen Ordner zu öffnen. In der Detailleiste eines Dokuments sehen Administratoren unter **Zugriff**, über welche Kategorien sie es freigeben können; ein Klick führt zur passenden Seite.

## Die Tabelle

Unter **Alle Dokumente** stehen alle Dokumente, auf die du über ihre Kategorien Zugriff hast, gleich in welchem Ordner. Oben filterst du nach **Status** (**Im Eingang** oder **Abgelegt**), Korrespondent, Dokumententyp, Schlagworten und **Zeitraum** (**Dieses Jahr**, **Letztes Jahr**, **Letzte 30 Tage** oder **Eigener Zeitraum**). **Nur Dubletten** zeigt Dokumente, deren Inhalt es schon gibt, **Texterkennung fehlgeschlagen** Dokumente ohne erkannten Text. **Filter zurücksetzen** räumt alles wieder ab.

Die Werkzeuge stehen rechts in der Leiste, am Rechner mit breitem Fenster oben in der Kopfleiste, sonst über der Tabelle: **Aktualisieren**, **Details**, **Ansichten**, **Ansicht** und **Sortieren**. Unter **Ansicht** wechselst du zwischen **Tabelle** und **Kacheln** mit großem Vorschaubild; bei Kacheln wählst du dort auch die **Kachelgröße**: **Klein**, **Mittel**, **Groß** oder **Sehr groß**. Die Vorschaubilder laden in der Schärfe, die zur Kachel und zum Bildschirm passt, auf dem Handy und auf hochauflösenden Bildschirmen also schärfer. **Sortieren** ordnet nach Titel, Korrespondent oder Datum, ein Klick auf einen Spaltenkopf ebenso. Die Detailleiste rechts zeigt alle Angaben des gewählten Dokuments und lässt dich sie ändern (siehe unten).

Wie in der Ablage wählt ein Klick aus, ein Doppelklick oder **Öffnen** öffnet das Dokument.

### Die Detailleiste

Wählst du genau ein Dokument aus, zeigt die Detailleiste rechts sein Vorschaubild und seine Angaben: Status, Größe, wann es eingegangen und abgelegt wurde, und wo es liegt. Ist es eine Dublette, steht das dabei, mit **Vorhandenes öffnen**. Darunter änderst du Titel, Korrespondent, Dokumententyp, Datum, Schlagworte und Speicherpfad direkt; jede Änderung wird sofort gespeichert und erscheint gleich in der Tabelle. Ohne das Recht Bearbeiten sind die Felder nur zu lesen. Ist die Texterkennung fehlgeschlagen, steht hier der Grund, mit **Erneut versuchen**.

Die Knöpfe **Öffnen**, **Herunterladen**, **Im Ordner zeigen**, **Termin zu diesem Dokument anlegen**, **Offline verfügbar**, **Link teilen** und **Per Mail senden** wirken auf dieses Dokument. Administratoren sehen unter **Zugriff** die Kategorien, über die sie es freigeben können.

Die Leiste gibt es unter **Alle Dokumente**, in gespeicherten Ansichten, in gefilterten Listen aus der linken Leiste und in Eingängen in der Darstellung **Kacheln**. Der Knopf **Details** oben blendet sie ein und aus, FerrumNix merkt sich die Wahl. Die Breite ziehst du am linken Rand der Leiste. Bei mehreren ausgewählten Dokumenten nennt sie nur deren Zahl; geändert wird dann über die Aktionsleiste. Auf dem Handy erscheint die Leiste als Blatt von unten, sobald du ein Dokument auswählst und **Details** eingeschaltet ist.

### Mehrere Dokumente auf einmal

Hast du mehrere Dokumente ausgewählt, bietet die Aktionsleiste:

| Aktion | Was sie tut |
|---|---|
| **Schlagworte** | Schlagworte hinzufügen; die vorhandenen bleiben |
| **Schlagworte entfernen** | Nur diese Schlagworte entfernen |
| **Korrespondent** | Korrespondent setzen oder entfernen |
| **Dokumententyp** | Dokumententyp setzen oder entfernen |
| **Datum** | Dokumentdatum setzen oder entfernen |
| **Speicherpfad** | Speicherpfad setzen; abgelegte Dokumente ziehen sofort um |
| **Ablegen** | Dokumente aus dem Eingang ablegen, mit ihrem Speicherpfad; der Dialog zeigt am ersten Dokument, wohin es geht |
| **Texterkennung erneut** | Erkennung und Vorschlag noch einmal laufen lassen; bei abgelegten Dokumenten ohne Text nur die Erkennung |
| **Link teilen** | Nur bei genau einem Dokument: einen Freigabelink anlegen (siehe unten) |
| **Per Mail senden** | Ein neues Schreiben im Mail-Client mit den Dokumenten als Anhang |
| **Löschen** | In den Papierkorb |

### Teilen und per Mail senden

Ein Dokument teilst du direkt aus der Sicht Dokumente mit Leuten ohne Konto: **Link teilen** in der Detailleiste, in der Aktionsleiste (bei genau einem Dokument) oder in der Kopfleiste des Betrachters öffnet denselben Dialog wie in der Ablage, mit Gültigkeit, Kennwort und **Herunterladen erlauben**. Dafür genügt das Recht **Bearbeiten** am Dokument, ein Recht am Ordner brauchst du nicht. Der Link gilt, solange du das Dokument noch lesen darfst; verlierst du das Recht an seiner Kategorie oder wird das Dokument gelöscht, endet er. Verschiebt oder benennt jemand das Dokument um, zieht der Link mit. Alle Links stehen unter **Meine Freigaben**.

**Per Mail senden** (Detailleiste, Aktionsleiste, Betrachter) öffnet ein neues Schreiben im Mail-Client mit den gewählten Dokumenten als Anhang. Den Knopf gibt es, sobald eines deiner Postfächer Mails senden kann. Hier genügt das Recht **Lesen**.

### Gespeicherte Ansichten

Eine Kombination aus Filtern, Sortierung und Darstellung, die du oft brauchst, speicherst du über **Ansichten** mit **Ansicht speichern**. Sie erscheint dann auf Wunsch in der linken Leiste mit der Zahl ihrer Treffer. Änderst du später die Filter, fragt FerrumNix **Filter geändert: Ansicht aktualisieren?**. Unter **Verwalten**, **Ansichten** (oder **Ansichten verwalten** im Menü **Ansichten**) benennst du Ansichten um, sortierst sie und legst fest, welche **In der Leiste** stehen. Gespeicherte Ansichten sind privat.

## Dubletten

Bevor die Texterkennung beginnt, vergleicht FerrumNix den Inhalt einer neuen Datei mit den vorhandenen Dokumenten. Gibt es denselben Inhalt schon, trägt die Karte das Kennzeichen **Dublette** mit **Vorhandenes öffnen** und **Dublette löschen**. Legst du sie trotzdem ab, fragt FerrumNix noch einmal nach.

## Mails in den Eingang

FerrumNix kann Mails aus einem Ordner deines Postfachs abholen und daraus PDF machen, die dem Original so nah wie möglich kommen: mit Kopf (Von, An, Cc, Datum, Betreff), Tabellen, Farben und eingebetteten Bildern. Alle Anhänge landen als eigene Dateien daneben im Eingang.

Postfächer verwaltest du unter **Verwalten**, **Postfächer** (oder in Mail unter **Postfächer verwalten**, es ist derselbe Inhalt). Für den Abruf wichtig sind:

| Feld | Bedeutung |
|---|---|
| **IMAP-Server**, **Port**, **Verschlüsselung**, **Benutzername**, **Kennwort** | Der Zugang zu deinem Postfach |
| **Automatisch in den Eingang abrufen** | Schaltet den Abruf ein |
| **Abzurufender Ordner** | Nur Mails aus diesem Ordner werden geholt, in der Vorgabe `Consume` |
| **Nach dem Abruf** | **In einen anderen Ordner verschieben** (Vorgabe `Consume/Erledigt`), **Als gelesen markieren und behalten** oder **Löschen (nur wenn etwas abgelegt wurde)** |
| **Ablegen im Eingang** | **Mein Eingang** oder ein gemeinsamer Eingang |
| **Bilder aus dem Internet laden** | Damit sieht das PDF aus wie die Mail; der Absender kann dann bemerken, dass sie geöffnet wurde |

Mit **Verbindung testen** prüfst du den Zugang, **Jetzt abrufen** holt sofort. Kann der Mailserver neue Mails melden (IMAP IDLE, das können die meisten), holt FerrumNix sie sofort ab, sobald sie im Ordner ankommen; sonst alle 10 Minuten. Klappt der Abruf nicht, bekommst du höchstens einmal je Stunde einen Hinweis.

> **Tipp:** Lege dir bei deinem Mailanbieter eine Filterregel an, die Rechnungen bestimmter Absender gleich in den Ordner `Consume` verschiebt. Dann landen sie ganz ohne dein Zutun im Eingang, und mit der Bedingung **Absender ist** in einer Regel bekommen sie auch gleich den richtigen Korrespondenten.

Kennwörter speichert FerrumNix verschlüsselt, und sie verlassen den Server nie. Jede Person sieht und ändert nur ihre eigenen Postfächer, auch Administratoren.
