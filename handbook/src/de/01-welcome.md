---
title: Willkommen
description: Was FerrumCloud ist, Installation, Ersteinrichtung, Anmeldung mit zweitem Faktor und die Oberfläche im Überblick
---

# Willkommen

Irgendwo auf einem NAS im Flur liegt ein Ordner "Scans", daneben einer "Scans neu", ein Wiki, das niemand mehr pflegt, ein Export der Lesezeichen von vor Jahren und ein Sicherungsskript, von dem du hoffst, dass es noch läuft. FerrumCloud holt all das wieder zusammen.

Dieses Kapitel erklärt, was FerrumCloud kann, wie du es installierst und einrichtest und wie die Oberfläche aufgebaut ist. Wenn dir jemand ein Konto angelegt hat und du dich nur zurechtfinden willst, springst du direkt zu [Die Anmeldung](#die-anmeldung).

## Was FerrumCloud kann

FerrumCloud fasst Aufgaben zusammen, für die sonst einzelne Programme laufen müssten:

| Bereich | Was du damit machst |
|---|---|
| **Ablage** | Dateien hochladen, ansehen, ordnen, teilen; Ordner des NAS einbinden |
| **Dokumente** | Briefe und Rechnungen per Texterkennung durchsuchbar machen, verschlagworten und ablegen |
| **Wiki** | Notizen und Anleitungen in Markdown schreiben und auf Wunsch als Website veröffentlichen |
| **Mail** | Postfächer lesen und schreiben, Anhänge ablegen, Mails in den Eingang legen |
| **Kontakte und Kalender** | Adressbücher und Kalender, abgeglichen mit Handy und Thunderbird |
| **Musik** | Deine Alben im Browser hören, mit Wiedergabelisten, Bewertungen und Tag-Editor |
| **Bücher** | E-Books lesen, mit Lesestand und Markierungen auf jedem Gerät |
| **Lesezeichen** | Lesezeichen für alle Browser und das Handy, auf Wunsch abgeglichen |
| **Beobachten** | Neue Versionen von GitHub-Projekten und Änderungen an Webseiten melden lassen |
| **Backup** | Den Server mit Borg sichern, prüfen und wiederherstellen (für Administratoren) |

Dazu kommen die Dinge, die zwischen diesen Bereichen passieren: eine Anmeldung, eine Suche über alles, Hinweise in der Glocke und auf dem Handy, und Querverbindungen, etwa ein Mail-Anhang, der mit einem Klick in deiner Ablage landet.

## Installation

FerrumCloud läuft als ein einzelner Container. Das Abbild liegt öffentlich unter `ghcr.io/bitpainter75/ferrumcloud`; du brauchst kein Konto, um es zu laden.

### Mit Docker Compose

Im Repository liegt eine fertige Vorlage `docker-compose.yml`. Lege sie in einen Ordner auf deinem Server und starte FerrumCloud:

```
docker compose pull
docker compose up -d
```

Danach öffnest du `http://<server>:8080` im Browser. Alle Daten landen im Ordner `data` neben der Vorlage.

Ein paar Einstellungen in der Vorlage lohnen einen Blick:

| Einstellung | Wozu |
|---|---|
| `PUID` und `PGID` | Benutzer und Gruppe, unter denen FerrumCloud läuft, damit neue Dateien dem richtigen Konto gehören |
| `TZ` | Zeitzone, etwa `Europe/Berlin`; bestimmt Zeiten in Dateinamen und im Kalender |
| `FERRUMCLOUD_SECURE_COOKIES` | auf `true`, sobald FerrumCloud über HTTPS erreichbar ist |
| `FERRUMCLOUD_TRUST_PROXY` | auf `true` hinter einem Reverse Proxy |
| `FERRUMCLOUD_PUBLIC_URL` | die Adresse, unter der man FerrumCloud von außen erreicht |

Für Benachrichtigungen auf dem Handy, den Abgleich mit dem Handy und die Installation als App brauchst du HTTPS. Am einfachsten setzt du dafür einen Reverse Proxy vor FerrumCloud.

### Auf einem Synology

Die Vorlage `docker-compose.synology.yml` ist für den Container Manager gedacht: Daten unter `/volume1/docker/ferrumcloud/data`, deine Freigaben eingehängt, damit du sie in FerrumCloud als Bereiche hinzufügen kannst, und HTTPS über den Reverse Proxy des DSM.

Setze `PUID` und `PGID` auf das Konto, dem deine Freigaben gehören. Welche Nummern das sind, zeigt dir `id <konto>` auf dem NAS.

Trage unter `dns` die LAN-Adresse deines Routers oder DNS-Servers ein. Läuft der DNS-Server auf dem NAS selbst, erreicht der Container ihn sonst nicht: Sicherungen auf eine Storage Box, Postfächer und Beobachtungen scheitern dann mit einem Verbindungsfehler.

> **Tipp:** Solange du FerrumCloud ausprobierst, binde Ordner deines NAS ein, statt deine einzige Kopie hineinzuschieben, und lass deine gewohnte Sicherung noch eine Weile laufen.

### Updates

Ein Update ist dasselbe wie die Installation: `docker compose pull` und `docker compose up -d`. Braucht eine neue Fassung Änderungen an der Datenbank, legt FerrumCloud vorher eine vollständige Kopie unter `data/backup/pre-update/` an. Gelingt diese Kopie nicht, startet es gar nicht erst. Die letzten fünf Kopien bleiben liegen.

## Die Ersteinrichtung

![Die Ersteinrichtung: das Administratorkonto anlegen](images/setup.png)

Beim allerersten Aufruf begrüßt dich **Willkommen bei FerrumCloud**. Hier legst du das Administratorkonto an: Benutzername, Kennwort und **Kennwort wiederholen**, dann **Konto anlegen**. Das Kennwort muss mindestens 8 Zeichen lang sein; ein Administrator kann die Grenze später höher setzen.

Gleich nach der ersten Anmeldung richtest du den zweiten Faktor ein. Für Administratoren ist er Pflicht, ohne ihn geht es nicht weiter.

### Zweiten Faktor einrichten

Der Dialog **Zweiten Faktor einrichten** zeigt einen QR-Code. Scanne ihn mit einer Authenticator-App auf deinem Handy, oder tippe den **Geheimen Schlüssel** darunter ab. Auf dem Handy selbst öffnet **In der Authenticator-App öffnen** die App direkt. Danach gibst du den sechsstelligen Code ein, den die App zeigt, und klickst auf **Bestätigen**.

Jetzt bekommst du zehn **Wiederherstellungscodes**. Diese Codes gibt es nur in diesem Moment zu sehen. Jeder gilt genau einmal anstelle des Codes aus der App, für den Tag, an dem dein Handy nicht zur Hand ist. Kopiere sie mit **Kopieren** oder lade sie **Als Textdatei** herunter und bewahre sie getrennt vom Handy auf, etwa im Kennwortmanager oder ausgedruckt. Mit **Gespeichert, weiter** geht es in die Anwendung.

## Die Anmeldung

![Die Anmeldeseite](images/login.png)

Zum **Anmelden** gibst du Benutzername und Kennwort ein. Hast du einen zweiten Faktor, fragt FerrumCloud danach den **Code aus der Authenticator-App** ab.

Ist dein Handy nicht zur Hand, klickst du auf **Telefon nicht zur Hand? Wiederherstellungscode verwenden** und gibst einen deiner Wiederherstellungscodes ein. Bindestriche, Leerzeichen und Groß- oder Kleinschreibung spielen dabei keine Rolle. Nach so einer Anmeldung bekommst du einen Hinweis in der Glocke, damit es auffällt, falls es nicht du warst.

Wie viele Codes noch offen sind, siehst du im Bereich **Konto** auf der Seite **Wiederherstellungscodes** (Kontomenü oben rechts). Dort erzeugst du mit **Neue Codes erzeugen** einen frischen Satz; alle bisherigen werden damit ungültig. Werden die Codes knapp, erinnert dich ein Hinweis oben auf jeder Seite daran.

Unter dem Knopf **Anmelden** führt der Link **Hilfe** zu diesem Handbuch, auch ohne Anmeldung.

> **Tipp:** Nach zehn falschen Versuchen sperrt FerrumCloud die Anmeldung für ein paar Minuten. Hast du dich ausgesperrt und keinen Code mehr, hilft der [Notfallzugang](12-administration.html#notfallzugang) auf dem Server.

## Die Oberfläche im Überblick

FerrumCloud ist auf jeder Seite gleich aufgebaut. Wenn du dich einmal zurechtgefunden hast, findest du dich überall zurecht.

![Die Ablage mit Symbolleiste, Bereichsleiste, Inhalt und Statusleiste](images/files.png)

### Die Symbolleiste

Ganz links steht eine schmale Leiste mit einem Symbol je Abschnitt: **Übersicht**, **Meine Dateien**, **Dokumente**, **Mail**, **Kalender**, **Kontakte**, **Wikis**, **Bücher**, **Musik**, **Lesezeichen** und **Beobachten**. Der aktive Abschnitt ist farbig hinterlegt. Kleine Zahlen an **Dokumente**, **Mail** und **Beobachten** zeigen dir, was seit deinem letzten Besuch dort neu ist: Dokumente, die in deinen Eingängen angekommen sind, neue ungelesene Mails im Posteingang und neue Releases oder Änderungen. Öffnest du den Abschnitt, verschwindet die Zahl. Was noch offen ist, siehst du im Abschnitt selbst: die Eingänge mit ihrer Zahl, ungelesene Mails fett, ungesehene Beobachtungen hervorgehoben. FerrumCloud merkt sich den letzten Besuch je Konto, er gilt also auf jedem Gerät. Hinter **Wikis** steckt eine Liste aller Wikis, die du lesen darfst.

Administratoren finden als letzten Eintrag **Einstellungen**. Dahinter liegen die Einstellungen der Installation, die Konten, die Bereiche, das System und das Backup.

### Die Bereichsleiste

Rechts daneben steht die Leiste des aktuellen Abschnitts. Ganz oben ist das eine Suchfeld der App. Es sucht immer dort, wo du gerade bist: in Mail heißt es "In Mail suchen", in der Musik sucht es in der Musik. Auf Seiten ohne eigene Liste sucht es in der Ablage. Darunter folgen Ordner, Filter oder Listen des Abschnitts.

Die Breite der Leiste kannst du an ihrer Kante mit der Maus ziehen; ein Doppelklick auf die Kante setzt sie zurück.

### Kopfleiste und Leiste über dem Inhalt

Oben rechts sitzen die **Glocke** mit deinen Hinweisen und das **Kontomenü** mit deinem Anfangsbuchstaben. Im Kontomenü findest du:

- **Erscheinungsbild**: Thema (Dunkel, Hell, Grau dunkel, Grau hell, Blaugrau), Akzentfarbe und Akzentstärke
- **Benachrichtigungen**: Hinweise auf diesem Gerät, siehe [Unterwegs](11-mobile.html#benachrichtigungen-auf-dem-gerät)
- **Offline verfügbar**: was dieses Gerät ohne Netz lesen kann
- **Wiederherstellungscodes** (nur mit zweitem Faktor)
- **Geräte und App-Kennwörter**: für Handy, Thunderbird und Floccus
- **Hilfe**: dieses Handbuch, siehe [Die Hilfe](#die-hilfe)
- **Über FerrumCloud**: Version, Lizenz und alle verwendeten Projekte
- **Sprache**: Deutsch, Englisch oder **Wie der Browser**
- **Abmelden**

Sprache und Erscheinungsbild gehören zu deinem Konto und gelten auf jedem Gerät, an dem du dich anmeldest.

### Der Bereich Konto

Erscheinungsbild, Kennwort ändern, Benachrichtigungen, Offline verfügbar, Geräte und App-Kennwörter, Wiederherstellungscodes und Über FerrumCloud sind eigene Seiten im Bereich **Konto**. Ein Klick im Kontomenü öffnet die passende Seite; links in der Leiste stehen alle Seiten des Kontos, die offene ist hervorgehoben. Jede Seite hat eine eigene Adresse, die Zurück-Taste des Browsers und des Handys führt wieder dorthin, wo du vorher warst. Auf dem Handy erreichst du den Bereich auch über **Mehr** und **Konto**.

![Der Bereich Konto mit der Seite Erscheinungsbild](images/account.png)

#### Kennwort ändern

Auf der Seite **Kennwort ändern** gibst du dein **Bisheriges Kennwort** und zweimal das **Neue Kennwort** ein; hast du einen zweiten Faktor eingerichtet, dazu den Code aus der Authenticator-App. Wie lang ein Kennwort mindestens sein muss, legt die Installation fest, die Seite nennt die Zahl. Mit **Auf allen anderen Geräten abmelden** endet jede andere Sitzung deines Kontos, die auf diesem Gerät bleibt bestehen.

![Die Seite Kennwort ändern](images/account-password.png)

Hast du einen [Passwort-Tresor](14-passwords.html), wird er im selben Schritt an das neue Kennwort gebunden: entweder ändert sich beides oder nichts. Verlangt dein Tresor beim Entsperren einen Code, öffne ihn vorher einmal; die Seite sagt dir dann Bescheid. Setzt dagegen ein Administrator dein Kennwort neu, öffnet sich der Tresor danach nur noch mit seinem Wiederherstellungsschlüssel.

Wie in den übrigen Abschnitten öffnen Einstellungen und Verwaltung, die über ein Menü oder einen Eintrag in der Leiste erreichbar sind, eine eigene Seite statt eines Fensters über der Seite: etwa **Postfächer verwalten** in Mail, **Adressbücher** in den Kontakten, **Auf dem Handy einrichten** im Kalender, **Importieren** und **Mit Browsern abgleichen (Floccus)** in den Lesezeichen, **Anpassen** in der Übersicht und **Veröffentlichen** in der Wiki-Ansicht. Kleine Rückfragen und Formulare zu einem einzelnen Eintrag (etwa ein Termin, ein Kontakt oder ein Lesezeichen) erscheinen weiter als Dialog.

Jede Seite hat eine Leiste mit immer demselben Aufbau: links der Knopf **Neu**, daneben Symbol und Name des Orts (in der Ablage die Brotkrumen), rechts die Werkzeuge in fester Reihenfolge: **Filter**, **Sortieren**, **Ansicht**, **Aktualisieren** und das Zahnrad für Einstellungen des Abschnitts. Auf einem breiten Bildschirm (ab 1100 Pixel Fensterbreite) steht sie in der Kopfleiste selbst, links von Glocke und Konto, und spart so eine Reihe. Ist das Fenster schmaler, steht sie in einer eigenen Reihe über dem Inhalt. Übersicht, Wiki und die Seiten der Einstellungen haben keine solche Leiste; dort stehen ihre eigenen Werkzeuge in der Kopfleiste.

Wählst du Einträge aus, etwa Dateien oder Dokumente, erscheint oben eine Aktionsleiste mit allem, was du mit der Auswahl tun kannst. Auf einem breiten Bildschirm nimmt sie den Platz von **Neu**, Ort und Werkzeugen ein und bekommt die ganze Breite; hebst du die Auswahl auf, ist die Leiste wieder da. Ziehst du Dateien mit der Maus, erscheinen die Brotkrumen auch während einer Auswahl, damit du auf einen übergeordneten Ordner ablegen kannst. Ist wenig Platz, verschwinden zuerst die Beschriftungen weniger wichtiger Knöpfe; die Symbole bleiben, und ein Tooltip verrät ihre Bedeutung.

### Die Statusleiste

Am unteren Rand zeigt eine schmale Statusleiste links, was die aktuelle Seite meldet, etwa die Zahl der Elemente oder der ausgewählten Einträge. Rechts stehen die Verbindung zum Server, die Dokumente, die in deinen Eingängen warten, alle ungelesenen Mails im Posteingang, der Name der Installation und die Version. Anders als die Zahlen an den Symbolen zeigt die Statusleiste also alles, was offen ist.

### Auf dem Handy

Auf dem Handy ersetzt eine untere Leiste Symbolleiste und Statusleiste. Sie bietet **Übersicht**, **Meine Dateien**, **Dokumente**, **Mail** und **Mehr**. **Mehr** öffnet eine Schublade mit allen Abschnitten als Raster, darüber die Suche und darunter die Leiste der aktuellen Seite. Die Zahlen für Neues seit dem letzten Besuch stehen an den Symbolen der unteren Leiste und der Schublade; die Zahl an **Mehr** fasst die Abschnitte zusammen, die nur in der Schublade stehen, etwa **Beobachten**.

Die Kopfleiste ist auf dem Handy aufgeräumt: Menü, Name des Abschnitts, Glocke und Konto. Filter, Sortierung und Aktionen stehen in einer eigenen Reihe darunter, die du seitlich wischen kannst. Mehr dazu im Kapitel [Unterwegs](11-mobile.html).

### Kontextmenüs und Auswahl

Fast überall gilt: ein Klick wählt aus, ein Doppelklick öffnet. Mit <kbd>Strg</kbd> ergänzt du die Auswahl, mit <kbd>Umschalt</kbd> wählst du einen ganzen Bereich. Ein Rechtsklick öffnet das Kontextmenü. Auf dem Handy öffnet ein Tipp, und ein langes Drücken bringt das Kontextmenü.

Rückfragen erscheinen als Dialog in FerrumCloud selbst. Mit <kbd>Esc</kbd> schließt du den obersten Dialog; liegen mehrere übereinander, bleibt der darunter offen.

### Die Hilfe

Dieses Handbuch steckt auch in FerrumCloud selbst. **Hilfe** im Kontomenü öffnet es in einem neuen Tab, und zwar gleich beim Kapitel zur Seite, auf der du gerade bist: aus der Ablage das Kapitel [Die Ablage](03-files.html), aus Mail das Kapitel [Mail](06-mail.html) und so weiter. Am Rechner geht das am schnellsten mit <kbd>F1</kbd>, auf dem Handy über **Mehr** und **Hilfe**.

Das Handbuch erscheint in der Sprache, die du für FerrumCloud gewählt hast. Oben im Handbuch führt **Zurück zu FerrumCloud** wieder in die App.
