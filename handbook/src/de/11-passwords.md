---
title: Passwörter
nav: Passwörter
description: Der Passwort-Tresor mit Einmalcodes, Anhängen, Generator, Import und Export, Teilen mit der Familie, Entsperren mit Fingerabdruck, Wiederherstellungsschlüssel und Umzug
---

# Passwörter

Unter **Passwörter** steckt dein eigener Passwort-Tresor: Anmeldungen mit Benutzername, Kennwort und Adresse, Einmalcodes für den zweiten Faktor anderer Dienste und sichere Notizen, etwa das WLAN-Kennwort für Gäste. Was du teilst, sehen andere nur lesend.

![Der Tresor mit Liste, Einmalcodes und einem geöffneten Eintrag](images/vault.png)

Der Tresor wird nur in deinem Browser ver- und entschlüsselt. Auf dem Server, in der Datenbank und in jeder Sicherung liegen deine Einträge ausschließlich verschlüsselt, auch die Titel. Selbst ein Administrator kann sie nicht lesen. Das hat eine Kehrseite, die du kennen solltest: ohne dein Kennwort und ohne deinen Wiederherstellungsschlüssel kann niemand die Einträge zurückholen.

> **Tipp:** Der Tresor braucht eine sichere Verbindung (HTTPS), weil der Browser die Verschlüsselung nur dort anbietet. Über eine einfache http-Adresse im Heimnetz zeigt die Seite einen Hinweis statt des Tresors.

## Den Tresor einrichten

Beim ersten Öffnen von **Passwörter** fragt FerrumNix nach deinem **Anmeldekennwort**. Ein eigenes Tresor-Kennwort gibt es nicht: der Tresor öffnet sich mit demselben Kennwort, mit dem du dich anmeldest. Der Server prüft es einmal, damit der Tresor wirklich an dein Anmeldekennwort gebunden ist.

![Den Tresor einrichten](images/vault-setup.png)

Gleich danach zeigt FerrumNix deinen **Wiederherstellungsschlüssel**: 32 Zeichen in Gruppen zu vier. Er wird nur dieses eine Mal angezeigt. Kopiere ihn, speichere ihn mit **Als Datei speichern** oder **Drucke** ihn aus und bewahre ihn getrennt von deinen Geräten auf, etwa ausgedruckt bei deinen Unterlagen. Erst wenn du ihn auf einem dieser Wege gesichert und das Häkchen gesetzt hast, geht es weiter zum Tresor.

![Der Wiederherstellungsschlüssel nach dem Einrichten](images/vault-recovery.png)

Wozu der Schlüssel gut ist: setzt ein Administrator dein Kennwort zurück, etwa weil du es vergessen hast, öffnet sich der Tresor nicht mehr mit dem neuen Kennwort, sondern nur noch mit dem Wiederherstellungsschlüssel. Danach bindet FerrumNix ihn wieder an dein aktuelles Kennwort. Einen neuen Schlüssel erzeugst du jederzeit unter **Werkzeuge**, **Einstellungen**; der alte gilt dann nicht mehr.

## Entsperren und sperren

Nach jedem Neuladen der Seite ist der Tresor gesperrt. Zum Öffnen gibst du dein Anmeldekennwort ein; ein falsches Kennwort erkennt schon dein Browser. Unter **Mit Wiederherstellungsschlüssel öffnen** geht es auch mit dem Schlüssel.

![Der gesperrte Tresor](images/vault-locked.png)

Gesperrt wird der Tresor mit **Sperren** in der Leiste, beim Abmelden, beim Neuladen und automatisch nach einer Weile ohne Bedienung. Wie lange, stellst du unter **Werkzeuge**, **Einstellungen** bei **Automatisch sperren nach** ein (Vorgabe 15 Minuten).

Hast du für dein Konto einen zweiten Faktor eingerichtet, kannst du dort zusätzlich **Code des zweiten Faktors beim Entsperren verlangen** einschalten. Dann gibt der Server den verschlüsselten Tresor erst nach einem frischen Code aus deiner Authenticator-App heraus. Das schützt, falls jemand an deinem angemeldeten Gerät sitzt und dein Kennwort kennt. Zum Ausschalten brauchst du ebenfalls einen Code.

### Mit Fingerabdruck oder Gesicht entsperren

Auf dem Handy und am Rechner geht das Entsperren auch ohne Kennwort, mit Fingerabdruck, Gesicht oder der PIN des Geräts. Dafür richtest du unter **Werkzeuge**, **Einstellungen**, **Entsperren mit Fingerabdruck oder Gesicht** auf jedem Gerät einmal einen Passkey ein: Name des Geräts prüfen, dein Anmeldekennwort eingeben, **Auf diesem Gerät einrichten** und am Gerät bestätigen. Danach steht im gesperrten Tresor ganz oben **Mit Fingerabdruck entsperren**; das Kennwort bleibt darunter als zweiter Weg.

![Geräte zum Entsperren mit Fingerabdruck in den Einstellungen](images/vault-passkeys.png)

So funktioniert es: das Gerät erzeugt beim Bestätigen einen geheimen Wert, der es nie verlässt. Dein Browser macht daraus einen Schlüssel und verpackt damit den Schlüssel deines Tresors; nur diese Verpackung liegt auf dem Server. Bevor der Server sie herausgibt, prüft er, dass sich wirklich dieses Gerät mit Fingerabdruck oder Gesicht gemeldet hat. Diese Bestätigung ist selbst ein starker zweiter Faktor, deshalb fragt das Entsperren mit Fingerabdruck nicht zusätzlich nach einem Code.

- Das geht nur über HTTPS und in Browsern, die die Erweiterung PRF für Passkeys kennen (aktuelle Fassungen von Chrome, Edge und Safari, auf Android mit dem Google-Passwortmanager). Kann ein Gerät es nicht, zeigt die Seite einen ruhigen Hinweis, und es bleibt beim Kennwort.
- Die Liste zeigt alle eingerichteten Geräte mit Zeitpunkt der Einrichtung und der letzten Verwendung, höchstens zehn. **Entfernen** nimmt einem Gerät das Entsperren mit Fingerabdruck, etwa wenn es verloren ging.
- Ändert ein Administrator dein Kennwort, öffnet dein Gerät den Tresor weiter mit dem Fingerabdruck; es ist dein eigenes Gerät. Trägst du dabei unten dein neues Kennwort ein, gilt danach auch das Kennwort wieder. Auch nach dem eigenen Ändern des Kennworts und nach einem neuen Wiederherstellungsschlüssel bleibt alles eingerichtet.

## Einträge

**Neu** bietet **Neue Anmeldung**, **Neue sichere Notiz** und **Neue Gruppe**. Eine Anmeldung hat Titel, Benutzername, Kennwort, eine oder mehrere Adressen, Notizen, Schlagworte, wahlweise einen Einmalcode und **Eigene Felder** (etwa eine PIN, auf Wunsch verborgen). Mit **Favorit** markierst du Einträge, die du oft brauchst.

![Einen Eintrag bearbeiten](images/vault-edit.png)

In der Liste steht je Eintrag Titel und Benutzername, bei Einträgen mit Einmalcode der aktuelle Code mit einem kleinen Ring, der die verbleibende Zeit zeigt. Rechts siehst du den gewählten Eintrag mit Knöpfen zum **Kopieren** von Benutzername, Kennwort, Code und Adresse. Kennwörter sind verborgen, bis du auf das Auge klickst. Was du kopierst, löscht FerrumNix nach 30 Sekunden wieder aus der Zwischenablage, sofern die Seite dann noch im Vordergrund ist. Ändert sich ein Kennwort, bleiben die letzten fünf als **Frühere Kennwörter** erhalten.

Links findest du **Alle**, **Favoriten**, **Mit TOTP** und **Notizen**, darunter deine **Gruppen**, was **Mit mir geteilt** ist, und deine **Schlagworte**. Das Suchfeld oben sucht in Titeln, Benutzernamen, Adressen und Schlagworten, nie in Kennwörtern. Mit den Pfeiltasten gehst du durch die Liste.

### Schnell kopieren

Benutzername, Kennwort und Einmalcode kopierst du auch direkt aus der Liste, ohne den Eintrag zu öffnen. Am Rechner erscheinen dafür drei kleine Knöpfe, sobald die Maus über einer Zeile steht oder die Zeile gewählt ist; auf dem Handy stehen sie immer rechts in der Zeile. Mit der Tastatur geht es noch schneller: in der Liste kopiert <kbd>U</kbd> den Benutzernamen, <kbd>P</kbd> das Kennwort und <kbd>C</kbd> den Einmalcode des gewählten Eintrags. Ein Rechtsklick, auf dem Handy langes Drücken, öffnet ein Menü mit denselben Befehlen. Auch hier leert FerrumNix die Zwischenablage nach 30 Sekunden. Bei geteilten Einträgen geht das genauso, Kopieren ist ja nur Lesen.

![Schnell kopieren in der Liste](images/vault-quickcopy.png)

### Anhänge

An einen Eintrag kannst du Dateien hängen, etwa den Scan eines Ausweises, eine Wiederherstellungsdatei oder ein Foto des Routers mit dem WLAN-Kennwort. In der rechten Leiste und im Dialog **Bearbeiten** gibt es dafür **Datei anhängen**; am Rechner ziehst du Dateien auch auf die Fläche oder fügst sie dort mit <kbd>Strg</kbd>+<kbd>V</kbd> ein, auf dem Handy nimmst du mit **Foto aufnehmen** gleich ein Bild auf. Bilder und PDF öffnet **Ansehen** im Betrachter, alles andere lädst du herunter.

Anhänge werden wie die Einträge in deinem Browser verschlüsselt, jeder mit einem eigenen Schlüssel. Auf dem Server liegen sie nur als verschlüsselte Dateien im Datenordner; Name, Art und Größe sind ebenfalls verschlüsselt. Sie gehören zur Sicherung von FerrumNix selbst dazu. Je Datei sind höchstens 25 MB erlaubt (weniger, wenn die Installation das Hochladen kleiner begrenzt), je Eintrag 20 Anhänge und je Konto zusammen 1 GB. Wer einen Eintrag geteilt bekommt, kann seine Anhänge ansehen und herunterladen, aber keine hinzufügen oder löschen.

### Einträge kopieren

**Kopieren** in der rechten Leiste (oder im Menü der Zeile) legt einen neuen Eintrag mit denselben Angaben an, Titel mit dem Zusatz "(Kopie)", in derselben Gruppe, mit allen Anhängen, aber ohne die früheren Kennwörter. Die Kopie öffnet sich gleich zum Bearbeiten. Bei einem mit dir geteilten Eintrag heißt der Knopf **In meinen Tresor kopieren**: die Kopie gehört dann dir allein, ohne Verbindung zum Original.

### Einmalcodes (TOTP)

Viele Dienste bieten einen zweiten Faktor mit Einmalcodes an. Den geheimen Schlüssel dafür trägst du im Feld **Einmalcode (TOTP)** ein, auf eine dieser Arten:

- den geheimen Schlüssel abtippen oder einen `otpauth://`-Link einfügen und **Übernehmen** drücken,
- **QR-Code aus Bild**: ein Bild oder Bildschirmfoto des QR-Codes wählen,
- am Rechner ein Bildschirmfoto mit <kbd>Strg</kbd>+<kbd>V</kbd> in das Feld einfügen oder ein Bild darauf ziehen,
- auf dem Handy **Kamera** und den QR-Code einfach ins Bild halten.

Steht im QR-Code auch der Name des Dienstes und dein Konto, füllt FerrumNix Titel und Benutzername gleich mit aus. Die Codes rechnet dein Browser selbst, der Server sieht sie nie. Meist ist der geheime Schlüssel in Base32 angegeben (Buchstaben und Ziffern 2 bis 7). Manche Dienste nennen ihn aber als Hex oder als einfache Zeichenkette: dann bietet das Feld **Format des Schlüssels** mit **Base32 (Standard)**, **Hex** und **Text** an und schlägt passend zum Inhalt eines vor. Die Vorschau daneben zeigt den Code schon vor dem Übernehmen, vergleiche ihn mit dem Dienst. Auch beim Import werden solche Schlüssel umgewandelt, die Vorschau nennt, wie viele es waren. Unter **Einstellungen** im Feld lassen sich Verfahren, Stellen und Sekunden anpassen, falls ein Dienst etwas anderes als die üblichen sechs Stellen alle 30 Sekunden verwendet.

## Generator

**Werkzeuge**, **Generator** erzeugt sichere Kennwörter: entweder aus **Zeichen** (Länge, Groß- und Kleinbuchstaben, Ziffern, Sonderzeichen, auf Wunsch ohne leicht verwechselbare Zeichen) oder als **Passphrase** aus mehreren Wörtern, die sich leichter abtippen lässt. Die Anzeige darunter schätzt die Stärke. Im Dialog eines Eintrags öffnet das Würfelsymbol neben dem Kennwort denselben Generator, **Übernehmen** setzt das Ergebnis ein.

![Der Kennwortgenerator](images/vault-generator.png)

## Gruppen und Teilen

Mit **Gruppen** ordnest du Einträge, etwa **Streaming** oder **Haushalt**. Ein Eintrag gehört zu höchstens einer Gruppe; **In Gruppe** in der rechten Leiste verschiebt ihn. Löschen lässt sich eine Gruppe nur, wenn sie leer ist: solange noch Einträge darin sind, ist **Gruppe löschen** gesperrt und nennt ihre Zahl. Verschiebe oder lösche sie vorher.

Gruppen und einzelne Einträge kannst du mit anderen Konten teilen, mit einzelnen Personen oder mit einer Gruppe von Konten aus der Kontenverwaltung (etwa **Familie**). **Teilen** öffnet den Dialog; dort wählst du bei **Teilen mit** ein Konto oder eine Gruppe. Teilst du eine Gruppe, sehen die Empfänger alle Einträge darin, auch solche, die du später hinzufügst.

![Eine Gruppe teilen](images/vault-share.png)

Geteiltes ist für die Empfänger **nur lesen**: sie können ansehen, kopieren und den Einmalcode sehen, aber nichts ändern, verschieben oder löschen. Das prüft der Server bei jeder Anfrage. Empfänger finden die Einträge unter **Mit mir geteilt**, nach Besitzer und Gruppe geordnet, und mit einem Auge gekennzeichnet.

![Ein geteilter Eintrag aus Sicht des Empfängers](images/vault-shared.png)

Auch beim Teilen bleibt alles verschlüsselt: jedes Konto mit Tresor hat ein eigenes Schlüsselpaar, und dein Browser verpackt den Schlüssel des Eintrags bzw. der Gruppe für jeden Empfänger. Daraus folgen zwei Dinge:

- Wer noch keinen Tresor eingerichtet hat, kann noch nichts bekommen. Im Dialog steht dann **hat noch keinen Tresor eingerichtet**.
- Kommt jemand später dazu (richtet seinen Tresor ein oder wird Mitglied der Gruppe von Konten), steht er auf **wartet auf den Besitzer**. Sobald du deinen Tresor das nächste Mal öffnest, erledigt dein Browser das im Hintergrund.

**Entfernen** im Dialog nimmt jemandem den Zugriff. Bei Gruppen erneuert dein Browser danach den Schlüssel der Gruppe, damit ein alter Schlüssel nichts mehr nützt. Was die Person vorher sehen konnte, kennt sie aber womöglich noch: ändere wichtige Kennwörter, wenn du jemandem den Zugriff entziehst. Löschst du einen Eintrag (samt Anhängen) oder eine leere Gruppe, verschwindet er für alle.

### Fingerabdruck

Unter **Einstellungen** siehst du den **Fingerabdruck deines Schlüssels**, und im Teilen-Dialog den des gewählten Empfängers. Wer ganz sicher gehen will, vergleicht beide auf einem anderen Weg (persönlich oder am Telefon). Stimmen sie überein, hat niemand, auch nicht der Server, einen fremden Schlüssel untergeschoben.

## Import und Export

Unter **Werkzeuge**, **Import** übernimmst du Passwörter aus einer Datei:

- JSON-Export von Bitwarden oder Vaultwarden (ohne Verschlüsselung exportieren), mit Ordnern als Schlagworten, Notizen, eigenen Feldern und Einmalcodes,
- CSV aus Bitwarden, Chrome, Firefox oder KeePassXC,
- eine KeePass-Datei (`.kdbx`, KDBX 3.1 oder 4, etwa aus KeePass, KeePassXC oder KeePassDX),
- ein verschlüsselter Export aus FerrumNix (mit seinem Kennwort).

Die Datei wird nur in deinem Browser gelesen und verschlüsselt, bevor etwas zum Server geht. Vorher siehst du, wie viele Einträge erkannt wurden, und kannst eine Gruppe als Ziel wählen. Lösche eine unverschlüsselte Exportdatei danach.

### KeePass-Dateien

Wählst du eine `.kdbx`-Datei, fragt die Seite nach dem **Kennwort der KeePass-Datei**, einer **Schlüsseldatei** oder beidem, je nachdem, womit die Datei geschützt ist. Kennwort, Schlüsseldatei und Inhalt bleiben in deinem Browser. Passen sie nicht, sagt die Seite es dir, und du versuchst es noch einmal. Dateien, die zusätzlich das Windows-Benutzerkonto oder Challenge-Response (etwa einen YubiKey) verlangen, lassen sich nicht öffnen; nimm diesen Schutz vorher in KeePass bzw. KeePassXC heraus.

So wird übernommen:

- Titel, Benutzername, Kennwort, Adresse und Notizen; weitere Adressen (`KP2A_URL`) als weitere Adressen.
- Eigene Felder als Felder; geschützte Felder sind danach verborgen.
- Die Gruppe wird das erste Schlagwort, mit Untergruppen als Pfad, etwa `Internet/Shops`; die Tags aus KeePass kommen als weitere Schlagworte dazu, der Tag `favorite` macht den Eintrag zum Favoriten.
- Einmalcodes aus dem Feld `otp` (KeePassXC), aus `TimeOtp-...` (KeePass) und aus `TOTP Seed` (ältere KeePassXC). Was sich nicht als Einmalcode lesen lässt, bleibt als verborgenes Feld erhalten.
- Kennwörter früherer Stände kommen in den Kennwortverlauf (die letzten fünf).
- Anhänge werden verschlüsselt mit übernommen, soweit sie in die Grenzen des Tresors passen (25 MB je Datei, 20 je Eintrag); die übrigen zählt die Seite.
- Ein Ablaufdatum steht als Feld `Expires` am Eintrag.
- Einträge ohne Benutzername, Kennwort, Adresse und Einmalcode werden Notizen.
- Der Papierkorb der KeePass-Datei wird übersprungen.

Vor dem Import siehst du die Zusammenfassung: Format, übersprungene Einträge aus dem Papierkorb, Anhänge und umgewandelte Schlüssel für Einmalcodes.

Aus einer Authenticator-App übernimmst du viele Konten auf einmal: exportiere sie dort als QR-Code (`otpauth-migration`) und lies ihn unter **Aus einer Authenticator-App** ein, als Bild, eingefügtes Bildschirmfoto oder mit der Kamera. Jedes Konto wird ein eigener Eintrag mit Einmalcode.

**Export** schreibt deine eigenen Einträge in eine Datei; mit dir geteilte Einträge anderer gehören nicht dazu.

- **Verschlüsselt** ist der empfohlene Weg: die Datei ist mit einem eigenen Kennwort geschützt, enthält auch die Anhänge und lässt sich hier wieder importieren.
- **Als KeePass-Datei (KDBX)** schreibt eine Datei, die KeePass, KeePassXC, KeePassDX und FerrumNix öffnen: KDBX 4 mit Argon2id (64 MB Speicher) und AES-256, geschützt mit einem eigenen Kennwort (zweimal eingeben, die Seite zeigt seine Stärke). Wahlweise erzeugt FerrumNix zusätzlich eine Schlüsseldatei; speichere sie gleich nach dem Export mit **Schlüsseldatei speichern** und bewahre sie getrennt auf, ohne sie öffnet sich die Datei nicht. Das erste Schlagwort bestimmt die Gruppe (`A/B` wird ein Gruppenbaum), weitere Schlagworte werden Tags, Favoriten bekommen den Tag `favorite`, verborgene Felder geschützte Felder, Einmalcodes das Feld `otp`; Anhänge und der Kennwortverlauf kommen mit. Weil die Datei alle Kennwörter enthält, fragt FerrumNix zweimal nach.
- **Ohne Verschlüsselung (Bitwarden-JSON)** ist für den Umzug in ein anderes Programm gedacht. Darin stehen alle Kennwörter im Klartext; FerrumNix fragt deshalb zweimal nach. Anhänge kann dieses Format nicht tragen, sie fehlen darin (die Seite weist darauf hin). Auch beim Import aus Bitwarden kommen keine Anhänge mit, dort sind es eigene Dateien.

Für Neugierige das Format der verschlüsselten Datei: ein JSON-Objekt mit `format` (`ferrumnix-vault-export`), `version` (1), `kdf` (PBKDF2 mit SHA-256, `iterations` und `salt` in Base64url), `cipher` (AES-256-GCM), `aad`, `iv` und `data` (beide Base64url). Entschlüsselt ergibt `data` ein JSON mit `items`, je Eintrag `type`, `entry` und gegebenenfalls `attachments` (je Anhang `name`, `type` und der Inhalt in `data` als Base64).

## Umzug auf einen neuen Server

Der Tresor hängt nur an deinem Kennwort und deinem Wiederherstellungsschlüssel, nicht am Server und nicht an der Datei `secret.key`. Ziehst du FerrumNix mit seiner Datenbank auf einen anderen Rechner um, öffnet sich dein Tresor dort wie gewohnt, auch wenn `secret.key` fehlen sollte (anders als etwa gespeicherte Mail-Kennwörter).

Wird eine ältere Sicherung der Datenbank eingespielt, gilt der Stand dieser Sicherung: der Tresor öffnet sich dann mit dem Kennwort, das du damals hattest, oder mit dem Wiederherstellungsschlüssel, der damals galt.

## Den Tresor löschen

Hast du Kennwort und Wiederherstellungsschlüssel verloren, kommt niemand mehr an die Einträge, auch kein Administrator. Dann bleibt nur der Neuanfang, und den macht ein Administrator: in der Kontenverwaltung mit **Passwort-Tresor zurücksetzen** (siehe [Verwaltung](13-administration.html)). Alle Einträge samt Anhängen, Gruppen, Freigaben und Geräte zum Entsperren mit Fingerabdruck verschwinden endgültig; du bekommst einen Hinweis und richtest danach einen neuen Tresor ein. Selbst löschen kannst du deinen Tresor nicht, damit eine übernommene Sitzung ihn nicht mit einem Klick vernichten kann.

## Auf dem Handy

Auf dem Handy wechseln Liste und Eintrag wie in Mail und Kontakten: ein Tipp öffnet den Eintrag, das Kreuz führt zurück zur Liste. Die Knöpfe zum schnellen Kopieren stehen rechts in jeder Zeile. Neue Einmalcodes nimmst du am bequemsten mit **Kamera** auf, Anhänge mit **Foto aufnehmen**.

Hast du FerrumNix als App installiert, öffnet langes Drücken auf das App-Symbol den Eintrag **Passwörter**, der direkt in den Tresor führt. Mit Fingerabdruck entsperrt ist er dann in Sekunden offen.

![Der Tresor auf dem Handy](images/phone-vault.png)
