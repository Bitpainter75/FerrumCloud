---
title: Wiki und Veröffentlichen
nav: Wiki und Veröffentlichen
description: Ordner als Wiki, Seitenbaum, Schreiben und Verlinken, Hinweiskästen, defekte Links und ein Wiki als eigene Website
---

# Wiki und Veröffentlichen

Notizen werden zu einem Wiki, und ein Wiki wird zu einer Website. Jeder Ordner mit Markdown-Seiten kann ein Wiki sein, mit Seitenbaum, Inhaltsverzeichnis und Bearbeiten direkt in der Seite. Füge einen Screenshot ein, und er ist da. Jeder gespeicherte Stand bleibt erhalten. Und wenn du dein Reisetagebuch oder eine Anleitung anderen zeigen willst, veröffentlichst du das Wiki unter einer Adresse deiner Wahl.

![Die Wiki-Ansicht mit Seitenbaum, Seite und Inhaltsverzeichnis](images/wiki.png)

## Einen Ordner zum Wiki machen

Ein Wiki ist ein gewöhnlicher Ordner der Ablage. Du machst ihn zum Wiki, indem du im Kontextmenü des Ordners **Als Wiki markieren** wählst, oder, wenn du schon in dem Ordner bist, mit einem Rechtsklick auf eine freie Stelle **Diesen Ordner als Wiki markieren**. Dafür brauchst du auf dem Ordner das Recht **Rechte vergeben**.

Danach erscheint das Wiki in der Symbolleiste unter **Wikis**, für alle, die den Ordner lesen dürfen. Der angezeigte Name ist zunächst der Ordnername. Über **Mehr** und **Anzeigename des Wikis** gibst du ihm einen schöneren, ohne den Ordner umzubenennen.

Die Seiten bleiben dabei gewöhnliche `.md`-Dateien mit den Rechten ihres Ordners. Was du in der Ablage änderst, siehst du im Wiki und umgekehrt. **Wiki-Markierung entfernen** macht aus dem Wiki wieder einen einfachen Ordner; die Seiten bleiben, wo sie sind.

> **Tipp:** Wikis, die mit LeafWiki angelegt wurden, kannst du einfach einbinden: FerrumCloud liest dessen Dateiformat, Reihenfolge und Anhänge, ohne die Dateien umzuschreiben.

## Aufbau der Wiki-Ansicht

Die Wiki-Ansicht hat drei Spalten:

1. **Links der Seitenbaum.** Unterordner sind Kapitel. Eine Datei `index.md` oder `README.md` ist die Seite des Kapitels selbst und steht nicht noch einmal als eigene Seite darin. **Alles einklappen** räumt den Baum auf.
2. **In der Mitte die Seite** im Leselayout, mit Brotkrumen darüber. Unten stehen die **Seiten, die hierher verlinken**.
3. **Rechts das Inhaltsverzeichnis** aus den Überschriften der Seite, mit der aktuellen Stelle hervorgehoben. Es nennt auch die **Angehängten Medien**. Du kannst es einklappen.

Die Breite von Seitenbaum und Inhaltsverzeichnis stellst du an ihren Kanten mit der Maus ein.

Die Reihenfolge im Baum bestimmst du selbst: ziehe Seiten und Kapitel an ihren Platz. Ohne eigene Reihenfolge stehen sie von A bis Z. Die Reihenfolge wird im Ordner gespeichert und gilt auch für die veröffentlichte Website.

Mit <kbd>Strg</kbd>+<kbd>Alt</kbd>+<kbd>P</kbd> öffnest du **Gehe zu Seite**: tippe ein paar Buchstaben des Titels, wähle mit den Pfeiltasten und springe mit <kbd>Enter</kbd> hin. **Link kopieren** legt die Adresse der aktuellen Seite in die Zwischenablage.

## Seiten anlegen und schreiben

Über **Neue Seite** und **Neues Kapitel** im Seitenbaum legst du Seiten an. Der Dateiname entsteht aus dem Titel. Mit einem Rechtsklick auf eine Seite legst du eine **Neue Unterseite** an; aus der Seite wird dann ein Kapitel. Im selben Menü kannst du Seiten umbenennen, löschen und **In der Ablage zeigen**.

Zum Bearbeiten drückst du <kbd>E</kbd> oder klickst auf **Bearbeiten**. Die Seite wird an Ort und Stelle zum Editor, mit **Schreiben**, **Nebeneinander** und **Vorschau** und derselben Werkzeugleiste wie in der Ablage. Bilder fügst du aus der Zwischenablage ein oder ziehst sie hinein; sie landen als Dateien im Ordner `assets` neben der Seite und werden relativ verlinkt. <kbd>Strg</kbd>+<kbd>S</kbd> speichert.

![Eine Wiki-Seite im Editor mit Vorschau](images/wiki-edit.png)

Sobald du für einen Link `[` tippst, schlägt dir der Editor passende Seiten des Wikis vor. Benennst du eine Seite später um oder verschiebst sie, passt FerrumCloud die Links in allen Seiten an, die darauf zeigen.

Jeder gespeicherte Stand bleibt im **Versionsverlauf**, siehe [Bearbeiten und Versionen](03-files.html#bearbeiten-und-versionen).

### Hinweiskästen

Für Hinweise, Tipps und Warnungen gibt es Kästen. Sie stehen zwischen zwei Zeilen mit drei Doppelpunkten:

```
:::tip Gut zu wissen
Der Schlüssel hängt neben der Tür.
:::
```

Es gibt vier Arten: `info`, `tip`, `warning` und `danger`. Der Titel nach der Art ist freiwillig. Die Kästen erscheinen im Wiki genauso wie auf veröffentlichten Seiten.

### Defekte Links

Unter **Mehr** öffnet **Defekte Links im Wiki** eine eigene Seite neben dem Seitenbaum: eine Liste aller Links, deren Ziel es nicht gibt, mit der Seite, auf der sie stehen, und dem **Fehlenden Ziel**. Für die aktuelle Seite gibt es dieselbe Prüfung als **Defekte Links auf dieser Seite**.

## Ein Wiki veröffentlichen

Aus einem Wiki wird mit wenigen Klicks eine eigene Website, etwa für ein Reisetagebuch, eine Anleitung für die Familie oder die Dokumentation eines Projekts. Öffne das Wiki und wähle unter **Mehr** **Veröffentlichen**. Dafür brauchst du auf dem Ordner das Recht **Rechte vergeben**. Die Einstellungen stehen auf einer eigenen Seite in der Mitte der Wiki-Ansicht, der Seitenbaum bleibt links; der Pfeil vorn in der Leiste oben (**Zurück zur Seite**) führt wieder zur Seite, von der du kamst.

![Die Seite Veröffentlichen in der Wiki-Ansicht](images/wiki-publish.png)

| Feld | Bedeutung |
|---|---|
| **Name in der Adresse** | Die Seite ist danach unter `/p/<name>` erreichbar, etwa `/p/reisetagebuch`. Erlaubt sind a bis z, 0 bis 9 und Bindestriche |
| **Titel** und **Untertitel** | Stehen oben auf der Website; der Titel ist zunächst der Name des Wikis |
| **Akzentfarbe**, **Erscheinungsbild**, **Logo** | Hell, dunkel oder **Wie das Gerät des Lesers**, dazu Farbe und Logo |
| **Wer darf lesen** | **Öffentlich**, **Mit Kennwort** oder **Nur Konten** |
| **Eigenes CSS** | Aufklappbar: eigene Stile für die Website, siehe unten |

**Öffentlich** heißt: jeder, der die Adresse kennt. **Mit Kennwort** verlangt ein Kennwort, aber kein Konto. **Nur Konten** lässt nur angemeldete Personen lesen, die den Ordner auch in FerrumCloud lesen dürfen.

![Ein veröffentlichtes Wiki im Leselayout](images/site.png)

Die veröffentlichte Website sieht aus wie die Lesesicht des Wikis: Seitenbaum links in derselben Reihenfolge, Seite in der Mitte, Inhaltsverzeichnis rechts, dazu eine Suche und **Zurück** und **Weiter** am Ende jeder Seite. Sie ist auch auf dem Handy gut lesbar. Wer angemeldet ist und schreiben darf, sieht dort zusätzlich **Bearbeiten** und landet damit direkt auf derselben Seite in FerrumCloud.

Veröffentlichte Wikis tragen in der Liste der Wikis eine kleine Weltkugel. Im Menü **Mehr** findest du dann **Veröffentlichte Seite öffnen**, **Öffentlichen Link kopieren**, **Veröffentlichung bearbeiten** und **Veröffentlichung beenden**. Ändern und beenden kann nur, wer die Veröffentlichung angelegt hat.

Ein paar Dinge, die du wissen solltest:

- Seiten mit `draft: true` in der Kopfzeile bleiben unveröffentlicht, ebenso Dateien und Ordner, deren Name mit einem Punkt oder Unterstrich beginnt.
- Suchmaschinen nehmen veröffentlichte Seiten nie auf.
- Löschst du den Ordner, ist die Website sofort offline. Holst du ihn aus dem Papierkorb zurück, kommt sie wieder, sofern ihre Adresse noch frei ist.
- Jedes Wiki lässt sich genau einmal veröffentlichen.

### Eigenes CSS

Reichen Akzentfarbe, Erscheinungsbild und Logo nicht, gibst du der Website auf der Seite **Veröffentlichen** unter **Eigenes CSS** eigene Stile. **Speichern und Vorschau** speichert und öffnet die Website in einem neuen Tab.

```css
html.site .site-header {
  background: #1d3557;
}
html.site .md-content h1 {
  color: #e63946;
}
html.site[data-theme] {
  --bg: #0d1b2a;
}
```

Beginne jeden Selektor mit `html.site`, dann gewinnen deine Stile gegen die eingebauten. Mit `html.site[data-theme="dark"]` bzw. `html.site[data-theme="light"]` gilt eine Regel nur im dunklen bzw. hellen Erscheinungsbild. Diese Bereiche haben feste Namen:

| Klasse | Bereich |
|---|---|
| `.site-header` | Kopfleiste oben, darin `.site-brand` (Logo, Titel, Untertitel) und `.site-search` (Suchfeld) |
| `.site-body` | alles unter der Kopfleiste |
| `.site-nav` | Seitenbaum links |
| `.site-content` | Spalte in der Mitte, darin `.site-crumbs` (Brotkrumen), `.site-article` bzw. `.md-content` (der Text der Seite) und `.site-pager` (Zurück und Weiter) |
| `.site-toc` | Inhaltsverzeichnis rechts |

Weil fremde Leute die Website lesen, darf das CSS nichts von außen laden und nichts ausführen. FerrumCloud weist es beim Speichern mit einem Hinweis ab, wenn es `@import`, `@font-face`, `image-set()`, das Zeichen `<` oder ein `url()` mit einer Adresse enthält. Erlaubt ist `url()` nur mit eingebetteten Bildern (`data:image/png`, `jpeg`, `gif` oder `webp`, kein SVG). Schriften, die auf dem Gerät des Lesers vorhanden sind, wählst du mit `font-family`. Höchstens 64 KB.
