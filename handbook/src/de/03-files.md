---
title: Die Ablage
nav: Die Ablage
description: Bereiche, Ordner, Hochladen, Ansichten, Reiter, zwei Fenster, Betrachter, Bildeditor, PDF-Editor, Archive, Teilen, Rechte, Versionen, Papierkorb und Suche
---

# Die Ablage

Die Ablage ist das Herz von FerrumCloud und die Startseite nach der Anmeldung. Hier liegen deine Dateien in gewöhnlichen Ordnern, genau so, wie sie auch auf der Platte liegen. Dokumente und Wiki-Seiten sind nichts anderes als Dateien in diesen Ordnern; die Sichten **Dokumente** und **Wikis** zeigen sie dir nur auf ihre eigene Weise.

![Die Ablage mit Ordnerbaum, Liste und Detailleiste](images/files.png)

## Bereiche

Die Ablage ist in Bereiche gegliedert. Du siehst sie in der linken Leiste:

- **Meine Dateien** ist dein persönlicher Bereich. Darin darfst du alles, und niemand sonst sieht ihn, solange du nichts teilst. Auch Administratoren sehen ihn nur, wenn du es ihnen erlaubst.
- **Gemeinsame Bereiche** gehören niemandem allein, etwa ein Bereich "Familie" für Haushaltspost und Urlaubsfotos. Wer was darin darf, legt ein Administrator fest.
- **Serverordner** sind vorhandene Ordner des Servers, etwa Freigaben des NAS, die ein Administrator eingebunden hat. Die Dateien bleiben dort, wo sie sind.
- Ordner, die dir jemand anderes freigegeben hat, erscheinen ebenfalls in der Leiste.

Unter den Ordnern folgen **Meine Freigaben** und der **Papierkorb**. Die Verwaltung der Bereiche und das Backup finden Administratoren unter **Einstellungen** (siehe [Verwaltung](12-administration.html#bereiche-und-zugriff)). Danach kommen **Dokumente** mit Eingängen, Schlagworten und Korrespondenten und ganz unten der **Speicher**: wie viel Platz belegt ist und wie viel davon deine eigenen Dateien brauchen.

## Ordner und Dateien

Ein Klick auf einen Ordner im Baum oder in der Liste öffnet ihn. Die Brotkrumen über der Liste zeigen dir, wo du bist; ein Klick auf einen Teil davon springt dorthin.

### Neu und Hochladen

Der Knopf **Neu** links in der Leiste oben bietet:

| Eintrag | Was er tut |
|---|---|
| **Dateien hochladen** | Wählt Dateien von deinem Gerät aus |
| **Ordner hochladen** | Lädt einen ganzen Ordner samt Unterordnern hoch |
| **Neuer Ordner** | Legt einen leeren Ordner an |
| **Neue Markdown-Datei** | Legt eine Notiz an und öffnet sie im Editor |
| **Neues Textdokument** | Legt ein leeres Textdokument (DOCX) an und öffnet es im Editor für Textdokumente |
| **Neue Tabelle** | Legt eine leere Tabelle (XLSX) an und öffnet sie im Tabelleneditor |

Am schnellsten lädst du hoch, indem du Dateien aus deinem Dateimanager in das Fenster ziehst. Über einem Ordner losgelassen, landen sie in diesem Ordner. Ein Fortschritt unten zeigt, wie weit es ist.

### Wenn ein Name schon vergeben ist

Gibt es im Ziel schon eine Datei gleichen Namens, fragt FerrumCloud nach, beim Hochladen genauso wie beim Kopieren und Verschieben. Der Dialog zeigt beide Fassungen nebeneinander, mit Vorschau, Größe und Änderungszeit; Unterschiede sind farbig hervorgehoben. Du wählst:

| Wahl | Ergebnis |
|---|---|
| **Überspringen** | Diese Datei wird ausgelassen |
| **Ersetzen** | Die vorhandene geht in den Papierkorb, die neue nimmt ihren Platz ein |
| **Umbenennen** | Du gibst der neuen Datei einen anderen Namen |
| **Beide behalten** | Die neue bekommt einen freien Namen wie "Name (2)" |
| **Abbrechen** | Es passiert gar nichts |

Mit **Für die weiteren Konflikte genauso** gilt deine Wahl für alle folgenden.

### Statusanzeige

Dauert etwas länger, erscheint unten rechts eine Statusanzeige: beim Hochladen, beim Kopieren, Verschieben und Löschen vieler Dateien (auch zwischen Bereichen und im Papierkorb) und bei allem, was mit einem Server passiert. Sie nennt, was gerade läuft, etwa "Kopieren 1.234 von 5.000 Dateien", zeigt einen Balken, den Namen der aktuellen Datei und beim Kopieren die übertragene Menge. Was schnell fertig ist, erscheint gar nicht erst.

Die Anzeige bleibt stehen, während du in der Ablage weiterarbeitest, in andere Ordner wechselst oder die Zwei-Fenster-Ansicht nutzt; die Aktion läuft auf dem Server weiter, auch wenn du die Seite verlässt. Mit dem Knopf rechts brichst du ab: FerrumCloud hört nach der aktuellen Datei auf. Was schon fertig ist, bleibt am neuen Ort; ein Eintrag, der gerade kopiert oder verschoben wurde, wird zurückgenommen, die Quelle bleibt also vollständig. Am Ende nennt die Anzeige, wie viel erledigt ist, was übersprungen wurde und was nicht ging; ohne Fehler verschwindet sie nach ein paar Sekunden, sonst schließt du sie mit dem Kreuz. Je Konto laufen höchstens drei solche Aktionen gleichzeitig.

### Auswählen, Kontextmenü und Ziehen

Ein Klick wählt eine Datei aus, ein Doppelklick öffnet sie. <kbd>Strg</kbd> ergänzt die Auswahl, <kbd>Umschalt</kbd> wählt bis hierher, <kbd>Strg</kbd>+<kbd>A</kbd> wählt alles. Mit den Pfeiltasten gehst du von Eintrag zu Eintrag (im Raster auch zur Kachel darüber und darunter), mit <kbd>Umschalt</kbd> und Pfeil erweiterst du die Auswahl, <kbd>Enter</kbd> öffnet. Fährst du mit der Maus über einen Eintrag, erscheint ein Kästchen, mit dem du ebenfalls auswählst; auf dem Handy sind die Kästchen immer da.

Sobald etwas ausgewählt ist, steht oben die Aktionsleiste: **Herunterladen** (eine Datei direkt, mehrere als ZIP), **Kopieren**, **Verschieben**, **Löschen**, **Link teilen** (bei genau einem Eintrag), **Alle auswählen** und **Auswahl umkehren**.

Ein Rechtsklick öffnet das Kontextmenü. Was darin steht, hängt von der Datei und deinen Rechten ab, unter anderem: **Öffnen**, **In neuem Reiter öffnen**, **Bearbeiten**, **Herunterladen**, **Umbenennen**, **Verschieben**, **Kopieren**, **Link teilen**, **Rechte**, **Als Wiki markieren**, **Bild bearbeiten** (Bilder), **Seiten bearbeiten** (PDF), **Hier entpacken** (Archive), **Als ZIP speichern**, **Termin zu diesem Dokument anlegen**, **Offline verfügbar**, **Details** und **Löschen**. Für Musik kommen **Abspielen**, **Zur Warteschlange**, **Tags bearbeiten...** und **Konvertieren...** dazu.

Du kannst Einträge auch mit der Maus ziehen: auf einen Ordner in der Liste, im Baum oder in den Brotkrumen. Mit gedrückter <kbd>Strg</kbd>-Taste wird kopiert statt verschoben. Beim Umbenennen und Verschieben ziehen Rechte, Freigabelinks, Versionen und Links in Wiki-Seiten mit.

### Ansicht und Sortierung

Rechts in der Leiste wechselst du zwischen **Raster** mit Vorschaubildern und einer dichten **Liste**. Unter **Sortieren** wählst du Name, Geändert oder Größe; ein zweiter Klick auf dasselbe Feld kehrt die Richtung um.

Ansicht und Sortierung merkt sich FerrumCloud für jeden Ordner einzeln, auf jedem Gerät. Ein Ordner ohne eigene Wahl erbt sie vom nächsten Elternordner. Im Menü **Sortieren** findest du dazu **Ansicht für Unterordner übernehmen** und **Ansicht auf Vorgabe zurücksetzen**.

### Details

Die Detailleiste rechts zeigt zum gewählten Eintrag Größe, Änderungszeit, Speicherort und dein Recht darauf. Bei Bildern stehen dort Abmessungen und unter **Aufnahme** die Angaben der Kamera, bei Ordnern die Zahl der Einträge. Von hier aus legst du auch einen Termin zu einer Datei an oder machst sie offline verfügbar.

### Reiter

Ab einer gewissen Fensterbreite stehen über der Liste Reiter für offene Ordner, wie in einem Browser. Mit **+** öffnest du einen neuen Reiter; ein Klick mit gedrückter <kbd>Strg</kbd>-Taste oder mit der mittleren Maustaste auf einen Ordner öffnet ihn gleich in einem neuen Reiter, ebenso **In neuem Reiter öffnen** im Kontextmenü. Bis zu zwölf Reiter bleiben offen, auch nach dem Neuladen.

## Zwei Fenster

Wer gern mit zwei Ordnern nebeneinander arbeitet, schaltet mit **Zwei Fenster** in der Leiste oben die Ablage in zwei Hälften. Jede Hälfte hat ihren eigenen Ort, ihre Brotkrumen, ihre Ansicht und Sortierung. Die aktive Hälfte trägt einen farbigen Rahmen; <kbd>Tab</kbd> wechselt zwischen den Hälften, und die linke Leiste navigiert immer die aktive. Auf dem Handy gibt es diese Ansicht nicht.

![Zwei Fenster mit der Tastenleiste am unteren Rand](images/files-dual.png)

Ein Klick setzt den Zeiger auf einen Eintrag. Mit <kbd>Strg</kbd> markierst du einzelne Einträge, mit <kbd>Umschalt</kbd> einen Bereich (auch mit <kbd>Umschalt</kbd> und den Pfeiltasten, <kbd>Bild auf</kbd>, <kbd>Bild ab</kbd>, <kbd>Pos1</kbd>, <kbd>Ende</kbd>), mit <kbd>Einfg</kbd> markierst du und gehst eine Zeile weiter. Alle Aktionen wirken auf die Markierten, sonst auf den Eintrag unter dem Zeiger.

| Taste | Wirkung |
|---|---|
| <kbd>F2</kbd> | Umbenennen |
| <kbd>F3</kbd> | Ansehen |
| <kbd>F4</kbd> | Bearbeiten (Textdateien) |
| <kbd>F5</kbd> | In die andere Hälfte kopieren |
| <kbd>F6</kbd> | In die andere Hälfte verschieben |
| <kbd>F7</kbd> | Neuer Ordner |
| <kbd>F8</kbd> oder <kbd>Entf</kbd> | Löschen |
| <kbd>Enter</kbd> | Öffnen |
| <kbd>Rücktaste</kbd> | Eine Ebene höher |
| <kbd>Esc</kbd> | Markierungen aufheben |

Bei <kbd>F5</kbd> und <kbd>F6</kbd> fragt FerrumCloud kurz nach; der Zielordner der anderen Hälfte steht schon im Feld und lässt sich noch ändern. Die Tastenleiste am unteren Rand zeigt dieselben Tasten zum Anklicken. Ziehen zwischen den Hälften geht natürlich auch, und Dateien aus deinem Dateimanager landen in der Hälfte, über der du sie loslässt.

### Mit einem Server arbeiten

Administratoren können in der rechten Hälfte statt eines Ordners der Ablage einen Ordner auf einem Server öffnen, etwa die Dateien einer Website. Dafür steht ganz links im Kopf der rechten Hälfte ein kleiner Umschalter: **Ablage** oder eine der [Verbindungen](12-administration.html#verbindungen), dazu die Ziele von **Auf Server übertragen**. Die Hälfte zeigt dann den Startordner des Servers mit Brotkrumen ab `/`, Ordner zuerst, mit Größe und Änderungszeit. Die Wahl merkt sich der Browser.

![Rechts ein Ordner auf einem Webserver, links die Ablage](images/files-remote.png)

Es gelten dieselben Tasten wie sonst: <kbd>F5</kbd> kopiert in die andere Hälfte, also vom Server in die Ablage oder umgekehrt, <kbd>F6</kbd> verschiebt (die Quelle verschwindet erst, wenn alles darin übertragen ist), <kbd>F7</kbd> legt einen Ordner an, <kbd>F2</kbd> benennt um, <kbd>F8</kbd> löscht, <kbd>Enter</kbd> öffnet einen Ordner, <kbd>Rücktaste</kbd> geht eine Ebene höher. Ziehen zwischen den Hälften kopiert immer; ziehst du innerhalb der Server-Hälfte auf einen Ordner, wird dorthin verschoben. Ist ein Name im Ziel schon vergeben, fragt der [Konfliktdialog](#wenn-ein-name-schon-vergeben-ist) wie gewohnt.

Übertragungen, Löschen und Verschieben auf dem Server laufen im Hintergrund weiter; Fortschritt und **Abbrechen** stehen in der [Statusanzeige](#statusanzeige). Abbrechen beim Löschen hört nach der aktuellen Datei auf; was schon gelöscht ist, bleibt gelöscht.

Gut zu wissen:

- Auf der Seite der Ablage gelten ihre Rechte: In die Ablage schreibst du nur, wo du Schreibrecht hast, und Verknüpfungen (Symlinks) in der Ablage werden nie übertragen.
- Auf dem Server gibt es keinen Papierkorb. Löschen und **Ersetzen** im Konfliktdialog entfernen dort endgültig; ein ersetzter Ordner wird ganz ersetzt. Ersetzt du in der Ablage, geht die alte Fassung wie immer in den Papierkorb.
- Dateien kommen auf dem Server erst unter einem Zwischennamen an und werden dann umbenannt; ein Abbruch hinterlässt also keine halbe Datei unter dem richtigen Namen.
- Ansehen, Vorschaubilder, Suche, Rechte und Freigaben gibt es in der Server-Hälfte nicht. Eine Datei vom Server schaust du dir an, indem du sie in die Ablage kopierst.
- Verknüpfungen auf dem Server erscheinen mit einem kleinen Kettensymbol; beim Kopieren eines Ordners werden sie übersprungen.

## Dateien ansehen

Ein Doppelklick öffnet eine Datei im Betrachter. Mit <kbd>Pfeil links</kbd> und <kbd>Pfeil rechts</kbd> blätterst du zur vorigen und nächsten Datei des Ordners, <kbd>Esc</kbd> schließt den Betrachter.

![Der Betrachter mit einer Markdown-Datei und Inhaltsverzeichnis](images/files-viewer.png)

| Art | Wie sie gezeigt wird |
|---|---|
| Bilder | Groß, nach der Kamera richtig gedreht; mit **Bild bearbeiten** drehen, zuschneiden, Größe ändern. RAW-Dateien von Kameras, HEIC vom Handy und TIFF zeigt FerrumCloud über eine große Vorschau; heruntergeladen wird immer das Original |
| PDF | Im Rahmen des Browsers; auf dem Handy als Seitenbilder mit **Im PDF-Programm öffnen** |
| Text und Markdown | Lesbar gesetzt, Markdown mit Inhaltsverzeichnis am rechten Rand |
| Video und Ton | Mit den Bedienelementen des Browsers; Musik spielt im Player von FerrumCloud |
| E-Books | Im eingebauten Leser, siehe [Bücher](09-books.html) |
| ZIP und TAR | Als Baum ihres Inhalts, ohne sie zu entpacken |

### Vorschaubilder

Im Raster zeigen Kacheln ein Vorschaubild für:

- Fotos und Grafiken: JPEG, PNG, GIF, WebP, BMP, SVG, TIFF, HEIC, HEIF, AVIF, Symbole (ICO, CUR)
- RAW-Dateien von Kameras (etwa CR2, CR3, NEF, ARW, DNG, RAF, ORF, RW2, PEF, SRW): das Bild, das die Kamera selbst in die Datei legt
- Videos (etwa MP4, MOV, MKV, WebM, AVI, MTS): ein Standbild aus dem ersten Zehntel
- PDF (erste Seite), E-Books (EPUB, CBZ, MOBI, AZW3: das Cover) und Musik mit eingebettetem Cover (MP3, FLAC, M4A, Ogg, Opus)
- Office-Dateien (ODT, ODS, ODP, ODG, DOCX, XLSX, PPTX), wenn das Programm beim Speichern eine Miniatur abgelegt hat

Alles andere zeigt ein Symbol. Lässt sich aus einer Datei kein Bild gewinnen, bleibt es ebenfalls beim Symbol.

Bei Markdown und Text stellst du über **Lesebreite** ein, ob der Text **Schmal**, **Normal** oder **Breit** gesetzt wird. Codeblöcke tragen einen Knopf **Kopieren**.

### Bearbeiten und Versionen

Text- und Markdown-Dateien öffnest du mit **Bearbeiten** im Editor. Für Markdown gibt es die Ansichten **Schreiben**, **Nebeneinander** und **Vorschau**, eine kleine Werkzeugleiste für Überschriften, Fett, Listen, Checklisten, Links und mehr, und Bilder fügst du einfach ein oder ziehst sie hinein. Sie landen im Ordner `assets` neben der Seite. Mit <kbd>Strg</kbd>+<kbd>S</kbd> speicherst du.

Hat jemand anderes die Datei gespeichert, während du sie bearbeitet hast, fragt der Editor nach: **Andere Fassung laden** oder **Meine speichern**.

Vor jedem Überschreiben hebt FerrumCloud den alten Stand auf. Den **Versionsverlauf** öffnest du im Editor. Er zeigt alle früheren Fassungen mit Zeit und Konto und hebt hervor, was sich zur jetzigen geändert hat. **Diese Fassung zurückholen** stellt einen alten Stand wieder her; der aktuelle bleibt dabei selbst im Verlauf erhalten.

![Der Versionsverlauf mit dem Vergleich zweier Fassungen](images/files-versions.png)

> **Tipp:** Speicherst du innerhalb von zehn Minuten mehrfach, entsteht nur eine Version. Der Verlauf bleibt so übersichtlich, auch wenn du oft zwischendurch speicherst.

## Bilder bearbeiten

Im Betrachter öffnet der Knopf **Bild bearbeiten** (Zuschneide-Symbol) einen einfachen Bildeditor, ebenso **Bild bearbeiten** im Kontextmenü eines Bildes. Er ist für die üblichen kleinen Handgriffe gedacht, nicht als Bildbearbeitung mit Ebenen und Filtern. Du brauchst Schreibrecht im Ordner bzw. auf der Datei.

![Der Bildeditor beim Zuschneiden mit Rahmen und Seitenverhältnis](images/image-editor.png)

- **Nach links drehen** und **Nach rechts drehen** um 90 Grad, **Waagrecht spiegeln** und **Senkrecht spiegeln**
- **Zuschneiden**: ein Rahmen mit Griffen an Ecken und Kanten, den du mit Maus oder Finger ziehst und verschiebst. Unter **Seitenverhältnis** wählst du **Frei**, **Wie das Bild** oder ein festes Verhältnis wie 1:1, 4:3, 3:2, 16:9 und die hochkant stehenden Gegenstücke. Daneben steht die Größe des Zuschnitts in Pixeln. <kbd>Enter</kbd> übernimmt den Zuschnitt, <kbd>Esc</kbd> verwirft ihn.
- **Größe ändern**: Breite und Höhe, auf Wunsch mit festem Seitenverhältnis, dazu Vorschläge mit 25, 50 und 75 Prozent und langen Kanten von 1024, 1600, 2048 und 3840 Pixeln. Die Vorschläge verkleinern nur; größer als das Original wird das Bild nur, wenn du die Zahl selbst eintippst, und höchstens doppelt so groß.

Die Schritte lassen sich kombinieren; mit <kbd>Strg</kbd>+<kbd>Z</kbd> und <kbd>Strg</kbd>+<kbd>Y</kbd> nimmst du sie zurück oder wiederholst sie. Unter der Vorschau steht, wie groß das Ergebnis wird. Gespeichert wird erst mit **Speichern**: **Als neue Datei** (etwa "Sonnenuntergang (bearbeitet).jpg") oder **Original ersetzen (alte Fassung in den Papierkorb)**. Beim Ersetzen behält die Datei ihren Platz, ihre Rechte, Freigaben und Schlagworte.

Fotos (JPEG) dreht und spiegelt FerrumCloud wenn möglich **verlustfrei**, ohne die Bildqualität anzutasten; die Zeile unter der Vorschau sagt dir, ob das Ergebnis **verlustfrei** bleibt oder **wird neu kodiert**. Verlustfrei geht es, wenn die Bildkanten in ganze Blöcke der Datei aufgehen, beim Zuschneiden zusätzlich, wenn der Zuschnitt links und oben an diesen Blöcken beginnt: Dafür gibt es beim Zuschneiden das Kästchen **Verlustfrei**, das den Rahmen um wenige Pixel nach links oben erweitert. Sobald du die Größe änderst, wird neu kodiert; die **JPEG-Qualität** stellst du dann ein (Vorgabe 90). Aufnahmedaten und Farbprofil bleiben in beiden Fällen erhalten, und die Ausrichtung aus der Kamera wird so übernommen, wie du das Bild gesehen hast.

PNG und BMP bleiben im selben Format, PNG ohne jeden Verlust. GIF und WebP kann FerrumCloud nicht schreiben; sie werden als PNG unter neuem Namen gespeichert. Animierte GIF lassen sich nicht bearbeiten.

## PDF bearbeiten

**Seiten bearbeiten** im Kontextmenü einer PDF öffnet den Seiteneditor. Er zeigt alle Seiten als Kacheln, deren Größe du über **Größe der Seiten** einstellst.

Wähle eine oder mehrere Seiten aus und nutze die Knöpfe und Menüs:

- **Nach links drehen**, **Nach rechts drehen**, **Seite löschen**, **Duplizieren**
- Umsortieren per Ziehen oder mit **Nach vorn** und **Nach hinten**
- **Einfügen**: **Seiten aus Datei ...** (aus einer anderen PDF oder einem Bild der Ablage), **Leerseite davor**, **Leerseite danach**
- **Zuschneiden** mit der Maus, auf Wunsch mit **Weiße Ränder entfernen**, und auf alle ausgewählten Seiten anwendbar
- **In Hälften teilen** (links und rechts oder oben und unten), etwa für eingescannte Doppelseiten
- **Anordnen**: **Reihenfolge umkehren**, **Ungerade und gerade tauschen** und **Vorder- und Rückseiten verzahnen**, wenn du einen beidseitigen Stapel erst vorne und dann hinten gescannt hast
- **Auswahl**: alle, keine, ungerade, gerade, umkehren oder ein **Bereich ...** wie `1-3, 7, 10-`
- **Metadaten**: Titel, Autor, Betreff, Stichworte
- **Als Bilder exportieren**: ausgewählte oder alle Seiten als PNG oder JPEG mit 72, 150 oder 300 dpi in einen Ordner der Ablage

Mit <kbd>Strg</kbd>+<kbd>Z</kbd> machst du einen Schritt rückgängig, mit <kbd>Strg</kbd>+<kbd>Umschalt</kbd>+<kbd>Z</kbd> oder <kbd>Strg</kbd>+<kbd>Y</kbd> wiederholst du ihn. Beim **Speichern** wählst du **Als neue Datei** oder **Original ersetzen (alte Fassung in den Papierkorb)**. Beim Ersetzen behält die Datei ihren Platz, ihre Rechte und Freigaben.

Hast du mehrere PDF ausgewählt, fügt **Zusammenführen** sie zu einer Datei zusammen; die Reihenfolge änderst du im Dialog per Ziehen.

## Tabellen bearbeiten

Tabellen im Format XLSX (aus Excel, LibreOffice und ähnlichen Programmen) bearbeitest du direkt im Browser. Ein Doppelklick auf die Datei (auf dem Handy ein Tipp) öffnet sie gleich im Tabelleneditor; **Bearbeiten** im Betrachter oder im Kontextmenü öffnet den Tabelleneditor auf einer eigenen Seite; ohne Schreibrecht heißt der Eintrag **Im Tabelleneditor ansehen** und die Tabelle ist nur zum Lesen offen. Eine leere Tabelle legst du über **Neu** und **Neue Tabelle** an.

![Der Tabelleneditor mit einem Haushaltsbuch](images/office-sheet.png)

Der Editor kann, was man im Alltag braucht: Werte und Formeln (in deutscher Oberfläche mit deutschen Funktionsnamen wie `SUMME`), Zahlen- und Datumsformate, Schrift, Farben, Rahmen, Ausrichtung, verbundene Zellen, mehrere Blätter, fixierte Zeilen und Spalten, Spaltenbreiten und Zeilenhöhen, bedingte Formatierung und Namen für Bereiche.

- **Speichern** oder <kbd>Strg</kbd>+<kbd>S</kbd> schreibt die Datei zurück in die Ablage. Solange etwas nicht gespeichert ist, steht **Nicht gespeichert** neben dem Namen, und beim Verlassen der Seite fragt FerrumCloud nach.
- Vor jedem Überschreiben hebt FerrumCloud den alten Stand auf, wie bei Textdateien. **Versionen** (Uhr-Symbol) zeigt die früheren Stände; **Wiederherstellen** holt einen zurück, der jetzige bleibt dabei als Version erhalten.
- Hat jemand anderes die Tabelle gespeichert, während du sie offen hattest, fragt der Editor: **Neu laden** verwirft deine Änderungen, **Trotzdem speichern** überschreibt die anderen (sie bleiben als Version erhalten).
- Das Kreuz rechts oben schließt den Editor und führt zurück in den Ordner, wie im Betrachter.

### Was der Editor nicht erhält

Manches, was Excel und andere Programme in eine Datei schreiben, kennt der Editor nicht: Diagramme, Bilder und Formen, Kommentare, Tabellenobjekte, Pivot-Tabellen, Datenüberprüfung (Auswahllisten), Filter, Blattschutz, Makros und einiges mehr. Damit dabei nichts verloren geht, prüft FerrumCloud jede Datei beim Öffnen. Enthält sie so etwas, öffnet sie **nur zum Lesen**, und ein Hinweis nennt, was drin ist. **Als Kopie bearbeiten** schaltet dann das Bearbeiten frei; gespeichert wird in eine neue Datei daneben (etwa "Bericht (Kopie).xlsx"), das Original bleibt unverändert.

Kleinere Dinge, die nur das Aussehen am Rand betreffen, etwa Druckeinstellungen (Papierformat, Ränder, Kopf- und Fußzeilen), Farben der Blattreiter oder unterschiedliche Formatierung innerhalb einer Zelle, hindern das Bearbeiten nicht. Ein aufklappbarer Hinweis nennt sie, und vor dem ersten Speichern fragt der Editor einmal nach.

> **Hinweis:** Die Tabelle selbst bleibt auch im dunklen Erscheinungsbild hell wie Papier: Tabellen tragen fast immer schwarze Schrift als feste Farbe. Auf dem Handy taugt der Editor zum Ansehen und für kleine Änderungen; für größere Arbeiten ist ein Rechner bequemer. Andere Formate (XLS, ODS, CSV) öffnet der Editor nicht, sie lassen sich wie bisher herunterladen.

## Textdokumente bearbeiten

Textdokumente im Format DOCX (aus Word, LibreOffice und ähnlichen Programmen) bearbeitest du ebenfalls im Browser. Ein Doppelklick auf die Datei (auf dem Handy ein Tipp) öffnet sie gleich im Editor für Textdokumente; **Bearbeiten** im Betrachter oder im Kontextmenü öffnet den Editor für Textdokumente auf einer eigenen Seite; ohne Schreibrecht heißt der Eintrag **Im Editor für Textdokumente ansehen**. Ein leeres Dokument legst du über **Neu** und **Neues Textdokument** an; Papierformat und Sprache richten sich nach der Sprache der Oberfläche (Deutsch: A4).

![Der Editor für Textdokumente mit einer Einladung](images/office-doc.png)

Das Dokument erscheint Seite für Seite wie im Textprogramm, mit Kopf- und Fußzeilen. Die Werkzeugleiste darüber bietet Schriftart und -größe, Fett, Kursiv, Unterstrichen und Durchgestrichen, Farben, Links, Bilder, Tabellen, Ausrichtung, Aufzählungen und Nummerierung, Einzüge, Zeilenabstand, Formatvorlagen, Format übertragen und Suchen. Kommentare und nachverfolgte Änderungen aus der Datei stehen rechts neben der Seite und bleiben beim Speichern erhalten. Funktionen für die Arbeit im Team (Vorschläge, Änderungen annehmen oder ablehnen) bietet der Editor nicht an.

Speichern, Versionen, Konflikte und das Schließen funktionieren genau wie bei Tabellen (siehe oben). Gespeichert wird wieder als DOCX.

### Was der Editor bei Textdokumenten nicht erhält

Fast alles, was Word in eine Datei schreibt, bleibt beim Speichern erhalten: Formatvorlagen, Listen, Tabellen, Bilder, Kopf- und Fußzeilen mit Seitenzahlen, Fußnoten, Kommentare, nachverfolgte Änderungen, Seiteneinrichtung und Abschnitte, Inhaltsverzeichnis und andere Felder, Textfelder, Formen und Diagramme. Ein paar Dinge kann der Editor nicht sicher zurückschreiben: **Endnoten**, **eingebettete Objekte** (etwa eine Excel-Tabelle in einem Word-Dokument), eingebettete HTML- oder RTF-Abschnitte, Filialdokumente, Makros und **Dokumentschutz**. Solche Dateien öffnen **nur zum Lesen**; **Als Kopie bearbeiten** speichert in eine neue Datei daneben, das Original bleibt unverändert.

Kleinigkeiten am Rand, nämlich die Ersatzdarstellung von Textfeldern und Formen für sehr alte Programme, Texteffekte wie Kontur, Schatten oder Leuchten und das Absatzformat um Formeln, hindern das Bearbeiten nicht; der Editor nennt sie und fragt vor dem ersten Speichern einmal nach.

> **Hinweis:** Die Seiten bleiben auch im dunklen Erscheinungsbild weiß wie Papier, die Schriften des Dokuments bleiben, wie sie in der Datei stehen (fehlt eine Schrift auf deinem Gerät, nimmt der Browser eine ähnliche). Auf dem Handy passt sich die Seite der Breite an; zum Lesen und für kleine Änderungen reicht das, für größere Arbeiten ist ein Rechner bequemer. Ältere Formate (DOC, ODT, RTF) öffnet der Editor nicht, sie lassen sich wie bisher herunterladen.

## Archive

ZIP- und TAR-Dateien öffnest du wie jede andere Datei: der Betrachter zeigt ihren Inhalt als Baum, und einzelne Dateien daraus kannst du ansehen, ohne alles zu entpacken. **Hier entpacken** im Kontextmenü legt den Inhalt in einen neuen Ordner neben dem Archiv. Umgekehrt packt **Als ZIP speichern** deine Auswahl in eine ZIP-Datei in der Ablage.

FerrumCloud entpackt nur, was sicher ist: Einträge mit verdächtigen Pfaden oder Verknüpfungen überspringt es und sagt dir, wie viele es waren.

## Teilen

### Freigabelinks

Mit **Link teilen** gibst du eine Datei oder einen Ordner an Menschen ohne Konto weiter. Im Dialog legst du fest:

- **Gültig für**: eine Zahl von Tagen oder **Unbegrenzt** (sofern der Administrator das erlaubt)
- **Kennwort**: optional, mindestens vier Zeichen
- **Herunterladen erlauben**: ohne diesen Haken kann man Bilder, PDF, Videos und Texte nur ansehen

**Link erstellen und kopieren** legt den Link an und kopiert ihn gleich. Darunter siehst du unter **Bestehende Links** alle Links zu diesem Eintrag, mit Ablauf, Zahl der Aufrufe und zuletzt geöffnet; hier änderst du die Gültigkeit oder ziehst einen Link mit **Link zurückziehen** zurück.

![Der Dialog zum Teilen per Link](images/files-share.png)

Alle deine Links auf einen Blick findest du in der linken Leiste unter **Meine Freigaben**. Links anlegen darf, wer auf dem Ordner das Recht **Rechte vergeben** hat; öffentlich teilen ist mehr als schreiben.

### Ordner mit anderen Konten teilen

Willst du einen Ordner mit jemandem teilen, der ein Konto hat, öffnest du im Kontextmenü **Rechte**. Unter **Konto oder Gruppe wählen** suchst du die Person oder Gruppe aus und gibst ihr eine von drei Stufen:

| Stufe | Was sie erlaubt |
|---|---|
| **Lesen** | Ansehen und herunterladen |
| **Lesen und schreiben** | Dazu hochladen, ändern, umbenennen, löschen |
| **Rechte vergeben** | Dazu Rechte ändern, Links teilen, als Wiki oder Eingang markieren, veröffentlichen |

Rechte gelten für den Ordner und alles darunter. Der Dialog zeigt getrennt, was **Auf diesem Ordner gesetzt** ist und was **Geerbt von Elternordnern** kommt. Es gibt nur Erlaubnisse, keine Verbote; die höchste Stufe gewinnt. Wer gar kein Recht hat, sieht den Ordner überhaupt nicht.

## Der Papierkorb

Gelöschtes landet zuerst im **Papierkorb**. In der Vorgabe bleibt es dort 30 Tage, dann räumt FerrumCloud es endgültig weg. Der Papierkorb ist eine eigene Seite der Ablage, du öffnest ihn in der linken Leiste. Er zeigt den Papierkorb des Bereichs, in dem du gerade warst; gibt es mehrere Bereiche, wechselst du oben in der Leiste zu einem anderen.

Die Liste nennt je Eintrag Name, **Ursprünglicher Ort**, wann und von wem er gelöscht wurde und die **Größe**. Ein Klick auf den Ort öffnet den Ordner. Je Zeile gibt es **Wiederherstellen** und **Endgültig löschen**. Wählst du mehrere Einträge mit den Kästchen aus, stehen dieselben Aktionen oben für alle zusammen bereit. **Papierkorb leeren** löscht nach einer Rückfrage alles im Papierkorb dieses Bereichs endgültig.

![Der Papierkorb](images/files-trash.png)

Ist der Name am alten Ort inzwischen belegt, kommt der Eintrag als "Name (2)" zurück. Beim Wiederherstellen kommt alles zurück, was an dem Eintrag hing: Rechte, Freigabelinks mit ihrem alten Link, Versionen und Angaben von Dokumenten. Eine veröffentlichte Seite kommt nur zurück, wenn ihre Adresse inzwischen nicht anderweitig vergeben ist; sonst sagt dir FerrumCloud das.

## Suchen

Das Suchfeld oben in der Leiste sucht in der Ablage, sobald du tippst. <kbd>/</kbd> springt hinein. Gesucht wird in Namen und im Text der Dateien, über alle Bereiche, die du lesen darfst. Text liest FerrumCloud aus Textdateien (etwa TXT, Markdown, CSV), aus PDF mit Textebene und aus Office-Dokumenten: Word (DOCX) samt Kopf- und Fußzeilen und Fußnoten, Excel (XLSX) mit dem Text und den Zahlen der Zellen, PowerPoint (PPTX) mit Folien und Notizen, OpenDocument-Text, -Tabellen und -Präsentationen (ODT, ODS, ODP) sowie RTF. Bilder und Scans werden erst durchsuchbar, wenn sie durch einen Eingang der Dokumente gegangen sind.

Über den Treffern stehen Chips für die Art: **Bilder**, **Videos**, **Audio** und **Dokumente**. Ein Klick grenzt die Suche darauf ein. Zwei kleine Kürzel helfen bei Dokumenten:

- `tag:Rechnung` findet Dokumente mit diesem Schlagwort
- `von:Stadtwerke` findet Dokumente dieses Korrespondenten

Namen mit Leerzeichen setzt du in Anführungszeichen, etwa `von:"Stadtwerke Musterstadt"`. Beide erscheinen dann als Chips über den Treffern und lassen sich mit einem Klick wieder entfernen.

> **Tipp:** Änderungen, die du außerhalb von FerrumCloud machst, etwa direkt auf dem NAS, erkennt FerrumCloud von selbst. Auf Netzlaufwerken kann das bis zum nächsten regelmäßigen Abgleich dauern, in der Vorgabe 15 Minuten.
