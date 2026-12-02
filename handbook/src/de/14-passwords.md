---
title: Passwörter
nav: Passwörter
description: Der Passwort-Tresor mit Einmalcodes, Generator, Import und Export, Teilen mit der Familie, Wiederherstellungsschlüssel und Umzug
---

# Passwörter

Unter **Passwörter** steckt dein eigener Passwort-Tresor: Anmeldungen mit Benutzername, Kennwort und Adresse, Einmalcodes für den zweiten Faktor anderer Dienste und sichere Notizen, etwa das WLAN-Kennwort für Gäste. Was du teilst, sehen andere nur lesend.

![Der Tresor mit Liste, Einmalcodes und einem geöffneten Eintrag](images/vault.png)

Der Tresor wird nur in deinem Browser ver- und entschlüsselt. Auf dem Server, in der Datenbank und in jeder Sicherung liegen deine Einträge ausschließlich verschlüsselt, auch die Titel. Selbst ein Administrator kann sie nicht lesen. Das hat eine Kehrseite, die du kennen solltest: ohne dein Kennwort und ohne deinen Wiederherstellungsschlüssel kann niemand die Einträge zurückholen.

> **Tipp:** Der Tresor braucht eine sichere Verbindung (HTTPS), weil der Browser die Verschlüsselung nur dort anbietet. Über eine einfache http-Adresse im Heimnetz zeigt die Seite einen Hinweis statt des Tresors.

## Den Tresor einrichten

Beim ersten Öffnen von **Passwörter** fragt FerrumCloud nach deinem **Anmeldekennwort**. Ein eigenes Tresor-Kennwort gibt es nicht: der Tresor öffnet sich mit demselben Kennwort, mit dem du dich anmeldest. Der Server prüft es einmal, damit der Tresor wirklich an dein Anmeldekennwort gebunden ist.

![Den Tresor einrichten](images/vault-setup.png)

Gleich danach zeigt FerrumCloud deinen **Wiederherstellungsschlüssel**: 32 Zeichen in Gruppen zu vier. Er wird nur dieses eine Mal angezeigt. Kopiere ihn, speichere ihn mit **Als Datei speichern** oder **Drucke** ihn aus und bewahre ihn getrennt von deinen Geräten auf, etwa ausgedruckt bei deinen Unterlagen. Erst wenn du ihn auf einem dieser Wege gesichert und das Häkchen gesetzt hast, geht es weiter zum Tresor.

![Der Wiederherstellungsschlüssel nach dem Einrichten](images/vault-recovery.png)

Wozu der Schlüssel gut ist: setzt ein Administrator dein Kennwort zurück, etwa weil du es vergessen hast, öffnet sich der Tresor nicht mehr mit dem neuen Kennwort, sondern nur noch mit dem Wiederherstellungsschlüssel. Danach bindet FerrumCloud ihn wieder an dein aktuelles Kennwort. Einen neuen Schlüssel erzeugst du jederzeit unter **Werkzeuge**, **Einstellungen**; der alte gilt dann nicht mehr.

## Entsperren und sperren

Nach jedem Neuladen der Seite ist der Tresor gesperrt. Zum Öffnen gibst du dein Anmeldekennwort ein; ein falsches Kennwort erkennt schon dein Browser. Unter **Mit Wiederherstellungsschlüssel öffnen** geht es auch mit dem Schlüssel.

![Der gesperrte Tresor](images/vault-locked.png)

Gesperrt wird der Tresor mit **Sperren** in der Leiste, beim Abmelden, beim Neuladen und automatisch nach einer Weile ohne Bedienung. Wie lange, stellst du unter **Werkzeuge**, **Einstellungen** bei **Automatisch sperren nach** ein (Vorgabe 15 Minuten).

Hast du für dein Konto einen zweiten Faktor eingerichtet, kannst du dort zusätzlich **Code des zweiten Faktors beim Entsperren verlangen** einschalten. Dann gibt der Server den verschlüsselten Tresor erst nach einem frischen Code aus deiner Authenticator-App heraus. Das schützt, falls jemand an deinem angemeldeten Gerät sitzt und dein Kennwort kennt. Zum Ausschalten brauchst du ebenfalls einen Code.

## Einträge

**Neu** bietet **Neue Anmeldung**, **Neue sichere Notiz** und **Neue Gruppe**. Eine Anmeldung hat Titel, Benutzername, Kennwort, eine oder mehrere Adressen, Notizen, Schlagworte, wahlweise einen Einmalcode und **Eigene Felder** (etwa eine PIN, auf Wunsch verborgen). Mit **Favorit** markierst du Einträge, die du oft brauchst.

![Einen Eintrag bearbeiten](images/vault-edit.png)

In der Liste steht je Eintrag Titel und Benutzername, bei Einträgen mit Einmalcode der aktuelle Code mit einem kleinen Ring, der die verbleibende Zeit zeigt. Rechts siehst du den gewählten Eintrag mit Knöpfen zum **Kopieren** von Benutzername, Kennwort, Code und Adresse. Kennwörter sind verborgen, bis du auf das Auge klickst. Was du kopierst, löscht FerrumCloud nach 30 Sekunden wieder aus der Zwischenablage, sofern die Seite dann noch im Vordergrund ist. Ändert sich ein Kennwort, bleiben die letzten fünf als **Frühere Kennwörter** erhalten.

Links findest du **Alle**, **Favoriten**, **Mit TOTP** und **Notizen**, darunter deine **Gruppen**, was **Mit mir geteilt** ist, und deine **Schlagworte**. Das Suchfeld oben sucht in Titeln, Benutzernamen, Adressen und Schlagworten, nie in Kennwörtern. Mit den Pfeiltasten gehst du durch die Liste.

### Einmalcodes (TOTP)

Viele Dienste bieten einen zweiten Faktor mit Einmalcodes an. Den geheimen Schlüssel dafür trägst du im Feld **Einmalcode (TOTP)** ein, auf eine dieser Arten:

- den geheimen Schlüssel abtippen oder einen `otpauth://`-Link einfügen und **Übernehmen** drücken,
- **QR-Code aus Bild**: ein Bild oder Bildschirmfoto des QR-Codes wählen,
- am Rechner ein Bildschirmfoto mit <kbd>Strg</kbd>+<kbd>V</kbd> in das Feld einfügen oder ein Bild darauf ziehen,
- auf dem Handy **Kamera** und den QR-Code einfach ins Bild halten.

Steht im QR-Code auch der Name des Dienstes und dein Konto, füllt FerrumCloud Titel und Benutzername gleich mit aus. Die Codes rechnet dein Browser selbst, der Server sieht sie nie. Unter **Einstellungen** im Feld lassen sich Verfahren, Stellen und Sekunden anpassen, falls ein Dienst etwas anderes als die üblichen sechs Stellen alle 30 Sekunden verwendet.

## Generator

**Werkzeuge**, **Generator** erzeugt sichere Kennwörter: entweder aus **Zeichen** (Länge, Groß- und Kleinbuchstaben, Ziffern, Sonderzeichen, auf Wunsch ohne leicht verwechselbare Zeichen) oder als **Passphrase** aus mehreren Wörtern, die sich leichter abtippen lässt. Die Anzeige darunter schätzt die Stärke. Im Dialog eines Eintrags öffnet das Würfelsymbol neben dem Kennwort denselben Generator, **Übernehmen** setzt das Ergebnis ein.

![Der Kennwortgenerator](images/vault-generator.png)

## Gruppen und Teilen

Mit **Gruppen** ordnest du Einträge, etwa **Streaming** oder **Haushalt**. Ein Eintrag gehört zu höchstens einer Gruppe; **In Gruppe** in der rechten Leiste verschiebt ihn.

Gruppen und einzelne Einträge kannst du mit anderen Konten teilen, mit einzelnen Personen oder mit einer Gruppe von Konten aus der Kontenverwaltung (etwa **Familie**). **Teilen** öffnet den Dialog; dort wählst du bei **Teilen mit** ein Konto oder eine Gruppe. Teilst du eine Gruppe, sehen die Empfänger alle Einträge darin, auch solche, die du später hinzufügst.

![Eine Gruppe teilen](images/vault-share.png)

Geteiltes ist für die Empfänger **nur lesen**: sie können ansehen, kopieren und den Einmalcode sehen, aber nichts ändern, verschieben oder löschen. Das prüft der Server bei jeder Anfrage. Empfänger finden die Einträge unter **Mit mir geteilt**, nach Besitzer und Gruppe geordnet, und mit einem Auge gekennzeichnet.

![Ein geteilter Eintrag aus Sicht des Empfängers](images/vault-shared.png)

Auch beim Teilen bleibt alles verschlüsselt: jedes Konto mit Tresor hat ein eigenes Schlüsselpaar, und dein Browser verpackt den Schlüssel des Eintrags bzw. der Gruppe für jeden Empfänger. Daraus folgen zwei Dinge:

- Wer noch keinen Tresor eingerichtet hat, kann noch nichts bekommen. Im Dialog steht dann **hat noch keinen Tresor eingerichtet**.
- Kommt jemand später dazu (richtet seinen Tresor ein oder wird Mitglied der Gruppe von Konten), steht er auf **wartet auf den Besitzer**. Sobald du deinen Tresor das nächste Mal öffnest, erledigt dein Browser das im Hintergrund.

**Entfernen** im Dialog nimmt jemandem den Zugriff. Bei Gruppen erneuert dein Browser danach den Schlüssel der Gruppe, damit ein alter Schlüssel nichts mehr nützt. Was die Person vorher sehen konnte, kennt sie aber womöglich noch: ändere wichtige Kennwörter, wenn du jemandem den Zugriff entziehst. Löschst du einen Eintrag oder eine Gruppe, verschwindet sie für alle.

### Fingerabdruck

Unter **Einstellungen** siehst du den **Fingerabdruck deines Schlüssels**, und im Teilen-Dialog den des gewählten Empfängers. Wer ganz sicher gehen will, vergleicht beide auf einem anderen Weg (persönlich oder am Telefon). Stimmen sie überein, hat niemand, auch nicht der Server, einen fremden Schlüssel untergeschoben.

## Import und Export

Unter **Werkzeuge**, **Import** übernimmst du Passwörter aus einer Datei:

- JSON-Export von Bitwarden oder Vaultwarden (ohne Verschlüsselung exportieren), mit Ordnern als Schlagworten, Notizen, eigenen Feldern und Einmalcodes,
- CSV aus Bitwarden, Chrome, Firefox oder KeePassXC,
- ein verschlüsselter Export aus FerrumCloud (mit seinem Kennwort).

Die Datei wird nur in deinem Browser gelesen und verschlüsselt, bevor etwas zum Server geht. Vorher siehst du, wie viele Einträge erkannt wurden, und kannst eine Gruppe als Ziel wählen. Lösche eine unverschlüsselte Exportdatei danach.

Aus einer Authenticator-App übernimmst du viele Konten auf einmal: exportiere sie dort als QR-Code (`otpauth-migration`) und lies ihn unter **Aus einer Authenticator-App** ein, als Bild, eingefügtes Bildschirmfoto oder mit der Kamera. Jedes Konto wird ein eigener Eintrag mit Einmalcode.

**Export** schreibt deine eigenen Einträge in eine Datei; mit dir geteilte Einträge anderer gehören nicht dazu.

- **Verschlüsselt** ist der empfohlene Weg: die Datei ist mit einem eigenen Kennwort geschützt und lässt sich hier wieder importieren.
- **Ohne Verschlüsselung (Bitwarden-JSON)** ist für den Umzug in ein anderes Programm gedacht. Darin stehen alle Kennwörter im Klartext; FerrumCloud fragt deshalb zweimal nach.

Für Neugierige das Format der verschlüsselten Datei: ein JSON-Objekt mit `format` (`ferrumcloud-vault-export`), `version` (1), `kdf` (PBKDF2 mit SHA-256, `iterations` und `salt` in Base64url), `cipher` (AES-256-GCM), `aad`, `iv` und `data` (beide Base64url). Entschlüsselt ergibt `data` ein JSON mit `items`, je Eintrag `type` und `entry`.

## Umzug auf einen neuen Server

Der Tresor hängt nur an deinem Kennwort und deinem Wiederherstellungsschlüssel, nicht am Server und nicht an der Datei `secret.key`. Ziehst du FerrumCloud mit seiner Datenbank auf einen anderen Rechner um, öffnet sich dein Tresor dort wie gewohnt, auch wenn `secret.key` fehlen sollte (anders als etwa gespeicherte Mail-Kennwörter).

Wird eine ältere Sicherung der Datenbank eingespielt, gilt der Stand dieser Sicherung: der Tresor öffnet sich dann mit dem Kennwort, das du damals hattest, oder mit dem Wiederherstellungsschlüssel, der damals galt.

## Den Tresor löschen

Hast du Kennwort und Wiederherstellungsschlüssel verloren, kommt niemand mehr an die Einträge, auch kein Administrator. Dann bleibt nur **Tresor löschen** (unter **Einstellungen**, im gesperrten Tresor über **Schlüssel verloren? Tresor löschen**): alle Einträge, Gruppen und Freigaben verschwinden endgültig, und du kannst neu beginnen.

## Auf dem Handy

Auf dem Handy wechseln Liste und Eintrag wie in Mail und Kontakten: ein Tipp öffnet den Eintrag, das Kreuz führt zurück zur Liste. Neue Einmalcodes nimmst du am bequemsten mit **Kamera** auf.

![Der Tresor auf dem Handy](images/phone-vault.png)
