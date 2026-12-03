---
title: Verwaltung
description: Für Administratoren: Einstellungen, Konten und Gruppen, Bereiche und Zugriff, Bibliotheksordner, Backup und Wiederherstellen, Auf Server übertragen, System, Diagnose und Notfallzugang
---

# Verwaltung

Dieses Kapitel richtet sich an Administratoren, also an die Personen, die FerrumCloud eingerichtet haben und betreuen. Alles hier erreichst du über den letzten Eintrag der Symbolleiste, **Einstellungen**. Seine Leiste nennt **Einstellungen**, **Konten**, **Bereiche**, **Auf Server übertragen** und **System**, darunter die Seiten des **Backup**.

Administratoren müssen immer einen zweiten Faktor haben. Und auch als Administrator siehst du die persönlichen Bereiche, Mails, Lesezeichen und Kalender anderer nicht, solange sie sie nicht mit dir teilen.

## Einstellungen

![Die Einstellungen der Installation](images/settings.png)

Die Seite **Einstellungen** gilt für die ganze Installation. Jede Änderung wirkt sofort, ohne Neustart. Werte, die in der Umgebung des Containers gesetzt sind, zeigt die Seite an, lässt sie aber nur dort ändern.

| Abschnitt | Was du einstellst |
|---|---|
| **Allgemein** | **Name der Installation** (Anmeldeseite, Browser-Tab), **Öffentliche Adresse** (Anfang von Freigabelinks und veröffentlichten Seiten), **Standardsprache**, **Standard-Erscheinungsbild**, **Standard-Akzentfarbe** und ein eigenes **Logo** |
| **Fristen und Grenzen** | **Papierkorb aufbewahren (Tage)**, **Angemeldet bleiben (Tage)**, wie oft Ordner auf Änderungen geprüft werden, **Änderungen sofort erkennen**, **Größte Datei beim Hochladen (MB)**, **Versionen je Seite** |
| **Dokumente und Texterkennung** | **Texterkennung** an oder aus, **Sprachen der Texterkennung**, wie oft Eingänge und Postfächer geprüft werden, Größe gesendeter Anhänge, **Standardordner fürs Ablegen** |
| **Sicherheit** | **Zweiter Faktor für alle**, **Kürzestes Kennwort (Zeichen)**, **Freigabelinks erlauben**, **Längste Gültigkeit von Freigabelinks (Tage)** |
| **Neue Konten** | **Bereiche für neue Konten**: welche Bereiche ein neu angelegtes Konto eingeschaltet bekommt (siehe [Bereiche des Kontos](#bereiche-des-kontos)) |
| **Datenbank-Schnappschuss** | **Ordner für Schnappschüsse** und **Schnappschüsse aufbewahren (Tage)** |
| **Lesezeichen** | **Titel und Symbol auch aus dem Heimnetz holen** |
| **Beobachten** | **Abstand neuer Beobachtungen (Minuten)**, **Größte Release-Datei (MB)**, **Seiten auch im Heimnetz beobachten** |
| **Diagnose** | **Diagnose-Log mitschreiben**, **Ausführlichkeit**, **Logs aufbewahren (Tage)** |

Das eigene **Logo** (PNG, JPEG, WebP oder SVG bis 1 MB) erscheint in der Leiste, auf der Anmeldeseite, auf Freigabeseiten, im Browser-Tab und auf veröffentlichten Seiten ohne eigenes Logo.

### Der Datenbank-Schnappschuss

Jede Nacht schreibt FerrumCloud eine Kopie seiner Datenbank, in der Vorgabe nach `data/backup`, und behält sie sieben Tage. Wählst du einen anderen Ordner, sollte er nur für Administratoren lesbar sein: ein Schnappschuss enthält alles aus der Datenbank, auch Kennwort-Hashes und Angaben aller Konten. Persönliche Bereiche nimmt FerrumCloud dafür gar nicht erst an.

## Konten und Gruppen

![Die Kontenverwaltung](images/accounts.png)

Unter **Konten** legst du mit **Neuer Benutzer** ein Konto an: Benutzername und Kennwort. Für bestehende Konten gibt es:

- **Kennwort setzen**: ein neues Kennwort; alle Sitzungen dieses Kontos werden beendet
- **Zum Administrator machen** und **Administratorrechte entziehen**; ein Administrator muss immer bleiben
- **Zweiten Faktor zurücksetzen**, etwa wenn das Handy verloren ging; das Konto richtet ihn bei der nächsten Anmeldung neu ein
- **Passwort-Tresor zurücksetzen** (nur bei Konten mit Tresor, nie für dich selbst): der Neuanfang, wenn jemand Kennwort und Wiederherstellungsschlüssel verloren hat. Alle Einträge samt Anhängen, Gruppen, Freigaben dieses Kontos und Geräte zum Entsperren mit Fingerabdruck werden endgültig gelöscht; was das Konto mit anderen geteilt hatte, sehen diese danach nicht mehr. Zur Bestätigung tippst du den Benutzernamen ein. Lesen kannst du dabei nichts, die Einträge bleiben bis zuletzt verschlüsselt. Das Konto bekommt einen Hinweis und richtet danach einen neuen Tresor ein
- **Löschen**

Beim Löschen fragt FerrumCloud, was mit dem persönlichen Bereich geschehen soll. **Dateien behalten** (die Vorgabe) macht daraus einen gemeinsamen Bereich "Ehemals ...", den zunächst nur Administratoren sehen. **Dateien endgültig löschen** entfernt ihn; dafür musst du den Benutzernamen zur Bestätigung eintippen.

Unter **Gruppen** fasst du Konten zusammen, etwa "Familie". Rechte und Freigaben kannst du dann an die ganze Gruppe vergeben. Neue Mitglieder bekommen sie sofort.

### Bereiche des Kontos

![Bereiche eines Kontos](images/account-sections.png)

Mit **Bereiche des Kontos** neben einem Konto (auch deinem eigenen) legst du fest, welche Teile von FerrumCloud es nutzen kann: Übersicht, Ablage, Dokumente, Wiki, Bücher, Musik, Lesezeichen, Beobachten, Mail, Kontakte, Kalender und Passwörter. Jeder Schalter gilt sofort. Neue Konten bekommen, was unter **Einstellungen** im Abschnitt **Neue Konten** bei **Bereiche für neue Konten** eingeschaltet ist; in der Vorgabe ist alles an.

- Abgeschaltete Bereiche verschwinden aus der Symbolleiste, der unteren Leiste und der Schublade, aus der Übersicht, der Suche über alles und den Kontextmenüs. Ruft das Konto eine Adresse davon auf, sieht es den Hinweis "Nicht freigeschaltet".
- Der Server sperrt sie ebenso, auch für die Programme auf Handy und Rechner: Kontakte und Kalender über DAVx5, iOS oder Thunderbird und der Lesezeichen-Abgleich mit Floccus antworten nicht mehr.
- **Dokumente**, **Wiki** und **Bücher** brauchen die **Ablage**. Ist sie aus, sind sie ausgegraut und gelten als aus. **Musik** zeigt ohne Ablage nur Lyrion. Ohne Ablage gelten Freigabelinks des Kontos als abgelaufen, ohne Wiki seine veröffentlichten Seiten; die Startseite ist dann die Übersicht oder der erste freigeschaltete Bereich.
- Postfächer lassen sich verwalten, solange **Mail** oder **Dokumente** an ist. Ohne Mail gibt es keinen Mail-Client, ohne Dokumente keinen Mailabruf in die Eingänge.
- Was im Hintergrund für das Konto läuft, ruht: Beobachtungen werden nicht geprüft, Postfächer nicht in die Eingänge abgerufen, Erinnerungen und Geburtstage aus dem Kalender nicht gemeldet.
- Daten werden nie gelöscht. Schaltest du einen Bereich wieder ein, ist alles wieder da.

Einstellungen, Konten, System, Backup, Bereiche der Ablage und Auf Server übertragen bleiben Administratoren immer erhalten, auch wenn du deine eigenen Bereiche abschaltest. Ebenso bleiben die Seiten des eigenen Kontos (Erscheinungsbild, Kennwort, Geräte) für jedes Konto erreichbar.

## Bereiche und Zugriff

![Die Seite Bereiche](images/areas.png)

Die Seite **Bereiche** öffnest du unter **Einstellungen** über den Eintrag **Bereiche** in der linken Leiste, unter **Konten**. Sie zeigt alle gemeinsamen Bereiche und Serverordner. Persönliche Bereiche verwaltet ihr Besitzer selbst. **Aktualisieren** und **Alles neu einlesen** stehen oben in der Leiste.

**Neuer Bereich** legt an:

- einen **gemeinsamen Bereich**: nur ein **Name**, der Ordner entsteht im Datenverzeichnis von FerrumCloud
- einen **Serverordner**: zusätzlich unter **Ordner auf dem Server** ein absoluter Pfad zu einem vorhandenen Ordner, etwa eine Freigabe des NAS, die in den Container eingehängt ist. Die Dateien bleiben, wo sie sind. Den Pfad musst du nicht tippen: **Auf dem Server** öffnet die Ordnerwahl des Servers (siehe unten) und setzt ihn ein; ist der Name noch leer, wird er der Ordnername.

Unter **Zugriff** siehst du je Bereich, wer ihn nutzen darf; ohne Eintrag sind es **Nur Administratoren**. **Rechte für den ganzen Bereich** vergibt **Lesen**, **Lesen und schreiben** oder **Rechte vergeben** an Konten und Gruppen. Feinere Rechte auf einzelne Ordner setzt du wie gewohnt in der Ablage über **Rechte**.

**Bereich entfernen** nimmt einen Bereich aus FerrumCloud heraus; die Dateien auf der Platte bleiben unberührt. **Alles neu einlesen** gleicht den Suchindex mit der Platte ab, falls dir etwas fehlt.

Unter **Verwaiste Ordner** findest du persönliche Ordner von Konten, die früher gelöscht wurden. **Übernehmen** macht daraus einen gemeinsamen Bereich, **Endgültig löschen** entfernt sie nach Eingabe des Ordnernamens.

> **Tipp:** Ist FerrumCloud auf dem NAS installiert, hänge die Freigaben, die du in FerrumCloud sehen willst, in der Compose-Datei unter `/nas/...` ein und lege sie dann hier als Serverordner an. Setze `PUID` und `PGID` so, dass FerrumCloud dort schreiben darf.

## Bibliotheksordner zuweisen

Musik- und Bücherordner wählt jedes Konto selbst. Als Administrator kannst du Ordner zusätzlich allen Konten, Gruppen oder einzelnen Konten zuweisen, etwa die gemeinsame Musiksammlung der Familie. Sie erscheinen dann bei den gewählten Konten unter **Vom Administrator** neben deren eigenen Ordnern.

Zuweisen geht an zwei Stellen: auf deiner eigenen Seite **Musikordner** bzw. **Bücherordner** über **Anderen Konten zuweisen** bei einem Ordner, und unter **Konten** im Abschnitt **Bibliotheksordner** mit **Ordner zuweisen**. Unter **Für wen** wählst du **Alle Konten**, Gruppen oder einzelne Konten, auch zusammen.

Rechte vergibt eine Zuweisung nicht: ein Ordner zählt nur für Konten, die ihn lesen dürfen. Die Liste zeigt dir, wie vielen Konten das Leserecht fehlt.

## Backup

![Die Übersicht des Backup mit der Detailleiste eines Plans](images/backup.png)

FerrumCloud sichert den Server selbst, mit BorgBackup: auf eine Hetzner Storage Box, einen anderen SSH-Server oder eine lokal eingehängte Platte. Die Sicherungen sind dedupliziert und verschlüsselt. Der Abschnitt **Backup** hat diese Seiten:

| Seite | Inhalt |
|---|---|
| **Übersicht** | Je Plan Zustand, letzter und nächster Lauf, neuestes Archiv, belegter Platz; **Jetzt sichern**; die letzten Läufe |
| **Pläne** | Was wohin gesichert wird, wann, und wie viele Archive bleiben |
| **Repositorys** | Die Speicherorte von Borg |
| **Archive** | Inhalt der Sicherungen durchsehen, zwei Archive vergleichen und wiederherstellen |
| **SSH-Schlüssel** | Schlüssel für die Verbindung zu SSH-Zielen |
| **Ohne FerrumCloud wiederherstellen** | Anleitung für den Ernstfall |

### Einrichten in drei Schritten

1. **SSH-Schlüssel**: **Neu**, **Schlüssel erzeugen** legt einen neuen an. **Öffentlichen Schlüssel kopieren** und auf dem Ziel eintragen, bei der Storage Box in `.ssh/authorized_keys`. Die Seite hat dafür eine kurze Anleitung. Einen vorhandenen Schlüssel ohne Kennwort bindest du über **Neu**, **Vorhandenen einbinden** ein.
2. **Repository**: **Neu**, **Neues anlegen** legt ein leeres Repository an, **Vorhandenes einbinden** nutzt eines, das es schon gibt, auch aus anderen Programmen; die alten Archive bleiben lesbar, und FerrumCloud sichert dort weiter. Du gibst Art (SSH oder lokaler Ordner), **Adresse**, **SSH-Schlüssel** und **Passphrase** an und prüfst mit **Verbindung testen**. Bei einem lokalen Repository wählst du den Ordner mit **Ordner auf dem Server wählen**; für ein neues hängst du an den gewählten Ordner noch den Namen des neuen Ordners an, Borg legt ihn an. Unter **Vorgaben für neue Pläne** stehen Ausdünnen (Vorgabe: 30 tägliche Archive), Ausschlüsse und Kompression (Vorgabe zlib); ein neuer Plan auf diesem Repository übernimmt sie, im Plan änderst du sie danach.
3. **Plan**: **Neuer Plan** legt fest, was gesichert wird und wohin.

> **Tipp:** Nach dem Anlegen eines Repositorys gleich mit **Schlüssel exportieren** den Repository-Schlüssel sichern und zusammen mit der Passphrase getrennt aufbewahren. Ohne beides kommt niemand mehr an die Sicherung, auch du nicht.

### Ein Plan

Ein Plan hat mehrere Teile:

- **Ziel**: **Ein Repository für alles**, oder **Je Ordner ein Repository** unter einer **Basisadresse**. Bei der zweiten Art legt FerrumCloud mit **Fehlende Repositorys anlegen** auf Wunsch neue an. Liegt die Basis in einem lokalen Ordner, wählst du ihn mit **Ordner auf dem Server wählen**.
- **Quellen**: eine **Feste Liste von Ordnern**, oder alle Ordner unterhalb eines **Wurzelordners**, wahlweise nur bestimmte (**Weißliste**) oder alle außer bestimmten (**Schwarzliste**). Die **Vorschau** zeigt, welche Ordner gerade gefunden werden. Den Pfad musst du nicht kennen: **Aus der Ablage wählen** öffnet die Ordnerwahl der Ablage und setzt den Pfad ein, unter dem der Ordner auf dem Server liegt (etwa `/nas/Fotos`). **Ordner auf dem Server wählen** zeigt dagegen jeden Ordner, den FerrumCloud im Container sieht, auch solche, die kein Bereich der Ablage sind (etwa `/volume1/docker`); in der festen Liste kommt jeder gewählte Ordner als neue Zeile dazu, doppelte nicht.

![Die Ordnerwahl des Servers](images/server-folder.png)

Die **Ordnerwahl des Servers** steht nur Administratoren offen. Links stehen die Einstiege: das **Datenverzeichnis** von FerrumCloud, die Serverordner der Ablage, `/nas`, wenn es ihn gibt, und die **Wurzel (/)**. Oben kannst du einen Pfad eintippen und mit **Öffnen** hingehen, darunter stehen die Brotkrumen. Ein Klick markiert einen Ordner, Doppelklick oder Enter öffnet ihn, die Rücktaste geht eine Ebene hoch; auf dem Handy öffnet ein Tipp. **Diesen Ordner wählen** übernimmt den markierten Ordner, sonst den, in dem du stehst. Gezeigt werden nur Ordner, nie Dateien. Symlinks und Systemordner wie `/proc`, `/sys`, `/dev` und `/run` stehen ausgegraut da und lassen sich nicht öffnen. Darf FerrumCloud einen Ordner nicht lesen, steht das als Hinweis da; dann die Rechte auf dem Server (`PUID`, `PGID`) prüfen.
- **FerrumCloud selbst sichern**: nimmt das Datenverzeichnis von FerrumCloud mit, samt `secret.key` und einem frischen Schnappschuss der Datenbank, der unmittelbar vor jeder Sicherung entsteht. Zwischenspeicher (Vorschaubilder, Musik, Borg), Logs, Zwischendateien und die Kopien der Datenbank vor Updates bleiben draußen, sie lassen sich neu erzeugen.
- **Ausschlüsse und Kompression**, dazu der **Name der Archive**. Ein Muster je Zeile, etwa `sh:**/.cache` für jeden Ordner `.cache` samt Inhalt; ein neuer Plan beginnt mit einer Liste üblicher Ausschlüsse (Zwischenspeicher, `node_modules`, `@eaDir`, `#snapshot`, Papierkörbe, `Thumbs.db`, `tmp`), **Standard-Ausschlüsse ergänzen** fügt fehlende hinzu.
- **Zeitplan**: **Täglich** oder **Wöchentlich** zu einer Uhrzeit, **Stündlich** oder **Nur von Hand**. Stündlich läuft der Plan **alle n Stunden** (1 bis 12), wahlweise nur in einem **Zeitfenster**: die erste Sicherung zur ersten Uhrzeit, danach im gewählten Abstand, die letzte Uhrzeit zählt mit. Von 07:00 bis 22:00 alle 3 Stunden heißt also 07:00, 10:00, 13:00, 16:00, 19:00 und 22:00; ohne Zeitfenster läuft er rund um die Uhr ab 00:00 (alle 3 Stunden: 00:00, 03:00, 06:00 und so weiter). Ein Fenster darf über Mitternacht reichen, etwa 22:00 bis 06:00. Es gilt die Uhrzeit der Zeitzone des Servers, auch an den Tagen der Zeitumstellung.
- **Ausdünnen**: wie viele stündliche, tägliche, wöchentliche, monatliche und jährliche Archive bleiben, dazu wahlweise alle der letzten Tage. **Stündlich** darf leer bleiben; bei einem stündlichen Zeitplan solltest du dort etwas eintragen (etwa 24), sonst behält das Ausdünnen von jedem Tag nur das letzte Archiv. Die Werte kommen aus den Vorgaben des Repositorys, sonst fehlen sie und sind Pflicht.
- **Repositorys prüfen (borg check)**: **Monatlich**, **Wöchentlich**, **Nach jeder Sicherung** oder **Nie**, jeweils direkt nach einer geplanten Sicherung. Bei einem stündlichen Zeitplan heißt **Nach jeder Sicherung** bis zu 24 Prüfungen am Tag; dort genügt meist **Wöchentlich** oder **Monatlich**.
- **Probe-Wiederherstellung nach jeder geplanten Sicherung**: holt eine zufällige Datei aus dem neuen Archiv zurück und vergleicht die Größe, ohne etwas zu schreiben.
- **Verpasste Sicherungen nachholen, sobald die Quelle verfügbar ist**: ein fehlender oder leerer Quellordner, etwa eine nicht eingehängte Freigabe, wird übersprungen statt leer gesichert; FerrumCloud prüft danach alle fünf Minuten und startet den Plan, sobald alle Quellen wieder da sind.
- **Nach der Sicherung ausdünnen** und **Danach Platz freigeben**: beides ist vorgegeben und lässt sich abschalten, etwa wenn ein anderes Programm das übernimmt.

Ein Klick auf einen Plan, in der **Übersicht** oder unter **Pläne**, wählt ihn aus. Rechts erscheint seine Detailleiste: Zustand, Ziel, Zeitplan, letzter und nächster Lauf, letzte Prüfung, neuestes Archiv, belegter Platz und seine Repositorys (ein Klick öffnet deren **Archive**). Darüber stehen **Jetzt sichern** und **Bearbeiten**, darunter **Jetzt prüfen** und **Probe-Wiederherstellung**, oben neben dem Kreuz der Papierkorb zum Löschen, darunter der **Verlauf** mit den letzten 50 Läufen des Plans: Art (Sicherung, Prüfung, Probe-Wiederherstellung), Zustand, Beginn, Dauer und Meldung. Ein Klick auf einen Lauf klappt ihn auf und zeigt sein Protokoll; ein laufender zeigt dort seinen Fortschritt live und lässt sich abbrechen. Die Leiste ist in der Breite verstellbar, das Kreuz schließt sie, der Knopf mit dem i rechts in der Leiste oben (neben **Aktualisieren**) holt sie zurück; auf dem Handy erscheint sie als Blatt von unten. Ein Klick auf einen Lauf unter **Letzte Läufe** wählt seinen Plan und klappt den Lauf gleich auf, ebenso ein Hinweis über einen gescheiterten Lauf.

Ein Lauf zeigt seinen Fortschritt live, mit Protokoll. Unter **Schritte** steht, wie lange jeder Schritt gedauert hat: Sperren aufräumen, Sichern, Ausdünnen, Platz freigeben, bei einer Prüfung Prüfen, bei mehreren Repositorys je Repository. Hängende Sperren räumt FerrumCloud vorher auf, und bei vorübergehenden Fehlern versucht es die Sicherung bis zu dreimal. Danach dünnt es aus und gibt Platz frei. Scheitert ein Lauf oder endet er mit Warnungen, bekommen alle Administratoren einen Hinweis.

> **Tipp:** Die Kachel **Backup** auf der Übersicht warnt, solange kein Plan **FerrumCloud selbst sichern** eingeschaltet hat. Ohne `secret.key` sind nach einer Wiederherstellung alle gespeicherten Mail-Kennwörter und Backup-Passphrasen verloren, und niemand mit zweitem Faktor kommt mehr herein.

### Prüfen

Neben der regelmäßigen Prüfung kannst du in der Detailleiste eines Plans jederzeit **Jetzt prüfen** wählen; unter **Repositorys** prüfst du ein einzelnes Repository, dort auch **Gründlich prüfen (alle Daten lesen)**. Eine **Probe-Wiederherstellung** holt eine zufällige Datei aus dem neuesten Archiv und vergleicht sie, ohne etwas zu schreiben.

### Wiederherstellen

Unter **Archive** wählst du ein Repository und ein Archiv und blätterst durch seine Ordner. Wähle Dateien oder Ordner aus und klicke auf **Wiederherstellen**. FerrumCloud fragt **In welchen Ordner der Ablage?** und legt dort einen neuen Ordner an. Es überschreibt nie etwas Vorhandenes. Die Liste der Archive und die Ordner eines Archivs merkt sich FerrumCloud: sie stehen sofort da, ohne erneut beim Repository nachzufragen, und über der Liste steht, von wann der Stand ist. Nach einer Sicherung oder dem Löschen eines Archivs holt FerrumCloud die Liste von selbst neu, spätestens nach einem Tag; sichert ein anderer Rechner in dasselbe Repository, holt **Aktualisieren** in der Leiste den aktuellen Stand.

### Was hat sich geändert?

In der Liste der Archive zeigt **Unterschied zum vorherigen** neben einem Archiv, was sich seit dem Archiv davor geändert hat. Als vorheriges gilt das nächstältere Archiv derselben Reihe, also mit gleichem Namen bis auf Datum und Uhrzeit; gibt es keines, ist der Knopf ausgegraut. Mit dem Knopf daneben (**Vergleichen mit ...**) wählst du ein beliebiges anderes Archiv desselben Repositorys; das ältere der beiden gilt dann als das ältere Archiv.

Der Vergleich läuft auf dem Server im Hintergrund; bei großen Archiven auf einer Storage Box dauert er einige Minuten. Solange zeigt die Seite, wie viele Änderungen schon gefunden sind und wie lange er läuft, **Abbrechen** beendet ihn. Das Ergebnis wird gespeichert: öffnest du denselben Vergleich wieder, ist er sofort da. Während eines Vergleichs ist das Repository belegt, Sicherungen darauf warten so lange.

![Der Unterschied zwischen zwei Archiven](images/backup-diff.png)

Oben stehen die Zahlen: hinzugefügte, entfernte und geänderte Dateien, Dateien, bei denen sich nur Rechte, Besitzer oder Zeit geändert haben, und wie viele Daten dazugekommen und weggefallen sind. Ein Klick auf eine Zahl zeigt nur diese Einträge, ein zweiter wieder alle. Darunter siehst du, in welchen Ordnern sich am meisten getan hat; ein Klick auf einen Ordner grenzt alles auf ihn ein, die Pfadangabe darüber führt zurück. Ordner oberhalb der gesicherten Quellen werden übersprungen.

Die Liste nennt je Eintrag die Art der Änderung, Name und Ordner und die Größe der Änderung. **Filter** in der Leiste wählt die Arten, **Sortieren** ordnet nach Pfad oder nach Größe der Änderung, und das Suchfeld oben sucht im Pfad. Je Eintrag holt **Älteres** ihn aus dem älteren Archiv zurück (für entfernte und geänderte Dateien), **Neueres** aus dem neueren (für neue und geänderte). Wie beim Wiederherstellen oben landet er in einem neuen Ordner der Ablage, nichts wird überschrieben. Bei sehr vielen Änderungen zeigt die Seite die ersten 200 000.

### Ohne FerrumCloud wiederherstellen

Für den Ernstfall, wenn FerrumCloud selbst nicht mehr läuft, gibt es die Seite **Ohne FerrumCloud wiederherstellen**. Sie zeigt Schritt für Schritt, wie du mit Borg auf einem beliebigen Linux-Rechner an deine Daten kommst, mit den passenden Befehlen für deine Repositorys. Dafür brauchst du drei Dinge, die du getrennt aufbewahren solltest: die Passphrase, den exportierten Repository-Schlüssel und einen eigenen SSH-Zugang zum Ziel.

## Auf Server übertragen

Mit **Auf Server übertragen** bringst du einen Ordner der Ablage mit einem Klick auf einen Webserver, etwa die Dateien einer Website, die du in FerrumCloud bearbeitest. Übertragen wird per SFTP, angemeldet wird mit einem SSH-Schlüssel aus dem Backup. Auf dem Server braucht der Benutzer nur SFTP, eine Shell ist nicht nötig.

### Ein Ziel einrichten

1. Unter **Backup**, **SSH-Schlüssel** einen Schlüssel erzeugen und seinen öffentlichen Teil auf dem Webserver in `~/.ssh/authorized_keys` des Benutzers eintragen.
2. Auf der Seite **Auf Server übertragen** **Neues Ziel** wählen. Schneller geht es aus der Ablage: im Kontextmenü eines Ordners **Auf Server übertragen**. Hat der Ordner noch kein Ziel, öffnet sich ein neues mit diesem Ordner; hat er eins, öffnet sich gleich dessen Vorschau.
3. **Ordner in der Ablage**, **Server** (Name oder IP-Adresse), **Port** (Vorgabe 22), **Benutzer**, **SSH-Schlüssel** und **Zielordner auf dem Server** angeben, etwa `/var/www/html`.
4. **Verbindung testen**: FerrumCloud holt den Host-Schlüssel des Servers, zeigt seinen Fingerabdruck und listet den Zielordner auf. Vergleiche den Fingerabdruck mit dem Server (`ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`). Beim Speichern wird er gemerkt; zeigt der Server später einen anderen, scheitert jede Übertragung, bis du erneut testest und speicherst. Änderst du Server oder Port, ist ein neuer Test nötig.
5. Speichern.

Dazu gibt es:

- **Dateien auf dem Server löschen, die es im Ordner nicht gibt**: ausgeschaltet (Vorgabe) kommen nur neue und geänderte Dateien auf den Server. Eingeschaltet wird der Zielordner zur genauen Kopie des Ordners: alles andere darin wird gelöscht. Prüfe den Zielordner dann besonders genau und sieh dir vorher die Vorschau an.
- **Ausschlüsse**: ein Muster je Zeile, Vorgabe `.git/**` und `.DS_Store`. Ausgeschlossenes wird weder übertragen noch auf dem Server gelöscht. Der interne Ordner von FerrumCloud und Verknüpfungen (Symlinks) werden nie übertragen.
- **Automatisch übertragen**: **Nur von Hand** oder in festem Abstand von 15 Minuten bis einmal am Tag.

### Vorschau und Übertragen

Die **Vorschau** (Lupe) vergleicht den Ordner mit dem Server, ohne etwas zu ändern, und zeigt, was **Neu** ist, was **Geändert** wurde und was **Wird gelöscht**. Verglichen wird nach Größe und Änderungszeit. Aus der Vorschau überträgst du mit **Jetzt übertragen**. Eine Übertragung zeigt ihren Fortschritt live mit Protokoll und lässt sich abbrechen; was schon übertragen ist, bleibt dann auf dem Server. Scheitert eine Übertragung oder endet sie mit Warnungen, bekommen alle Administratoren einen Hinweis. Unter **Läufe** stehen die letzten 100 Übertragungen und Vorschauen eines Ziels.

Benennst du den Ordner in der Ablage um oder verschiebst ihn, zieht das Ziel mit. Löschst du ihn, scheitert die nächste Übertragung mit einer klaren Meldung; holst du ihn aus dem Papierkorb an dieselbe Stelle zurück, geht es weiter. FerrumCloud liest den Ordner mit den Rechten des Administrators, der das Ziel zuletzt gespeichert hat.

### Schreibrechte auf dem Server

FerrumCloud meldet sich als gewöhnlicher Benutzer an und kann kein `sudo`. Damit er in den Ordner des Webservers schreiben darf, bekommt er das Recht über die Gruppe des Webservers. Auf Debian oder Ubuntu mit der Gruppe `www-data` und dem Benutzer `deploy` sieht das etwa so aus:

```
sudo usermod -aG www-data deploy
sudo chgrp -R www-data /var/www/site
sudo chmod -R g+w /var/www/site
sudo find /var/www/site -type d -exec chmod g+s {} +
```

Die erste Zeile nimmt den Benutzer in die Gruppe auf (gilt ab der nächsten Anmeldung), die zweite und dritte geben der Gruppe den Ordner samt Schreibrecht, die letzte sorgt dafür, dass neue Dateien und Ordner ebenfalls der Gruppe gehören. Neue Dateien bekommen die Rechte, die der SFTP-Dienst vorgibt, meist nur Lesen für die Gruppe. Sollen auch andere Mitglieder der Gruppe sie ändern, stelle in `/etc/ssh/sshd_config` die Zeile `Subsystem sftp internal-sftp -u 0002` ein und starte den SSH-Dienst neu.

## Verbindungen

Unter **Einstellungen**, **Verbindungen** richtest du Server ein, die die rechte Hälfte der [Zwei-Fenster-Ansicht](03-files.html#mit-einem-server-arbeiten) öffnen kann. Verbunden wird per SFTP; auf dem Server braucht der Benutzer nur SFTP, keine Shell.

![Die Seite Verbindungen](images/connections.png)

1. **Neue Verbindung** wählen und **Name**, **Server** (Name oder IP-Adresse), **Port** (Vorgabe 22) und **Benutzer** angeben.
2. Die Anmeldung wählen: **SSH-Schlüssel** aus dem Backup (der öffentliche Teil steht auf dem Server in `~/.ssh/authorized_keys` des Benutzers) oder **Kennwort**. Das Kennwort wird verschlüsselt gespeichert und verlässt den Server nie; ein Schlüssel ist trotzdem die bessere Wahl. Beim Bearbeiten bleibt ein leeres Kennwortfeld beim gespeicherten Kennwort.
3. Wahlweise einen **Startordner** angeben, etwa `/var/www`; leer öffnet die Hälfte das Heimatverzeichnis des Benutzers.
4. **Verbindung testen**: FerrumCloud holt den Host-Schlüssel, zeigt seinen Fingerabdruck, meldet sich zur Probe an und nennt die Einträge im Startordner. Vergleiche den Fingerabdruck mit dem Server (`ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`). Gespeichert wird nur mit genau diesem Fingerabdruck; zeigt der Server später einen anderen, scheitert jede Verbindung, bis du erneut testest und speicherst.
5. Speichern. Das Symbol mit den zwei Spalten öffnet die Ablage gleich mit dieser Verbindung rechts.

Die Ziele von [Auf Server übertragen](#auf-server-übertragen) stehen im Umschalter der rechten Hälfte ebenfalls zur Wahl, mit ihrem Zielordner als Startordner; dafür ist keine eigene Verbindung nötig. Was du auf dem Server tun darfst, bestimmen dort die Rechte des Benutzers (siehe [Schreibrechte auf dem Server](#schreibrechte-auf-dem-server)).

## System

![Die Seite System](images/system.png)

Die Seite **System** zeigt die Version und alle **Jobs**, also die Aufgaben, die regelmäßig im Hintergrund laufen: Ordner abgleichen, Eingänge bearbeiten, Mails abrufen, Beobachtungen prüfen, Papierkorb leeren, Musik einlesen und so weiter. Du siehst, wann jeder Job zuletzt lief und ob er Fehler hatte, und kannst ihn mit **Jetzt ausführen** sofort starten.

### Schriften für den Office-Editor

FerrumCloud bringt für den Office-Editor einen Satz freier Schriften mit: DejaVu, Liberation (gleich breit wie Arial, Times New Roman und Courier New), Carlito und Caladea (gleich breit wie Calibri und Cambria), Noto Sans und Noto Serif, Roboto, Open Sans, Lato, Montserrat, Source Sans 3, Source Serif 4, Oswald, Nunito und Inter. Schriften für Chinesisch, Japanisch und Koreanisch sind nicht dabei.

Eigene Schriften legst du in den Ordner `fonts` im Datenverzeichnis (im Container `/data/fonts`, Unterordner sind erlaubt; TrueType und OpenType: `.ttf`, `.otf`, `.ttc`, `.otc`). FerrumCloud liest sie beim Start ein und erneut, sobald jemand einen Office-Editor öffnet, nachdem sich der Ordner geändert hat. Sie erscheinen dann in der Schriftliste, werden beim Anzeigen und im PDF verwendet und sind nur für angemeldete Konten abrufbar. Lässt sich die Liste nicht erzeugen, gilt die mitgelieferte, und das Protokoll nennt den Grund.

### Diagnose

FerrumCloud passt auf sich selbst auf. Bleibt etwas hängen, etwa weil die Datenbank nicht antwortet oder eine Anfrage ungewöhnlich lange läuft, schreibt es von selbst einen Bericht nach `data/logs` und gibt allen Administratoren einen Hinweis.

Im Abschnitt **Diagnose** findest du diese Berichte mit **Herunterladen** und **Löschen**. **Stapelabzug jetzt** legt sofort einen Bericht an. Ein ausführliches Log schaltest du in den Einstellungen mit **Diagnose-Log mitschreiben** ein. Kennwörter, Inhalte von Dateien und Mails und andere private Angaben stehen nie in einem Log.

Das Log hält auch Probleme bei der Wiedergabe im Musik-Player fest: Aussetzer, Abbrüche, Neuladen und Fehler, jeweils mit Format, Stelle, Pufferstand und Browser, aber ohne Titel, Dateinamen oder Pfade. Kommt es beim Hören zu Aussetzern, schalte das Diagnose-Log ein und schau nach Zeilen mit "music playback".

Antwortet die Seite gar nicht mehr, legt dieser Befehl auf dem Server einen Bericht ab, ohne etwas anzuhalten:

```
docker kill -s USR1 ferrumcloud
```

## Notfallzugang

Hast du dein Kennwort vergessen und keinen Wiederherstellungscode mehr, hilft ein Befehl auf dem Server. Setze dabei deine `PUID` und `PGID` ein, damit die Datenbank nicht dem Benutzer root gehört:

```
docker compose exec -u 1000:1000 ferrumcloud ferrumcloud reset-access <benutzername>
```

Das Konto bekommt ein neues, zufälliges Kennwort, das einmal angezeigt wird. Der zweite Faktor wird zurückgesetzt, alle Sitzungen und App-Kennwörter werden beendet, und bei der nächsten Anmeldung richtest du den zweiten Faktor neu ein.

## Über FerrumCloud

Im Kontomenü öffnet **Über FerrumCloud** eine Seite im Bereich **Konto**. Sie zeigt allen Angemeldeten die Version, die Lizenz AGPL-3.0, einen Link zum Quelltext und alle Projekte, auf denen FerrumCloud aufbaut, mit Zweck und Lizenz. Dazu siehst du, welche externen Programme auf dem Server vorhanden sind, etwa die Texterkennung oder BorgBackup.
