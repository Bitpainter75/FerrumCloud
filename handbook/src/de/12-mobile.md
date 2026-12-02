---
title: Unterwegs: Handy, Offline und Benachrichtigungen
nav: Unterwegs
description: FerrumCloud als App installieren, die Oberfläche auf dem Handy, Inhalte offline lesen und Benachrichtigungen auf dem Gerät
---

# Unterwegs: Handy, Offline und Benachrichtigungen

FerrumCloud ist auf dem Handy genauso zu Hause wie am Schreibtisch. Es läuft im Browser, lässt sich aber wie eine App auf den Startbildschirm legen, liest ausgewählte Inhalte auch ohne Netz und meldet sich, wenn etwas Neues ankommt.

![FerrumCloud auf dem Handy: die Übersicht](images/phone-overview.png)

## Als App installieren

Öffne FerrumCloud im Browser deines Handys und wähle im Menü des Browsers **Zum Startbildschirm hinzufügen** oder **App installieren**. Danach startet FerrumCloud wie eine eigene App, ohne Adressleiste.

Das geht nur, wenn FerrumCloud über HTTPS erreichbar ist. Dasselbe gilt für Offline lesen, Benachrichtigungen und das Teilen von Seiten aus anderen Apps an die Lesezeichen. Im Heimnetz über `http://` funktioniert alles andere, nur diese drei nicht.

## Die Oberfläche auf dem Handy

Unten steht eine Leiste mit **Übersicht**, **Meine Dateien**, **Dokumente**, **Mail** und **Mehr**. **Mehr** öffnet eine Schublade mit allen Abschnitten als Raster, dazu **Konto** und **Hilfe**. Oben in der Schublade steht die Suche über alles; <kbd>Enter</kbd> sucht und schließt die Schublade.

![Die Ablage auf dem Handy](images/phone-files.png)

Die Kopfleiste zeigt nur Menü, Abschnitt, Glocke und Konto. Filter, Sortierung, Ansicht und die Aktionen einer Auswahl stehen in einer eigenen Reihe darunter, die du seitlich wischen kannst. Läuft Musik, sitzt die Player-Leiste über der unteren Leiste.

Ein paar Dinge funktionieren auf dem Handy etwas anders:

- Ein Tipp öffnet eine Datei, ein langes Drücken bringt das Kontextmenü. Die Kästchen zum Auswählen sind immer sichtbar.
- Dialoge erscheinen als Blatt von unten oder über den ganzen Bildschirm.
- PDF zeigt der Betrachter als Seitenbilder; **Im PDF-Programm öffnen** übergibt die Datei an dein PDF-Programm.
- In Mail wechseln sich Liste und Mail ab, und die Zurück-Taste des Handys bringt dich von der Mail oder dem Schreibfenster zur Liste zurück.
- Zwei Fenster und Reiter in der Ablage gibt es nur auf größeren Bildschirmen.

![Mail auf dem Handy](images/phone-mail.png)

## Offline lesen

Für die Bahn, das Flugzeug oder den Keller ohne Empfang kannst du Inhalte auf einem Gerät offline verfügbar machen. Offline kannst du sie lesen; bearbeiten geht nur mit Verbindung.

### Was du offline verfügbar machst

Offline gespeichert wird nur, was du selbst auswählst, und zwar dort, wo es steht:

| Was | Wo |
|---|---|
| Datei oder Ordner | Kontextmenü oder Detailleiste der Ablage: **Offline verfügbar** |
| Wiki | In der Wiki-Ansicht unter **Mehr**: **Wiki offline verfügbar** |
| Dokument oder gespeicherte Ansicht | In der Sicht Dokumente, im Menü **Ansichten** oder über die Auswahl |
| Buch | In der Bibliothek oder im Leser: **Offline verfügbar machen** |
| Album | Im Kopf eines Albums in der Musik: **Offline verfügbar** |
| Lesezeichen | Unter dem Zahnrad der Lesezeichen: **Lesezeichen offline verfügbar**, dann auch offline durchsuchbar |

Ein Ordner nimmt höchstens 1000 Dateien und 1 GB mit, eine Ansicht bis zu 200 Dokumente. Wikis und Ordner hält FerrumCloud im Hintergrund aktuell, solange das Gerät online ist; neu geladen wird nur, was sich geändert hat.

Mail ist die Ausnahme: dafür musst du nichts markieren. Wie das geht, steht unter [Mail offline](05-mail.html#mail-offline).

### Die Übersicht der Offline-Inhalte

Im Kontomenü öffnest du **Offline verfügbar**, eine Seite im Bereich **Konto**. Dort siehst du alles, was dieses Gerät offline bereithält, mit Art, Größe und letzter Aktualisierung, und wie viel vom Speicher des Browsers belegt ist. **Jetzt aktualisieren** frischt einen Eintrag auf, **Entfernen** löscht ihn vom Gerät, **Alles aktualisieren** und **Alles entfernen** wirken auf alles.

### Ohne Netz

Hat das Gerät keine Verbindung zum Server, steht oben **Offline, nur lesen**. Du siehst den gespeicherten Stand; Knöpfe zum Ändern sind ausgegraut. Lesestand und Markierungen in Büchern, die offline entstehen, und gezählte Wiedergaben der Musik reicht FerrumCloud nach, sobald das Gerät wieder online ist.

> **Tipp:** Beim Abmelden löscht FerrumCloud alle Offline-Inhalte vom Gerät. Gibt es noch Änderungen, die nicht beim Server angekommen sind, etwa einen Lesestand, fragt es vorher nach.

## Benachrichtigungen auf dem Gerät

FerrumCloud kann dir jeden Hinweis der Glocke auch als Mitteilung auf das Handy oder den Rechner schicken, auch wenn FerrumCloud gerade geschlossen ist. Am schnellsten geht das in der Glocke selbst: Solange das Gerät keine Mitteilungen bekommt, steht dort oben **Mitteilungen auf diesem Gerät einschalten** (mit **Später** blendest du das für zwei Wochen aus). Alternativ öffnest du im Kontomenü die Seite **Benachrichtigungen** und klickst auf **Einschalten**. Der Browser fragt dann, ob er Benachrichtigungen erlauben soll. **Test senden** prüft, ob alles ankommt. Das gilt jeweils für das Gerät, auf dem du es einschaltest.

Benachrichtigt wirst du unter anderem bei:

- neuen Dokumenten in deinen Eingängen
- Erinnerungen an Termine und Geburtstagen am Vortag
- neuen Releases und geänderten Seiten, die du beobachtest, und Releases, in denen keine Datei zu deinen Mustern passt
- Fehlern beim Beobachten, bei der Texterkennung und beim Spiegeln von Lyrion-Favoriten
- Dokumenten, die nach einer Änderung am Speicherpfad verschoben wurden
- fertigen oder gescheiterten Konvertierungen von Musik
- Fehlern beim Mailabruf
- einer Anmeldung mit einem deiner Wiederherstellungscodes
- für Administratoren: gescheiterten Sicherungen und Hängern des Servers

Dieselben Hinweise stehen auch in der Glocke oben rechts. **Alle als gelesen markieren** räumt sie auf. Kommt eine Mitteilung, während FerrumCloud offen ist, zeigt die Glocke sie sofort. Ein Klick auf die Mitteilung holt FerrumCloud nach vorn und öffnet die passende Stelle, etwa den Eingang oder die Beobachtung.

Auf iPhone und iPad musst du FerrumCloud zuerst zum Home-Bildschirm hinzufügen und von dort öffnen, sonst kann der Browser keine Benachrichtigungen. Sind sie im Browser gesperrt, sagt das die Glocke; du erlaubst sie dann über das Schloss neben der Adresse bzw. die Website-Einstellungen des Browsers, in der installierten App über die Einstellungen des Geräts. Über `http://` geht es nicht, die Glocke weist darauf hin. In Brave genügt die Erlaubnis für Mitteilungen allein nicht: zusätzlich muss unter `brave://settings/privacy` "Google-Dienste für Push-Messaging verwenden" eingeschaltet sein (danach Brave einmal neu starten); sonst meldet FerrumCloud, dass sich der Browser nicht für Mitteilungen anmelden konnte.
