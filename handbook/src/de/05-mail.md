---
title: Mail
description: Postfächer einrichten, lesen, schreiben, Entwürfe, Anhänge in die Ablage, Mail in den Eingang, Einladungen, Termine aus Mails und offline lesen
---

# Mail

FerrumNix liest und schreibt Mails direkt auf deinem Mailserver, so wie ein Mailprogramm. Es spiegelt dein Postfach nicht, sondern fragt den Server jedes Mal; nur die Liste wird kurz zwischengespeichert, damit sie schnell erscheint. Dazu kommt, was ein gewöhnliches Mailprogramm nicht kann: Anhänge mit einem Klick in deine Ablage legen, eine Mail als PDF in deinen Eingang schicken oder einen Termin aus ihr machen.

![Mail mit Ordnern, Liste und geöffneter Mail](images/mail.png)

## Ein Postfach einrichten

Beim ersten Öffnen von **Mail** bietet FerrumNix **Postfach einrichten** an. Später erreichst du alle Postfächer über **Postfächer verwalten** unten in der Leiste von Mail. Das ist eine eigene Seite mit demselben Inhalt wie **Postfächer** beim Mailabruf der Sicht Dokumente; **Postfach anlegen** in der Leiste darüber legt ein weiteres an: ein Postfach wird einmal eingerichtet und dient dann dem Mail-Client und, wenn du willst, dem automatischen Abruf in den Eingang.

![Die Seite Postfächer verwalten in Mail](images/mail-accounts.png)

| Feld | Bedeutung |
|---|---|
| **Name** | Wie das Postfach in FerrumNix heißt, etwa "Private Mails" |
| **IMAP-Server**, **Port**, **Verschlüsselung** | Zum Lesen; meist TLS auf Port 993 |
| **Benutzername**, **Kennwort** | Dein Zugang |
| **Eigene Mailadresse (optional)** | Absender beim Schreiben |
| **Im Mail-Client zeigen** | Das Postfach erscheint unter Mail |
| **Senden (SMTP)** | **SMTP-Server**, Port, Verschlüsselung; Benutzer und Kennwort leer heißt: wie beim IMAP-Zugang |
| **Anzeigename beim Senden (optional)** | Etwa "Anna Muster" |
| **Signatur** | Als Text und auf Wunsch mit Formatierung |

Mit **Verbindung testen** und **SMTP testen** prüfst du beide Wege. FerrumNix verbindet sich nur verschlüsselt, mit TLS oder STARTTLS.

Unter **Offline verfügbar** wählst du außerdem, welche Ordner dieses Gerät ohne Netz bereithält, siehe [Mail offline](#mail-offline).

## Lesen

Links stehen deine Postfächer mit ihren Ordnern, in der Mitte die Liste, rechts die geöffnete Mail. Die Breite der Liste stellst du an ihrer Kante ein. Neue Mails erscheinen sofort in der Liste und in der Zahl an der Symbolleiste, wenn der Mailserver das unterstützt (IMAP IDLE, das können die meisten). Sonst aktualisiert sich die Liste jede Minute von selbst, solange die Seite sichtbar ist.

Ungelesene Mails stehen fett. Mit den Tasten bewegst du dich schnell durch die Liste:

| Taste | Wirkung |
|---|---|
| <kbd>J</kbd> oder <kbd>Pfeil ab</kbd> | Nächste Mail |
| <kbd>K</kbd> oder <kbd>Pfeil auf</kbd> | Vorige Mail |
| <kbd>Umschalt</kbd>+<kbd>Pfeil ab</kbd> oder <kbd>Pfeil auf</kbd> | Auswahl erweitern, ohne zu öffnen |
| <kbd>S</kbd> | Markieren oder Markierung entfernen |
| <kbd>U</kbd> | Gelesen oder ungelesen |
| <kbd>Entf</kbd> | Löschen |
| <kbd>C</kbd> | Neue Mail |
| <kbd>R</kbd>, <kbd>A</kbd>, <kbd>F</kbd> | Antworten, Allen antworten, Weiterleiten |

Mehrere Mails wählst du über die Kästchen, mit <kbd>Strg</kbd> oder <kbd>Umschalt</kbd>. Die Aktionsleiste über der Liste steht immer da und wirkt auf die ausgewählten Mails, sonst auf die offene: **Als gelesen markieren**, **Als ungelesen markieren**, **Markieren**, **Verschieben nach** und **Löschen**. Mails lassen sich auch mit der Maus auf einen Ordner links ziehen.

**Löschen** verschiebt in den Papierkorb deines Mailservers. Im **Papierkorb** und im **Spam** steht oben ein Knopf **Papierkorb leeren** bzw. **Spam leeren**, der dort alle Mails endgültig löscht.

Mit einem Rechtsklick auf einen Ordner legst du einen **Unterordner** an, benennst ihn um oder löschst ihn.

### Sicher anzeigen

HTML-Mails zeigt FerrumNix in einem abgeschotteten Rahmen, in dem keine Skripte laufen. Bilder aus dem Netz lädt es zunächst nicht, denn sie verraten dem Absender, wann du die Mail geöffnet hast. Stattdessen steht oben ein Hinweis mit **Bilder anzeigen**. Über **Immer anzeigen** merkst du dir einen Absender oder alle Absender einer Domain.

Auch dann lädt nicht dein Browser die Bilder, sondern der Server, und bettet sie in die Mail ein. Der Absender sieht also nur deinen Server, nicht dein Gerät.

### Suchen

Das Suchfeld oben sucht in Mail, sobald du dort bist. Unter **Filter** grenzt du auf **Nur ungelesene** oder **Nur markierte** ein, und **In allen Ordnern suchen** sucht über alle Ordner des Postfachs. Die Suche läuft auf dem Mailserver; so findest du auch ältere Mails, die nicht in der Liste stehen.

## Schreiben

**Schreiben** (oder <kbd>C</kbd>) öffnet ein neues Fenster. **Antworten**, **Allen antworten** und **Weiterleiten** findest du in der geöffneten Mail und im Kontextmenü der Liste; **Als Anhang weiterleiten** schickt die ganze Mail als Datei mit.

![Das Schreibfenster](images/mail-compose.png)

- **An** nimmt Adressen als Chips auf, nach einem Klick auf **Kopie, Blindkopie** auch die Felder für Kopie und Blindkopie; trenne sie mit Komma, Semikolon oder <kbd>Enter</kbd>. Beim Tippen schlägt FerrumNix Adressen als „Name &lt;Adresse&gt;“ vor: aus deinen Kontakten, von deinen zuletzt verwendeten Empfängern und von Absendern, die dir geschrieben haben. Mit den Pfeiltasten wählst du, <kbd>Enter</kbd> übernimmt. Absender wie "noreply" schlägt es nicht vor. Wählst du eine Gruppe deiner Kontakte, kommen alle ihre Mitglieder hinein.
- Der Text lässt sich mit der kleinen Werkzeugleiste formatieren: **Fett**, **Kursiv**, **Liste**, **Link**, **Zitat** und **Formatierung entfernen**.
- **Anhängen** fügt Dateien von deinem Gerät hinzu, **Aus der Ablage** Dateien aus FerrumNix, **Aus den Dokumenten** Dokumente aus der Sicht Dokumente (Suche nach Titel, mehrere auf einmal; es genügt, das Dokument lesen zu dürfen). Aus der Sicht Dokumente heraus öffnet **Per Mail senden** gleich ein neues Schreiben mit den Dokumenten als Anhang. Du kannst Dateien auch ins Fenster ziehen oder einfügen.
- Deine Signatur steht automatisch unter der Mail.

<kbd>Strg</kbd>+<kbd>Enter</kbd> sendet, <kbd>Strg</kbd>+<kbd>S</kbd> speichert einen Entwurf. Nach dem Senden landet eine Kopie im Ordner **Gesendet**.

### Entwürfe

FerrumNix speichert deinen Entwurf alle 30 Sekunden und beim Schließen auf dem Mailserver, im Ordner **Entwürfe**. So findest du ihn auch in jedem anderen Mailprogramm wieder. Eine Mail aus dem Ordner Entwürfe öffnet sich direkt im Schreibfenster. **Verwerfen** löscht nach einer Rückfrage auch den gespeicherten Entwurf.

## Mail und der Rest von FerrumNix

### Anhänge in die Ablage

Bei jedem Anhang steht **In der Ablage speichern**, darüber **Alle Anhänge in der Ablage speichern**. Du wählst einen Ordner, und gibt es dort schon eine Datei gleichen Namens, hilft der bekannte Dialog für Konflikte aus der [Ablage](03-files.html#wenn-ein-name-schon-vergeben-ist).

### Mail in den Eingang

**In den Eingang** legt die Mail als PDF mit allen Anhängen in einen Eingang der Sicht Dokumente, genau wie der automatische Abruf. Du wählst den **Eingang** und ob die Mail danach in einen anderen Ordner verschoben werden soll.

### Kontakte

Ist der Absender schon in deinen Kontakten, führt **Kontakt öffnen** zu ihm. Sonst legst du ihn mit **Zu Kontakten hinzufügen** in einem Adressbuch deiner Wahl an.

### Einladungen

Enthält eine Mail eine Einladung zu einem Termin, erscheint über dem Text eine Karte mit **Wann**, **Wo**, **Organisator** und **Teilnehmer**. Mit **Zusagen**, **Vielleicht** oder **Absagen** trägst du den Termin in einen Kalender deiner Wahl ein und schickst die Antwort an den Organisator. Antworten auf deine eigenen Einladungen übernimmst du mit **Im Termin übernehmen**, Absagen mit **Aus dem Kalender entfernen**.

### Termine aus Mails

**Termin anlegen** (das Kalendersymbol in der geöffneten Mail) macht aus einer Mail einen Termin. FerrumNix sucht in Betreff und Text nach einem Datum und einer Uhrzeit, etwa "am 3.12. um 14:30", nach einem Ort in Zeilen wie "Ort:" und füllt den Termin damit vor. Findet es kein Datum, schlägt es morgen um 9 Uhr vor und sagt dir das. Der Termin bleibt mit der Mail verknüpft.

**Mit Termin verknüpfen** hängt die Mail an einen vorhandenen Termin. Verknüpfte Termine stehen über der Mail unter **Verknüpft mit Termin**, und im Termin führt **Mail öffnen** zurück zur Mail.

## Mail offline

Anders als sonst in FerrumNix musst du für Mail nichts von Hand markieren: Auf jedem Gerät, das offline lesen kann, hält FerrumNix von jedem Postfach die gewählten Ordner bereit, in der Vorgabe nur den Posteingang. Je Ordner sind das die neuesten 200 Mails samt Anhängen bis 5 MB.

Welche Ordner das sind, wählst du in **Postfächer verwalten** unter **Offline verfügbar**; die Wahl gilt nur für dieses Gerät. Ohne Netz zeigt Mail die gespeicherten Ordner mit einem ruhigen Hinweis. Schreiben, Verschieben, Löschen und Suchen gehen dann nicht, und beim Öffnen wird offline nichts als gelesen markiert. Mehr dazu im Kapitel [Unterwegs](12-mobile.html#offline-lesen).

## Auf dem Handy

Auf dem Handy wechseln sich Liste und Mail ab. Geschrieben wird über den runden Knopf unten rechts. Die Zurück-Taste des Handys schließt eine geöffnete Mail oder das Schreibfenster und bringt dich zur Liste desselben Ordners zurück; ein angefangener Text bleibt dabei als Entwurf erhalten.
