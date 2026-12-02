// Die erfundenen Demo-Inhalte je Sprache an EINER Stelle: seed.mjs legt sie an, scenes.mjs
// sucht und klickt sie, fakes.mjs passt Mail, Wetter und Beobachten dazu an. Alle Namen,
// Firmen, Adressen und Texte sind erfunden; Adressen im Netz nur unter example.org und
// ähnlichen.
//
// demo(lang) liefert die Tabelle für 'de' oder 'en'. Daten (Rechnungen, Termine) liegen um
// "jetzt", damit die Bilder immer aktuell wirken.

const pad = (n) => String(n).padStart(2, '0')
const DAY = 86400e3

export function demo(lang = 'de', now = new Date()) {
  const daysAgo = (n) => new Date(now.getTime() - n * DAY)
  return lang === 'en' ? en(now, daysAgo) : de(now, daysAgo)
}

// ------------------------------------------------------------------------------ Deutsch
function de(now, daysAgo) {
  const year = now.getFullYear()
  const fmtDate = (d) => `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${d.getFullYear()}`
  const photoSets = {
    'Fotos/Urlaub an der See': [
      ['Strand am Morgen.jpg', 'sea', 3], ['Sonnenuntergang.jpg', 'sunset', 8], ['Bucht.jpg', 'sea', 11], ['Abendrot.jpg', 'sunset', 17],
      ['Ausblick.jpg', 'sea', 23], ['Hafenstadt bei Nacht.jpg', 'city', 5], ['Sternenhimmel.jpg', 'night', 13], ['Letzter Abend.jpg', 'sunset', 29],
    ],
    'Fotos/Wandern': [['Gipfel.jpg', 'mountains', 31], ['Bergsee.jpg', 'mountains', 37], ['Talblick.jpg', 'mountains', 41]],
    'Fotos/Garten': [['Blumenwiese.jpg', 'garden', 43], ['Sommer im Garten.jpg', 'garden', 47], ['Abend im Garten.jpg', 'sunset', 53]],
  }
  const planHead = '# Putzplan\n\n| Woche | Küche | Bad |\n|---|---|---|\n'
  return {
    lang: 'de',
    fmtDate,
    accounts: { group: 'Familie', guests: 'Gäste' },
    areas: { family: 'Familie', archive: 'Archiv' },
    files: {
      photoSets,
      notes: [
        ['Notizen/Einkaufsliste.md', '# Einkaufsliste\n\n- Milch\n- Brot\n- Äpfel\n- Kaffee\n- Blumenerde\n'],
        ['Notizen/Pinnwand.md', '## Diese Woche\n\n- **Mittwoch:** Elternabend 19 Uhr\n- Paket bei Nachbarn abholen\n- Fahrrad zur Inspektion\n'],
        ['Notizen/Ideen für den Sommer.md', '# Ideen für den Sommer\n\n1. Radtour an den See\n2. Zelten im Garten\n3. Flohmarkt organisieren\n'],
        ['Notizen/Entwurf.md', 'Alter Entwurf, kann weg.\n'],
        ['Projekte/Umzug/Checkliste.md', '# Umzug\n\n- [x] Kartons besorgen\n- [ ] Nachsendeauftrag\n- [ ] Strom ummelden\n'],
      ],
      floorPlan: { dir: 'Projekte/Umzug', name: 'Grundriss.png', text: 'Grundriss' },
      blurry: { dir: 'Fotos', name: 'Unscharf.jpg' },
      plan: {
        path: 'Haushalt/Putzplan.md',
        versions: [
          planHead + '| 1 | Anna | Ben |\n',
          planHead + '| 1 | Anna | Ben |\n| 2 | Ben | Clara |\n',
          planHead + '| 1 | Anna | Ben |\n| 2 | Ben | Clara |\n| 3 | Clara | Anna |\n',
          '# Putzplan\n\nWer ist wann dran?\n\n| Woche | Küche | Bad | Müll |\n|---|---|---|---|\n| 1 | Anna | Ben | Clara |\n| 2 | Ben | Clara | Anna |\n| 3 | Clara | Anna | Ben |\n',
        ],
      },
      recipe: ['Haushalt/Rezepte/Pfannkuchen.md', '# Pfannkuchen\n\n- 250 g Mehl\n- 3 Eier\n- 500 ml Milch\n- 1 Prise Salz\n'],
      familyPhotos: { dir: 'Fotos', list: [['Ausflug in die Stadt.jpg', 'city', 59], ['Familienfest.jpg', 'garden', 61]] },
      trash: ['Fotos/Unscharf.jpg', 'Notizen/Entwurf.md'],
      oldList: ['Notizen/Alte Liste.txt', 'Batterien\nGlühbirnen\n'],
      shareFolder: 'Fotos/Urlaub an der See',
      shareFile: 'Projekte/Umzug/Grundriss.png',
      sharePassword: 'umzug',
      // Was die Szenen anklicken
      shotFolder: 'Fotos/Urlaub an der See',
      shotFile: 'Sonnenuntergang.jpg',
      viewerFile: 'Strand am Morgen.jpg',
      notesFolder: 'Notizen',
      shareParent: 'Fotos',
      shareName: 'Urlaub an der See',
      versionsDir: 'Haushalt',
      versionsFile: 'Putzplan.md',
      // Tabelle für den Office-Editor (im gemeinsamen Bereich)
      sheet: {
        path: 'Haushalt/Haushaltsbuch.xlsx',
        title: 'Haushaltsbuch',
        sheet: 'Erstes Halbjahr',
        head: ['Monat', 'Einnahmen', 'Miete', 'Lebensmittel', 'Strom', 'Übrig'],
        months: ['Januar', 'Februar', 'März', 'April', 'Mai', 'Juni'],
        total: 'Summe',
      },
      // Textdokument für den Office-Editor (im gemeinsamen Bereich)
      doc: {
        path: 'Haushalt/Einladung Sommerfest.docx',
        title: 'Einladung zum Sommerfest',
        intro: 'Liebe Nachbarinnen und Nachbarn, am Samstag, dem 18. Juli, feiern wir ab 15 Uhr im Hof unser Sommerfest. Alle aus dem Haus und ihre Familien sind herzlich eingeladen.',
        heading: 'Was wir vorhaben',
        bullets: ['Kuchenbuffet und Grill (jeder bringt eine Kleinigkeit mit)', 'Flohmarkt für Kinder an der Garage', 'Musik und gemütliches Beisammensein bis in den Abend'],
        tableHead: ['Uhrzeit', 'Programm'],
        rows: [['15:00', 'Kaffee und Kuchen'], ['16:30', 'Flohmarkt der Kinder'], ['18:00', 'Grillen im Hof'], ['20:00', 'Musik und Ausklang']],
        closing: 'Bitte tragt euch bis Ende Juni in die Liste im Treppenhaus ein, damit wir besser planen können. Wir freuen uns auf euch!',
        footer: 'Hausgemeinschaft Lindenweg 12, Seite',
        comment: { author: 'Ben', text: 'Sollen wir auch die Häuser nebenan einladen?' },
      },
    },
    pdf: { dateLabel: 'Datum', recipient: 'Familie Beispiel, Musterweg 5, 12345 Musterstadt', total: 'Gesamtbetrag', footer: 'Dieses Dokument ist ein erfundenes Beispiel.' },
    docs: {
      inbox: null, // der Eingang heißt, wie der Server ihn anlegt ("Eingang")
      inboxDir: 'Eingang',
      tags: [['invoice', 'Rechnung', '#e74c3c'], ['power', 'Strom', '#facc15'], ['water', 'Wasser', '#3b82f6'], ['insurance', 'Versicherung', '#8b5cf6'], ['health', 'Gesundheit', '#22c55e'], ['car', 'Auto', '#0891b2'], ['tax', 'Steuer', '#f03b88']],
      privateTag: 'Wichtig',
      storagePaths: {
        invoices: ['Rechnungen', 'Dokumente/{{ correspondent }}/{{ created_year }}/{{ title }}'],
        insurance: ['Versicherungen', 'Dokumente/Versicherungen/{{ correspondent }}/{{ title }}'],
        tax: ['Steuer', 'Dokumente/Steuer/{{ created_year }}/{{ title }}'],
      },
      correspondents: { utility: 'Stadtwerke Musterstadt', insurer: 'Versicherung Beispiel AG', dentist: 'Zahnarztpraxis Dr. Muster', garage: 'Autohaus Muster', employer: 'Beispiel GmbH' },
      // Dokumententypen: [Name, Speicherpfad als Vorgabe]
      types: { invoice: ['Rechnung', 'invoices'], quote: ['Angebot', ''], info: ['Information', ''], contract: ['Vertrag', 'insurance'], mail: ['E-Mail', ''] },
      rules: [
        { name: 'Stadtwerke Strom', contentContains: 'Stadtwerke Musterstadt', corr: 'utility', type: 'invoice', tags: ['invoice', 'power'], titleTemplate: 'Stromrechnung {month}-{year}', sp: 'invoices' },
        { name: 'Versicherung', contentContains: 'Versicherung Beispiel AG', corr: 'insurer', type: 'contract', tags: ['insurance'], titleTemplate: '', sp: 'insurance' },
        { name: 'Zahnarzt', contentMode: 'words', contentContains: 'Zahnarztpraxis, Prophylaxe', corr: 'dentist', type: 'invoice', tags: ['invoice', 'health'], titleTemplate: '', sp: 'invoices' },
        { name: 'Autohaus', contentContains: 'Autohaus Muster', corr: 'garage', type: 'invoice', tags: ['invoice', 'car'], titleTemplate: '', sp: 'invoices' },
      ],
      defs: [
        { file: 'Flyer Gemeindefest.pdf', sender: 'Gemeinde Musterstadt', address: 'Rathausplatz 1, 12345 Musterstadt', title: 'Einladung zum Gemeindefest', date: daysAgo(2),
          body: ['Herzliche Einladung zum Gemeindefest auf dem Rathausplatz mit Musik, Kuchen und Flohmarkt.'], lines: [], total: '', inbox: true },
        { file: 'Rechnung Strom Oktober.pdf', sender: 'Stadtwerke Musterstadt', address: 'Energieweg 1, 12345 Musterstadt', title: 'Stromrechnung Oktober', date: daysAgo(40),
          body: ['Sehr geehrte Familie Beispiel,', 'für Ihren Stromverbrauch im Abrechnungszeitraum stellen wir Ihnen folgenden Betrag in Rechnung. Kundennummer 4711-0815.'],
          lines: [['Arbeitspreis 312 kWh', '96,72 €'], ['Grundpreis', '12,50 €'], ['Mehrwertsteuer 19 %', '20,75 €']], total: '129,97 €', inbox: false },
        { file: 'Rechnung Strom November.pdf', sender: 'Stadtwerke Musterstadt', address: 'Energieweg 1, 12345 Musterstadt', title: 'Stromrechnung November', date: daysAgo(6),
          body: ['Sehr geehrte Familie Beispiel,', 'für Ihren Stromverbrauch im Abrechnungszeitraum stellen wir Ihnen folgenden Betrag in Rechnung. Kundennummer 4711-0815.'],
          lines: [['Arbeitspreis 344 kWh', '106,64 €'], ['Grundpreis', '12,50 €'], ['Mehrwertsteuer 19 %', '22,64 €']], total: '141,78 €', inbox: true },
        { file: 'Wasser Abschlag.pdf', sender: 'Stadtwerke Musterstadt', address: 'Energieweg 1, 12345 Musterstadt', title: 'Abschlagsplan Wasser', date: daysAgo(120),
          body: ['Ihr neuer Abschlagsplan für Trinkwasser und Abwasser.'], lines: [['Monatlicher Abschlag', '38,00 €']], total: '', inbox: false },
        { file: 'Beitragsrechnung Hausrat.pdf', sender: 'Versicherung Beispiel AG', address: 'Sicherheitsplatz 3, 54321 Beispielstadt', title: 'Beitragsrechnung Hausratversicherung', date: daysAgo(3),
          body: ['Sehr geehrte Frau Beispiel,', 'anbei erhalten Sie die Beitragsrechnung für Ihre Hausratversicherung, Vertragsnummer HV-2026-118.'],
          lines: [['Jahresbeitrag Hausrat', '148,20 €'], ['Versicherungsteuer', '28,16 €']], total: '176,36 €', inbox: true },
        { file: 'Kfz Versicherung.pdf', sender: 'Versicherung Beispiel AG', address: 'Sicherheitsplatz 3, 54321 Beispielstadt', title: 'Versicherungsschein Kfz', date: daysAgo(200),
          body: ['Ihr Versicherungsschein für das Fahrzeug MU-ST 2026.'], lines: [['Haftpflicht', '312,00 €'], ['Teilkasko', '96,00 €']], total: '408,00 €', inbox: false },
        { file: 'Zahnarzt Rechnung.pdf', sender: 'Zahnarztpraxis Dr. Muster', address: 'Lächelgasse 8, 12345 Musterstadt', title: 'Rechnung Prophylaxe', date: daysAgo(1),
          body: ['Für die Behandlung am ' + fmtDate(daysAgo(9)) + ' berechnen wir:'], lines: [['Professionelle Zahnreinigung', '95,00 €']], total: '95,00 €', inbox: true },
        { file: 'Inspektion.pdf', sender: 'Autohaus Muster', address: 'Ringstraße 21, 12345 Musterstadt', title: 'Rechnung Inspektion', date: daysAgo(75),
          body: ['Rechnung für die Inspektion Ihres Fahrzeugs MU-ST 2026.'], lines: [['Inspektion nach Herstellervorgabe', '289,00 €'], ['Ölwechsel', '79,90 €']], total: '368,90 €', inbox: false },
        { file: 'Lohnsteuerbescheinigung.pdf', sender: 'Beispiel GmbH', address: 'Industriestraße 4, 12345 Musterstadt', title: 'Lohnsteuerbescheinigung', date: daysAgo(300), tax: true,
          body: ['Ausdruck der elektronischen Lohnsteuerbescheinigung für ' + (year - 1) + '.'], lines: [['Bruttoarbeitslohn', '48.200,00 €']], total: '', inbox: false },
      ],
      views: [['Rechnungen ' + year, 'invoice', true], ['Versicherungen', 'insurance', false]],
      searchWord: 'Rechnung',
    },
    wiki: {
      dir: 'Wiki',
      alias: 'Familienwiki',
      slug: 'familienwiki',
      title: 'Familienwiki',
      subtitle: 'Alles Wichtige rund um unser Zuhause',
      image: { dir: 'Technik/assets', name: 'router.png', text: 'Router im Flur' },
      pages: [
        ['index.md', `---
title: Familienwiki
---
# Willkommen im Familienwiki

Hier sammeln wir alles, was im Haushalt immer wieder gebraucht wird.

:::tip
Neue Seiten legst du im Seitenbaum links mit dem Plus an.
:::

## Schnellzugriff

- [Heizung entlüften](Haushalt/Heizung.md)
- [Mülltrennung](Haushalt/Muelltrennung.md)
- [WLAN für Gäste](Technik/WLAN.md)

## Notfallnummern

| Wer | Nummer |
|---|---|
| Hausverwaltung | 01234 567890 |
| Kinderarzt | 01234 112233 |
`],
        ['Haushalt/index.md', '# Haushalt\n\nAlles rund um Wohnung und Garten.\n'],
        ['Haushalt/Heizung.md', `# Heizung entlüften

Wenn die Heizkörper gluckern oder oben kalt bleiben, ist Luft im System.

## Das brauchst du

- Entlüftungsschlüssel (liegt in der Küchenschublade)
- Lappen und kleines Gefäß

## So geht es

1. Heizung abschalten und eine halbe Stunde warten.
2. Ventil oben am Heizkörper langsam öffnen, bis Wasser kommt.
3. Ventil schließen und den Druck am Kessel prüfen (1,5 bar).

:::warning
Der Druck darf nicht unter 1 bar fallen. Sonst Wasser nachfüllen.
:::

Siehe auch [Mülltrennung](Muelltrennung.md).
`],
        ['Haushalt/Muelltrennung.md', `# Mülltrennung

| Tonne | Was hinein darf | Abholung |
|---|---|---|
| Gelb | Verpackungen | Dienstag |
| Blau | Papier, Pappe | jeden zweiten Freitag |
| Braun | Bioabfall | Donnerstag |
| Grau | Restmüll | Montag |

:::info
Glas kommt in die Container an der Schule.
:::
`],
        ['Technik/index.md', '# Technik\n\nRouter, Drucker und alles mit Kabel.\n'],
        ['Technik/WLAN.md', `# WLAN für Gäste

Das Gästenetz heißt **Musterhaus-Gast**. Das Kennwort steht auf der Karte am Kühlschrank.

![Router im Flur](assets/router.png)

## Wenn nichts mehr geht

1. Router aus- und nach zehn Sekunden wieder einschalten.
2. Zwei Minuten warten, bis alle Lampen grün leuchten.

\`\`\`
Name: Musterhaus-Gast
Band: 2,4 und 5 GHz
\`\`\`
`],
        ['Technik/Drucker.md', '# Drucker\n\nDer Drucker steht im Arbeitszimmer und druckt beidseitig.\n\n- Toner: Typ 12A\n- Papier: A4, 80 g\n'],
      ],
      // Zweites, privates Wiki im eigenen Bereich
      private: { dir: 'Rezepte', alias: 'Rezepte', pages: [['index.md', '# Rezepte\n\nUnsere Lieblingsrezepte.\n'], ['Kartoffelsuppe.md', '# Kartoffelsuppe\n\n- 1 kg Kartoffeln\n- 2 Möhren\n- 1 Zwiebel\n']] },
      shotPage: 'Haushalt/Heizung.md',
      editPage: 'Technik/WLAN.md',
    },
    contacts: {
      defaultBook: null, // wie der Server es anlegt ("Kontakte")
      familyBook: 'Familie',
      address: (i) => ({ street: `Musterweg ${i + 3}`, city: 'Musterstadt', postalCode: '12345', country: 'Deutschland' }),
      note: 'Hat einen Zweitschlüssel für die Wohnung.',
      people: [
        { given: 'Maria', family: 'Sommer', org: 'Gemeinde Musterstadt', title: 'Bürgerbüro', phone: '01234 556677', email: 'maria.sommer@example.org', bday: 1, groups: ['Nachbarn'] },
        { given: 'Jonas', family: 'Winter', org: 'Autohaus Muster', title: 'Werkstatt', phone: '01234 998877', email: 'jonas.winter@example.com', bday: 5, groups: ['Handwerker'] },
        { given: 'Lena', family: 'Herbst', org: '', title: '', phone: '0170 1234567', email: 'lena.herbst@example.net', bday: 12, groups: ['Freunde'] },
        { given: 'Paul', family: 'Frühling', org: 'Schreinerei Frühling', title: 'Meister', phone: '01234 445566', email: 'info@schreinerei.example', bday: 40, groups: ['Handwerker'] },
        { given: 'Sophie', family: 'Berg', org: 'Zahnarztpraxis Dr. Muster', title: 'Praxisteam', phone: '01234 112233', email: 'praxis@zahnarzt.example', bday: 80, groups: ['Ärzte'] },
        { given: 'Tim', family: 'Tal', org: '', title: '', phone: '0171 7654321', email: 'tim.tal@example.org', bday: 150, groups: ['Freunde'] },
        { given: 'Emma', family: 'Wald', org: 'Grundschule Musterstadt', title: 'Klassenlehrerin', phone: '01234 887766', email: 'e.wald@schule.example', bday: 200, groups: ['Schule'] },
        { given: 'Noah', family: 'Feld', org: '', title: '', phone: '0172 1112223', email: 'noah.feld@example.com', bday: 260, groups: ['Freunde', 'Nachbarn'] },
        { given: 'Hanna', family: 'Bach', org: 'Kinderarztpraxis am Park', title: 'Ärztin', phone: '01234 334455', email: 'praxis@kinderarzt.example', bday: 300, groups: ['Ärzte'] },
      ],
      shotName: 'Maria Sommer',
    },
    calendar: {
      family: 'Familie',
      work: 'Arbeit',
      events: {
        team: ['Teambesprechung', 'Raum 2'],
        swim: ['Schwimmkurs Clara', 'Hallenbad'],
        parents: ['Elternabend', 'Grundschule Musterstadt', 'Thema: Klassenfahrt im Frühjahr'],
        dentist: ['Zahnarzt', 'Lächelgasse 8'],
        project: 'Projekt Abstimmung',
        bike: 'Fahrrad zur Inspektion',
        bbq: ['Grillabend bei Sommers', 'Musterweg 3'],
        run: 'Laufen im Park',
        lunch: 'Mittagessen mit Lena',
        holidays: 'Ferien',
        parcel: 'Paket beim Nachbarn abholen',
      },
      todos: [['Steuererklärung abgeben', 12, 1], ['Geschenk für Lena besorgen', 3, 5], ['Winterreifen wechseln', 8, 5]],
      done: 'Kartons besorgen',
    },
    music: {
      dir: 'Musik',
      albums: [
        { artist: 'Nordlicht Ensemble', album: 'Polarnacht', year: 2024, genre: 'Ambient', tracks: ['Erstes Licht', 'Eisblumen', 'Polarnacht', 'Sternenstaub', 'Morgenröte'], base: 220 },
        { artist: 'Die Gartenzwerge', album: 'Unkraut vergeht nicht', year: 2021, genre: 'Pop', tracks: ['Rasen mähen', 'Gießkanne', 'Komposthaufen', 'Sommerregen'], base: 330 },
        { artist: 'Clara Klang', album: 'Morgenrot', year: 2023, genre: 'Jazz', tracks: ['Kaffee am Fenster', 'Straßenbahn', 'Regen in der Stadt', 'Nachtschicht', 'Morgenrot'], base: 262 },
        { artist: 'Kiesel & Sand', album: 'Gezeiten', year: 2019, genre: 'Folk', tracks: ['Ebbe', 'Flut', 'Möwen', 'Strandgut'], base: 294 },
        { artist: 'Stadtrand Trio', album: 'Laternen', year: 2022, genre: 'Jazz', tracks: ['Blaue Stunde', 'Laternen', 'Letzte Bahn', 'Kopfsteinpflaster'], base: 196 },
        { artist: 'Die Gartenzwerge', album: 'Blühende Zeiten', year: 2017, genre: 'Pop', tracks: ['Tulpenfeld', 'Hummelflug', 'Zaungast'], base: 349 },
        { artist: 'Kiesel & Sand', album: 'Leise Wellen', year: 2016, genre: 'Folk', tracks: ['Dünengras', 'Leuchtfeuer', 'Fernweh', 'Heimathafen'], base: 277 },
        { artist: 'Nordlicht Ensemble', album: 'Fjordlieder', year: 2020, genre: 'Ambient', tracks: ['Fjord', 'Nebel', 'Heimkehr'], base: 247 },
      ],
      playlists: ['Lieblingslieder', 'Zum Einschlafen'],
    },
    books: {
      dir: 'Bücher',
      defs: [
        { file: 'Die Reise zum Leuchtturm.epub', kind: 'sea', title: 'Die Reise zum Leuchtturm', author: 'Marta Kieselbach', series: 'Küstengeschichten', idx: 1 },
        { file: 'Sturm über der Bucht.epub', kind: 'sunset', title: 'Sturm über der Bucht', author: 'Marta Kieselbach', series: 'Küstengeschichten', idx: 2 },
        { file: 'Der kleine Gärtner.epub', kind: 'garden', title: 'Der kleine Gärtner', author: 'Theo Grünwald', series: '', idx: 1 },
        { file: 'Nachts im Museum der Dinge.epub', kind: 'night', title: 'Nachts im Museum der Dinge', author: 'Ida Sternberg', series: '', idx: 1 },
      ],
      chapters: ['Erstes Kapitel', 'Zweites Kapitel', 'Drittes Kapitel', 'Viertes Kapitel'],
      sentences: [
        'Der Wind kam vom Meer und trug den Geruch von Salz und Tang über die Dünen.',
        'Auf dem Weg zum Hafen zählte sie die Möwen, die auf den Pfählen saßen, und verlor jedes Mal den Faden.',
        'Niemand wusste genau, wann der alte Leuchtturm zuletzt geleuchtet hatte, aber alle erzählten davon.',
        'Im Laden an der Ecke gab es Brot, Briefmarken und Neuigkeiten, und das meiste davon war frisch.',
        'Sie nahm die Karte aus der Tasche, faltete sie auf und strich mit dem Finger die Küstenlinie entlang.',
        'Als die Sonne tiefer sank, färbte sich das Wasser erst golden, dann rosa und schließlich tiefblau.',
        'Ihr Großvater hatte immer gesagt, dass man das Meer nicht verstehen müsse, um es zu mögen.',
        'Am nächsten Morgen lag Nebel über dem Watt, und die Welt war so still, als hielte sie den Atem an.',
        'Der Fährmann grüßte mit zwei Fingern an der Mütze und sprach den ganzen Weg über kein Wort.',
        'Hinter dem Deich begannen die Wiesen, auf denen Schafe standen, die sich für nichts interessierten.',
        'In der Küche roch es nach Tee mit Kandis, und auf dem Fensterbrett trocknete ein Strauß Strandflieder.',
        'Sie schrieb jeden Abend drei Zeilen in ihr Heft, auch an Tagen, an denen nichts geschehen war.',
        'Der Schlüssel zum Leuchtturm hing an einem roten Band hinter der Tür des Hafenmeisters.',
        'Oben auf der Galerie pfiff der Wind so laut, dass sie ihre eigenen Gedanken kaum hörte.',
        'Von hier aus sah man die Inseln wie dunkle Perlen auf einer grauen Schnur.',
        'Es war der Tag, an dem sie beschloss, den Sommer nicht mehr zu zählen, sondern zu leben.',
        'Der Bäcker behauptete, er könne am Duft der Luft erkennen, ob am Abend ein Gewitter käme.',
        'Auf dem Rückweg sammelte sie flache Steine, die sich gut übers Wasser springen ließen.',
        'Die Glocke der kleinen Kirche schlug sechs, und irgendwo bellte ein Hund zur Antwort.',
        'Manchmal genügt ein Licht in der Ferne, um zu wissen, dass man den Weg nach Hause findet.',
      ],
      pdf: { file: 'Gartenhandbuch.pdf', sender: 'Gartenfreunde Musterstadt', address: 'Kleingartenweg 2, 12345 Musterstadt', title: 'Gartenhandbuch für Einsteiger' },
    },
    bookmarks: [
      { folder: 'Nachrichten', items: [
        [1, 'https://news.example.org/', 'Nachrichten aus Musterstadt', 'lokal,nachrichten', 'Was in der Stadt passiert.', '0xd62828'],
        [2, 'https://wetter.example.com/musterstadt', 'Wetter Musterstadt', 'wetter', 'Vorhersage für die nächsten Tage.', '0x0077b6'],
      ] },
      { folder: 'Rezepte', items: [
        [3, 'https://rezepte.example.org/pfannkuchen', 'Pfannkuchen wie bei Oma', 'kochen,süß', 'Einfach und schnell.', '0xf77f00'],
        [4, 'https://rezepte.example.org/suppe', 'Kürbissuppe', 'kochen,herbst', 'Mit Ingwer und Kokosmilch.', '0xe85d04'],
        [5, 'https://backen.example.net/brot', 'Brot backen für Anfänger', 'backen', 'Sauerteig Schritt für Schritt.', '0x9c6644'],
      ] },
      { folder: 'Technik', sub: { folder: 'Heimnetz', items: [
        [6, 'https://router.example.com/anleitung', 'Router Anleitung', 'technik,netz', 'Handbuch des Routers.', '0x2d6a4f'],
      ] }, items: [
        [7, 'https://example.org/', 'Example Domain', 'technik', 'Beispielseite für Dokumentation.', '0x4361ee'],
        [8, 'https://drucker.example.net/treiber', 'Druckertreiber', 'technik', 'Treiber und Firmware.', '0x6c757d'],
      ] },
      { folder: 'Reisen', items: [
        [9, 'https://bahn.example.org/', 'Zugverbindungen', 'reisen', 'Fahrpläne und Tickets.', '0xc1121f'],
        [10, 'https://camping.example.com/ostsee', 'Campingplätze an der Ostsee', 'reisen,sommer', 'Plätze mit Meerblick.', '0x00b4d8'],
        [11, 'https://museum.example.net/', 'Museum der Dinge', 'reisen,kultur', 'Öffnungszeiten und Ausstellungen.', '0x7b2cbf'],
      ] },
      { items: [[12, 'https://bibliothek.example.org/', 'Stadtbibliothek', 'lesen,lokal', 'Ausleihe verlängern.', '0x606c38']] },
    ],
    watch: {
      app: { name: 'Notizblock', repo: 'beispiel/notizblock', asset: 'Notizblock' },
      viewer: { name: 'Bildbetrachter', repo: 'beispiel/bildbetrachter' },
      page1: { name: 'Angebote im Gartencenter', url: 'https://garten.example.com/angebote', selector: '#angebote', keyword: 'Rasenmäher' },
      page2: { name: 'Termine der Stadtbibliothek', url: 'https://bibliothek.example.org/termine' },
      downloads: 'Downloads',
    },
    backup: {
      repo: 'Externe Festplatte', plan: 'Familie täglich', archive: 'familie-{now}', dir: 'familie',
      // Änderungen zwischen den beiden Sicherungen (Unterschied zum vorherigen Archiv)
      diff: { folder: 'Haushalt', list: 'Einkaufsliste.txt', old: 'Entwurf Urlaubsplanung.txt', newDir: 'Belege 2026', newFiles: ['Quittung Fahrrad.txt', 'Rechnung Heizung.txt', 'Garantie Waschmaschine.txt'] },
    },
    vault: {
      group: 'Streaming',
      logins: [
        { title: 'Online-Banking', username: 'anna.beispiel', password: 'K7#vQp9!mX2rLw4', urls: ['https://bank.example.org'], tags: ['Finanzen'], favorite: true, totp: { secret: 'JBSWY3DPEHPK3PXP', algorithm: 'SHA1', digits: 6, period: 30 }, fields: [{ name: 'PIN Telefonbanking', value: '4826', hidden: true }], history: [{ password: 'Alt-Kennwort-2024', changedAt: 0 }] },
        { title: 'Stadtwerke Kundenportal', username: 'anna@example.org', password: 'Fluss-Laterne-Ahorn-42', urls: ['https://kunden.stadtwerke.example.org'], tags: ['Haushalt'], favorite: true, notes: 'Kundennummer 4711-0815' },
        { title: 'Versicherungsportal', username: 'anna.beispiel', password: 'Tz8$pLm2!qWe', urls: ['https://portal.versicherung.example.com'], tags: ['Finanzen'], totp: { secret: 'KRUGKIDROVUWG2ZA', algorithm: 'SHA1', digits: 6, period: 30 } },
        { title: 'Fotobuch-Shop', username: 'anna@example.org', password: 'Wolke-Bucht-Mosaik-8', urls: ['https://fotobuch.example.com'], tags: ['Einkaufen'] },
        { title: 'Router im Heimnetz', username: 'admin', password: 'Rx4!nW9#kLz2', urls: ['http://192.0.2.1'], tags: ['Haushalt'] },
        { title: 'Mailkonto Familie', username: 'familie@example.org', password: 'Brief-Taube-Garten-15', urls: ['https://mail.example.org'], tags: ['Haushalt'], totp: { secret: 'MFRGGZDFMZTWQ2LK', algorithm: 'SHA1', digits: 6, period: 30 } },
      ],
      note: { title: 'WLAN für Gäste', notes: 'Netz: Beispiel-Gast\nKennwort: Sonne-Wolke-Regen-7', tags: ['Haushalt'] },
      groupLogins: [
        { title: 'Videodienst', username: 'familie@example.org', password: 'Kino-Abend-Popcorn-3', urls: ['https://video.example.com'], tags: [] },
        { title: 'Musikdienst', username: 'familie@example.org', password: 'Takt-Melodie-Chor-9', urls: ['https://musik.example.com'], tags: [] },
      ],
      attachments: [{ name: 'Ersatzcodes-Onlinebanking.txt', text: 'Ersatzcodes (Beispiel)\n1111-2222\n3333-4444\n' }],
      fromBen: { title: 'Paketstation', username: 'ben.beispiel', password: 'Paket-Kiste-Tor-21', urls: ['https://paket.example.org'], tags: [], notes: 'Abholcode kommt per Mail.' },
    },
    overview: {
      weather: { name: 'Musterstadt', admin: 'Beispielland', country: 'Deutschland', lat: 52.52, lon: 13.41 },
      notePath: 'Notizen/Pinnwand.md',
    },
    mail: {
      me: { display: 'Anna Beispiel', account: 'Privat' },
      // Absender: Name, Adresse, Betreff
      from: {
        neighbor: ['Maria Sommer', 'maria.sommer@example.org'],
        utility: ['Stadtwerke Musterstadt', 'service@stadtwerke.example'],
        friend: ['Lena Herbst', 'lena.herbst@example.net'],
        school: ['Grundschule Musterstadt', 'sekretariat@schule.example'],
        garage: ['Jonas Winter', 'jonas.winter@example.com'],
        library: ['Bibliothek Musterstadt', 'info@bibliothek.example.org'],
        carpenter: ['Paul Frühling', 'info@schreinerei.example'],
        friend2: ['Tim Tal', 'tim.tal@example.org'],
        insurer: ['Versicherung Beispiel AG', 'kundenservice@versicherung.example'],
        friend3: ['Noah Feld', 'noah.feld@example.com'],
        club: ['Gartenfreunde Musterstadt', 'vorstand@gartenfreunde.example'],
        teacher: ['Emma Wald', 'e.wald@schule.example'],
      },
      where: 'Musterweg 3, Garten hinter dem Haus',
      folders: { family: ['Familie', 'Familie'], club: ['Verein', 'Verein'] },
    },
  }
}

// ------------------------------------------------------------------------------ English
function en(now, daysAgo) {
  const year = now.getFullYear()
  const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
  // Schreibweise "November 3, 2026": die Datumserkennung der Dokumente kennt sie.
  const fmtDate = (d) => `${months[d.getMonth()]} ${d.getDate()}, ${d.getFullYear()}`
  const photoSets = {
    'Photos/Holiday by the Sea': [
      ['Beach in the Morning.jpg', 'sea', 3], ['Sunset.jpg', 'sunset', 8], ['Bay.jpg', 'sea', 11], ['Red Sky.jpg', 'sunset', 17],
      ['View.jpg', 'sea', 23], ['Harbor Town at Night.jpg', 'city', 5], ['Starry Sky.jpg', 'night', 13], ['Last Evening.jpg', 'sunset', 29],
    ],
    'Photos/Hiking': [['Summit.jpg', 'mountains', 31], ['Mountain Lake.jpg', 'mountains', 37], ['Valley View.jpg', 'mountains', 41]],
    'Photos/Garden': [['Wildflower Meadow.jpg', 'garden', 43], ['Summer in the Garden.jpg', 'garden', 47], ['Evening in the Garden.jpg', 'sunset', 53]],
  }
  const planHead = '# Cleaning Rota\n\n| Week | Kitchen | Bathroom |\n|---|---|---|\n'
  return {
    lang: 'en',
    fmtDate,
    accounts: { group: 'Family', guests: 'Guests' },
    areas: { family: 'Family', archive: 'Archive' },
    files: {
      photoSets,
      notes: [
        ['Notes/Shopping List.md', '# Shopping List\n\n- Milk\n- Bread\n- Apples\n- Coffee\n- Potting soil\n'],
        ['Notes/Pinboard.md', '## This week\n\n- **Wednesday:** Parents\' evening at 7 pm\n- Pick up parcel from the neighbors\n- Take the bike in for a service\n'],
        ['Notes/Ideas for the Summer.md', '# Ideas for the Summer\n\n1. Bike ride to the lake\n2. Camping in the garden\n3. Organize a yard sale\n'],
        ['Notes/Draft.md', 'Old draft, can go.\n'],
        ['Projects/Moving House/Checklist.md', '# Moving House\n\n- [x] Get boxes\n- [ ] Forward the mail\n- [ ] Transfer the electricity contract\n'],
      ],
      floorPlan: { dir: 'Projects/Moving House', name: 'Floor Plan.png', text: 'Floor plan' },
      blurry: { dir: 'Photos', name: 'Blurry.jpg' },
      plan: {
        path: 'Household/Cleaning Rota.md',
        versions: [
          planHead + '| 1 | Anna | Ben |\n',
          planHead + '| 1 | Anna | Ben |\n| 2 | Ben | Clara |\n',
          planHead + '| 1 | Anna | Ben |\n| 2 | Ben | Clara |\n| 3 | Clara | Anna |\n',
          '# Cleaning Rota\n\nWho does what when?\n\n| Week | Kitchen | Bathroom | Bins |\n|---|---|---|---|\n| 1 | Anna | Ben | Clara |\n| 2 | Ben | Clara | Anna |\n| 3 | Clara | Anna | Ben |\n',
        ],
      },
      recipe: ['Household/Recipes/Pancakes.md', '# Pancakes\n\n- 250 g flour\n- 3 eggs\n- 500 ml milk\n- 1 pinch of salt\n'],
      familyPhotos: { dir: 'Photos', list: [['Trip to the City.jpg', 'city', 59], ['Family Party.jpg', 'garden', 61]] },
      trash: ['Photos/Blurry.jpg', 'Notes/Draft.md'],
      oldList: ['Notes/Old List.txt', 'Batteries\nLight bulbs\n'],
      shareFolder: 'Photos/Holiday by the Sea',
      shareFile: 'Projects/Moving House/Floor Plan.png',
      sharePassword: 'moving',
      shotFolder: 'Photos/Holiday by the Sea',
      shotFile: 'Sunset.jpg',
      viewerFile: 'Beach in the Morning.jpg',
      notesFolder: 'Notes',
      shareParent: 'Photos',
      shareName: 'Holiday by the Sea',
      versionsDir: 'Household',
      versionsFile: 'Cleaning Rota.md',
      sheet: {
        path: 'Household/Household Budget.xlsx',
        title: 'Household Budget',
        sheet: 'First Half',
        head: ['Month', 'Income', 'Rent', 'Groceries', 'Power', 'Left'],
        months: ['January', 'February', 'March', 'April', 'May', 'June'],
        total: 'Total',
      },
      doc: {
        path: 'Household/Summer Party Invitation.docx',
        title: 'Summer Party Invitation',
        intro: 'Dear neighbors, on Saturday, July 18, we are holding our summer party in the courtyard from 3 pm. Everyone in the building and their families are warmly invited.',
        heading: 'What we have planned',
        bullets: ['Cake buffet and barbecue (everyone brings a little something)', 'Kids flea market by the garage', 'Music and a relaxed get-together into the evening'],
        tableHead: ['Time', 'Program'],
        rows: [['3:00 pm', 'Coffee and cake'], ['4:30 pm', 'Kids flea market'], ['6:00 pm', 'Barbecue in the courtyard'], ['8:00 pm', 'Music and wrap-up']],
        closing: 'Please add your name to the list in the stairwell by the end of June so we can plan better. We look forward to seeing you!',
        footer: 'Linden Lane 12 residents, page',
        comment: { author: 'Ben', text: 'Should we invite the houses next door too?' },
      },
    },
    pdf: { dateLabel: 'Date', recipient: 'The Example Family, 5 Maple Lane, Maplewood 12345', total: 'Total', footer: 'This document is a made-up example.' },
    docs: {
      inbox: 'Inbox', // der Server legt "Eingang" an; der Seed benennt ihn um
      inboxDir: 'Inbox',
      tags: [['invoice', 'Invoice', '#e74c3c'], ['power', 'Electricity', '#facc15'], ['water', 'Water', '#3b82f6'], ['insurance', 'Insurance', '#8b5cf6'], ['health', 'Health', '#22c55e'], ['car', 'Car', '#0891b2'], ['tax', 'Taxes', '#f03b88']],
      privateTag: 'Important',
      storagePaths: {
        invoices: ['Invoices', 'Documents/{{ correspondent }}/{{ created_year }}/{{ title }}'],
        insurance: ['Insurance', 'Documents/Insurance/{{ correspondent }}/{{ title }}'],
        tax: ['Taxes', 'Documents/Taxes/{{ created_year }}/{{ title }}'],
      },
      correspondents: { utility: 'Maplewood Utilities', insurer: 'Example Insurance Inc.', dentist: 'Bright Smile Dental', garage: 'Maplewood Motors', employer: 'Example Corp.' },
      // Dokumententypen: [Name, Speicherpfad als Vorgabe]
      types: { invoice: ['Invoice', 'invoices'], quote: ['Quote', ''], info: ['Information', ''], contract: ['Contract', 'insurance'], mail: ['Email', ''] },
      rules: [
        { name: 'Utilities electricity', contentContains: 'Maplewood Utilities', corr: 'utility', type: 'invoice', tags: ['invoice', 'power'], titleTemplate: 'Electricity bill {month}-{year}', sp: 'invoices' },
        { name: 'Insurance', contentContains: 'Example Insurance Inc.', corr: 'insurer', type: 'contract', tags: ['insurance'], titleTemplate: '', sp: 'insurance' },
        { name: 'Dentist', contentMode: 'words', contentContains: 'Bright Smile, cleaning', corr: 'dentist', type: 'invoice', tags: ['invoice', 'health'], titleTemplate: '', sp: 'invoices' },
        { name: 'Garage', contentContains: 'Maplewood Motors', corr: 'garage', type: 'invoice', tags: ['invoice', 'car'], titleTemplate: '', sp: 'invoices' },
      ],
      defs: [
        { file: 'Town Fair Flyer.pdf', sender: 'Town of Maplewood', address: '1 Town Hall Square, Maplewood 12345', title: 'Invitation to the town fair', date: daysAgo(2),
          body: ['You are warmly invited to the town fair on Town Hall Square with music, cake and a flea market.'], lines: [], total: '', inbox: true },
        { file: 'Electricity Bill October.pdf', sender: 'Maplewood Utilities', address: '1 Energy Way, Maplewood 12345', title: 'Electricity bill October', date: daysAgo(40),
          body: ['Dear Example family,', 'for your electricity use in the billing period we are charging you the following amount. Customer number 4711-0815.'],
          lines: [['Energy charge 312 kWh', '$96.72'], ['Basic charge', '$12.50'], ['Sales tax 7 %', '$7.65']], total: '$116.87', inbox: false },
        { file: 'Electricity Bill November.pdf', sender: 'Maplewood Utilities', address: '1 Energy Way, Maplewood 12345', title: 'Electricity bill November', date: daysAgo(6),
          body: ['Dear Example family,', 'for your electricity use in the billing period we are charging you the following amount. Customer number 4711-0815.'],
          lines: [['Energy charge 344 kWh', '$106.64'], ['Basic charge', '$12.50'], ['Sales tax 7 %', '$8.34']], total: '$127.48', inbox: true },
        { file: 'Water Installments.pdf', sender: 'Maplewood Utilities', address: '1 Energy Way, Maplewood 12345', title: 'Water installment plan', date: daysAgo(120),
          body: ['Your new installment plan for drinking water and wastewater.'], lines: [['Monthly installment', '$38.00']], total: '', inbox: false },
        { file: 'Home Insurance Premium.pdf', sender: 'Example Insurance Inc.', address: '3 Safety Plaza, Exampleton 54321', title: 'Premium statement home insurance', date: daysAgo(3),
          body: ['Dear Ms. Example,', 'please find enclosed the premium statement for your home contents insurance, policy number HV-2026-118.'],
          lines: [['Annual premium home contents', '$148.20'], ['Insurance tax', '$28.16']], total: '$176.36', inbox: true },
        { file: 'Car Insurance.pdf', sender: 'Example Insurance Inc.', address: '3 Safety Plaza, Exampleton 54321', title: 'Car insurance policy', date: daysAgo(200),
          body: ['Your insurance policy for the vehicle MW 2026.'], lines: [['Liability', '$312.00'], ['Partial cover', '$96.00']], total: '$408.00', inbox: false },
        { file: 'Dentist Invoice.pdf', sender: 'Bright Smile Dental', address: '8 Smile Street, Maplewood 12345', title: 'Invoice dental cleaning', date: daysAgo(1),
          body: ['For the treatment on ' + fmtDate(daysAgo(9)) + ' we charge:'], lines: [['Professional dental cleaning', '$95.00']], total: '$95.00', inbox: true },
        { file: 'Car Service.pdf', sender: 'Maplewood Motors', address: '21 Ring Road, Maplewood 12345', title: 'Invoice car service', date: daysAgo(75),
          body: ['Invoice for the service of your vehicle MW 2026.'], lines: [['Service to manufacturer schedule', '$289.00'], ['Oil change', '$79.90']], total: '$368.90', inbox: false },
        { file: 'Wage Statement.pdf', sender: 'Example Corp.', address: '4 Industry Street, Maplewood 12345', title: 'Annual wage statement', date: daysAgo(300), tax: true,
          body: ['Printout of the electronic wage statement for ' + (year - 1) + '.'], lines: [['Gross wages', '$48,200.00']], total: '', inbox: false },
      ],
      views: [['Invoices ' + year, 'invoice', true], ['Insurance', 'insurance', false]],
      searchWord: 'Invoice',
    },
    wiki: {
      dir: 'Wiki',
      alias: 'Family Wiki',
      slug: 'family-wiki',
      title: 'Family Wiki',
      subtitle: 'Everything that matters about our home',
      image: { dir: 'Tech/assets', name: 'router.png', text: 'Router in the hallway' },
      pages: [
        ['index.md', `---
title: Family Wiki
---
# Welcome to the Family Wiki

This is where we collect everything the household needs again and again.

:::tip
Create new pages with the plus in the page tree on the left.
:::

## Quick links

- [Bleeding the radiators](Household/Heating.md)
- [Recycling](Household/Recycling.md)
- [Guest Wi-Fi](Tech/WiFi.md)

## Emergency numbers

| Who | Number |
|---|---|
| Property management | 555-0190 |
| Pediatrician | 555-0123 |
`],
        ['Household/index.md', '# Household\n\nEverything about the house and garden.\n'],
        ['Household/Heating.md', `# Bleeding the radiators

When the radiators gurgle or stay cold at the top, there is air in the system.

## What you need

- Radiator key (in the kitchen drawer)
- A cloth and a small container

## How it works

1. Turn off the heating and wait half an hour.
2. Slowly open the valve at the top of the radiator until water comes out.
3. Close the valve and check the pressure at the boiler (1.5 bar).

:::warning
The pressure must not drop below 1 bar. Otherwise top up the water.
:::

See also [Recycling](Recycling.md).
`],
        ['Household/Recycling.md', `# Recycling

| Bin | What goes in | Collection |
|---|---|---|
| Yellow | Packaging | Tuesday |
| Blue | Paper, cardboard | every other Friday |
| Brown | Food and garden waste | Thursday |
| Gray | Everything else | Monday |

:::info
Glass goes into the containers next to the school.
:::
`],
        ['Tech/index.md', '# Tech\n\nRouter, printer and everything with a cable.\n'],
        ['Tech/WiFi.md', `# Guest Wi-Fi

The guest network is called **MapleHouse-Guest**. The password is on the card on the fridge.

![Router in the hallway](assets/router.png)

## When nothing works

1. Turn the router off and back on after ten seconds.
2. Wait two minutes until all lights are green.

\`\`\`
Name: MapleHouse-Guest
Band: 2.4 and 5 GHz
\`\`\`
`],
        ['Tech/Printer.md', '# Printer\n\nThe printer is in the study and prints on both sides.\n\n- Toner: type 12A\n- Paper: Letter, 20 lb\n'],
      ],
      private: { dir: 'Recipes', alias: 'Recipes', pages: [['index.md', '# Recipes\n\nOur favorite recipes.\n'], ['Potato Soup.md', '# Potato Soup\n\n- 2 lb potatoes\n- 2 carrots\n- 1 onion\n']] },
      shotPage: 'Household/Heating.md',
      editPage: 'Tech/WiFi.md',
    },
    contacts: {
      defaultBook: 'Contacts',
      familyBook: 'Family',
      address: (i) => ({ street: `${i + 3} Maple Lane`, city: 'Maplewood', postalCode: '12345', country: 'United States' }),
      note: 'Has a spare key to the house.',
      people: [
        { given: 'Megan', family: 'Summers', org: 'Town of Maplewood', title: 'Citizen services', phone: '555-0142', email: 'megan.summers@example.org', bday: 1, groups: ['Neighbors'] },
        { given: 'Jack', family: 'Winters', org: 'Maplewood Motors', title: 'Workshop', phone: '555-0187', email: 'jack.winters@example.com', bday: 5, groups: ['Tradespeople'] },
        { given: 'Lucy', family: 'Hart', org: '', title: '', phone: '555-0163', email: 'lucy.hart@example.net', bday: 12, groups: ['Friends'] },
        { given: 'Paul', family: 'Spring', org: 'Spring Carpentry', title: 'Master carpenter', phone: '555-0155', email: 'info@carpentry.example', bday: 40, groups: ['Tradespeople'] },
        { given: 'Sophie', family: 'Hill', org: 'Bright Smile Dental', title: 'Practice team', phone: '555-0133', email: 'office@dentist.example', bday: 80, groups: ['Doctors'] },
        { given: 'Tom', family: 'Dale', org: '', title: '', phone: '555-0176', email: 'tom.dale@example.org', bday: 150, groups: ['Friends'] },
        { given: 'Emma', family: 'Wood', org: 'Maplewood Elementary School', title: 'Class teacher', phone: '555-0168', email: 'e.wood@school.example', bday: 200, groups: ['School'] },
        { given: 'Noah', family: 'Fields', org: '', title: '', phone: '555-0112', email: 'noah.fields@example.com', bday: 260, groups: ['Friends', 'Neighbors'] },
        { given: 'Hannah', family: 'Brooks', org: 'Parkside Pediatrics', title: 'Pediatrician', phone: '555-0145', email: 'office@pediatrics.example', bday: 300, groups: ['Doctors'] },
      ],
      shotName: 'Megan Summers',
    },
    calendar: {
      family: 'Family',
      work: 'Work',
      events: {
        team: ['Team meeting', 'Room 2'],
        swim: ['Swimming lessons Clara', 'Indoor pool'],
        parents: ['Parents\' evening', 'Maplewood Elementary School', 'Topic: class trip in spring'],
        dentist: ['Dentist', '8 Smile Street'],
        project: 'Project sync',
        bike: 'Bike service',
        bbq: ['Barbecue at the Summers\'', '3 Maple Lane'],
        run: 'Run in the park',
        lunch: 'Lunch with Lucy',
        holidays: 'School holidays',
        parcel: 'Pick up parcel from the neighbors',
      },
      todos: [['File the tax return', 12, 1], ['Buy a present for Lucy', 3, 5], ['Switch to winter tires', 8, 5]],
      done: 'Get moving boxes',
    },
    music: {
      dir: 'Music',
      albums: [
        { artist: 'Northern Lights Ensemble', album: 'Polar Night', year: 2024, genre: 'Ambient', tracks: ['First Light', 'Frost Flowers', 'Polar Night', 'Stardust', 'Daybreak'], base: 220 },
        { artist: 'The Garden Gnomes', album: 'Weeds Never Die', year: 2021, genre: 'Pop', tracks: ['Mowing the Lawn', 'Watering Can', 'Compost Heap', 'Summer Rain'], base: 330 },
        { artist: 'Clara Bell', album: 'Red Morning', year: 2023, genre: 'Jazz', tracks: ['Coffee by the Window', 'Tram Ride', 'Rain in the City', 'Night Shift', 'Red Morning'], base: 262 },
        { artist: 'Pebble & Sand', album: 'Tides', year: 2019, genre: 'Folk', tracks: ['Ebb', 'Flood', 'Seagulls', 'Driftwood'], base: 294 },
        { artist: 'Edge of Town Trio', album: 'Lanterns', year: 2022, genre: 'Jazz', tracks: ['Blue Hour', 'Lanterns', 'Last Train', 'Cobblestones'], base: 196 },
        { artist: 'The Garden Gnomes', album: 'Blooming Days', year: 2017, genre: 'Pop', tracks: ['Tulip Field', 'Bumblebee Waltz', 'Over the Fence'], base: 349 },
        { artist: 'Pebble & Sand', album: 'Gentle Waves', year: 2016, genre: 'Folk', tracks: ['Dune Grass', 'Beacon', 'Far Away', 'Home Harbor'], base: 277 },
        { artist: 'Northern Lights Ensemble', album: 'Fjord Songs', year: 2020, genre: 'Ambient', tracks: ['Fjord', 'Mist', 'Homecoming'], base: 247 },
      ],
      playlists: ['Favorite Songs', 'Bedtime'],
    },
    books: {
      dir: 'Books',
      defs: [
        { file: 'The Journey to the Lighthouse.epub', kind: 'sea', title: 'The Journey to the Lighthouse', author: 'Martha Pebbleton', series: 'Coastal Tales', idx: 1 },
        { file: 'Storm over the Bay.epub', kind: 'sunset', title: 'Storm over the Bay', author: 'Martha Pebbleton', series: 'Coastal Tales', idx: 2 },
        { file: 'The Little Gardener.epub', kind: 'garden', title: 'The Little Gardener', author: 'Theo Greenwood', series: '', idx: 1 },
        { file: 'The Museum of Forgotten Things.epub', kind: 'night', title: 'The Museum of Forgotten Things', author: 'Ida Starling', series: '', idx: 1 },
      ],
      chapters: ['Chapter One', 'Chapter Two', 'Chapter Three', 'Chapter Four'],
      sentences: [
        'The wind came in from the sea and carried the smell of salt and seaweed over the dunes.',
        'On the way to the harbor she counted the gulls sitting on the posts and lost count every time.',
        'Nobody knew exactly when the old lighthouse had last been lit, but everyone told stories about it.',
        'The shop on the corner sold bread, stamps and news, and most of it was fresh.',
        'She took the map out of her pocket, unfolded it and ran her finger along the coastline.',
        'As the sun sank lower, the water turned golden first, then pink and finally deep blue.',
        'Her grandfather had always said that you did not have to understand the sea to love it.',
        'The next morning fog lay over the mudflats, and the world was so quiet it seemed to hold its breath.',
        'The ferryman touched two fingers to his cap and did not say a word the whole way across.',
        'Behind the dike the meadows began, full of sheep that were interested in nothing at all.',
        'The kitchen smelled of tea with rock sugar, and a bunch of sea lavender was drying on the windowsill.',
        'Every evening she wrote three lines in her notebook, even on days when nothing had happened.',
        'The key to the lighthouse hung on a red ribbon behind the harbor master\'s door.',
        'Up on the gallery the wind whistled so loudly that she could hardly hear her own thoughts.',
        'From up here the islands looked like dark pearls on a gray string.',
        'It was the day she decided to stop counting the summer and start living it.',
        'The baker claimed he could smell in the air whether a thunderstorm would come in the evening.',
        'On the way back she collected flat stones that were good for skipping across the water.',
        'The bell of the little church struck six, and somewhere a dog barked in reply.',
        'Sometimes a light in the distance is all it takes to know you will find your way home.',
      ],
      pdf: { file: 'Garden Handbook.pdf', sender: 'Maplewood Garden Club', address: '2 Allotment Road, Maplewood 12345', title: 'Garden handbook for beginners' },
    },
    bookmarks: [
      { folder: 'News', items: [
        [1, 'https://news.example.org/', 'Maplewood News', 'local,news', 'What is happening in town.', '0xd62828'],
        [2, 'https://weather.example.com/maplewood', 'Weather Maplewood', 'weather', 'Forecast for the next few days.', '0x0077b6'],
      ] },
      { folder: 'Recipes', items: [
        [3, 'https://recipes.example.org/pancakes', 'Grandma\'s Pancakes', 'cooking,sweet', 'Quick and easy.', '0xf77f00'],
        [4, 'https://recipes.example.org/soup', 'Pumpkin Soup', 'cooking,autumn', 'With ginger and coconut milk.', '0xe85d04'],
        [5, 'https://baking.example.net/bread', 'Bread Baking for Beginners', 'baking', 'Sourdough step by step.', '0x9c6644'],
      ] },
      { folder: 'Tech', sub: { folder: 'Home Network', items: [
        [6, 'https://router.example.com/manual', 'Router Manual', 'tech,network', 'The router\'s handbook.', '0x2d6a4f'],
      ] }, items: [
        [7, 'https://example.org/', 'Example Domain', 'tech', 'Example page for documentation.', '0x4361ee'],
        [8, 'https://printer.example.net/drivers', 'Printer Drivers', 'tech', 'Drivers and firmware.', '0x6c757d'],
      ] },
      { folder: 'Travel', items: [
        [9, 'https://rail.example.org/', 'Train Times', 'travel', 'Timetables and tickets.', '0xc1121f'],
        [10, 'https://camping.example.com/coast', 'Campsites on the Coast', 'travel,summer', 'Sites with a sea view.', '0x00b4d8'],
        [11, 'https://museum.example.net/', 'Museum of Forgotten Things', 'travel,culture', 'Opening hours and exhibitions.', '0x7b2cbf'],
      ] },
      { items: [[12, 'https://library.example.org/', 'Town Library', 'reading,local', 'Renew your loans.', '0x606c38']] },
    ],
    watch: {
      app: { name: 'Notepad', repo: 'example/notepad', asset: 'Notepad' },
      viewer: { name: 'Image Viewer', repo: 'example/image-viewer' },
      page1: { name: 'Garden center deals', url: 'https://garden.example.com/deals', selector: '#deals', keyword: 'lawn mower' },
      page2: { name: 'Town library events', url: 'https://library.example.org/events' },
      downloads: 'Downloads',
    },
    backup: {
      repo: 'External drive', plan: 'Family daily', archive: 'family-{now}', dir: 'family',
      diff: { folder: 'Household', list: 'Shopping list.txt', old: 'Draft holiday plan.txt', newDir: 'Receipts 2026', newFiles: ['Bike receipt.txt', 'Heating invoice.txt', 'Washer warranty.txt'] },
    },
    vault: {
      group: 'Streaming',
      logins: [
        { title: 'Online banking', username: 'anna.example', password: 'K7#vQp9!mX2rLw4', urls: ['https://bank.example.org'], tags: ['Finance'], favorite: true, totp: { secret: 'JBSWY3DPEHPK3PXP', algorithm: 'SHA1', digits: 6, period: 30 }, fields: [{ name: 'Phone banking PIN', value: '4826', hidden: true }], history: [{ password: 'Old-Password-2024', changedAt: 0 }] },
        { title: 'Utility customer portal', username: 'anna@example.org', password: 'River-Lantern-Maple-42', urls: ['https://customers.utility.example.org'], tags: ['Household'], favorite: true, notes: 'Customer number 4711-0815' },
        { title: 'Insurance portal', username: 'anna.example', password: 'Tz8$pLm2!qWe', urls: ['https://portal.insurance.example.com'], tags: ['Finance'], totp: { secret: 'KRUGKIDROVUWG2ZA', algorithm: 'SHA1', digits: 6, period: 30 } },
        { title: 'Photo book shop', username: 'anna@example.org', password: 'Cloud-Bay-Mosaic-8', urls: ['https://photobook.example.com'], tags: ['Shopping'] },
        { title: 'Home router', username: 'admin', password: 'Rx4!nW9#kLz2', urls: ['http://192.0.2.1'], tags: ['Household'] },
        { title: 'Family mail account', username: 'family@example.org', password: 'Letter-Dove-Garden-15', urls: ['https://mail.example.org'], tags: ['Household'], totp: { secret: 'MFRGGZDFMZTWQ2LK', algorithm: 'SHA1', digits: 6, period: 30 } },
      ],
      note: { title: 'Guest Wi-Fi', notes: 'Network: Example-Guest\nPassword: Sun-Cloud-Rain-7', tags: ['Household'] },
      attachments: [{ name: 'Backup-codes-online-banking.txt', text: 'Backup codes (example)\n1111-2222\n3333-4444\n' }],
      groupLogins: [
        { title: 'Video service', username: 'family@example.org', password: 'Movie-Night-Popcorn-3', urls: ['https://video.example.com'], tags: [] },
        { title: 'Music service', username: 'family@example.org', password: 'Beat-Melody-Choir-9', urls: ['https://music.example.com'], tags: [] },
      ],
      fromBen: { title: 'Parcel locker', username: 'ben.example', password: 'Parcel-Box-Gate-21', urls: ['https://parcel.example.org'], tags: [], notes: 'Pickup code arrives by mail.' },
    },
    overview: {
      weather: { name: 'Maplewood', admin: 'Example State', country: 'United States', lat: 52.52, lon: 13.41 },
      notePath: 'Notes/Pinboard.md',
    },
    mail: {
      me: { display: 'Anna Example', account: 'Personal' },
      from: {
        neighbor: ['Megan Summers', 'megan.summers@example.org'],
        utility: ['Maplewood Utilities', 'service@utilities.example'],
        friend: ['Lucy Hart', 'lucy.hart@example.net'],
        school: ['Maplewood Elementary School', 'office@school.example'],
        garage: ['Jack Winters', 'jack.winters@example.com'],
        library: ['Town Library', 'info@library.example.org'],
        carpenter: ['Paul Spring', 'info@carpentry.example'],
        friend2: ['Tom Dale', 'tom.dale@example.org'],
        insurer: ['Example Insurance Inc.', 'service@insurance.example'],
        friend3: ['Noah Fields', 'noah.fields@example.com'],
        club: ['Maplewood Garden Club', 'board@gardenclub.example'],
        teacher: ['Emma Wood', 'e.wood@school.example'],
      },
      where: '3 Maple Lane, garden behind the house',
      folders: { family: ['Family', 'Family'], club: ['Club', 'Club'] },
    },
  }
}
