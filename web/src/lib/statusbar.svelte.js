// Inhalt der Statusleiste am unteren Rand (nur in der Gestaltung "Werkbank"). Den gemeinsamen
// Teil (Verbindung, neue Eingänge, ungelesene Mails, Version) füllt der Rahmen selbst; der linke
// Teil gehört der Seite: sie setzt ihn beim Laden und Ändern über setPageStatus und leert ihn beim
// Verlassen (setPageStatus([]) in onDestroy).
//
// Eintrag: { text: 'Angezeigter Text', tone: '' | 'accent' | 'ok' | 'warn' | 'danger', title?: 'Tooltip' }
export const statusbar = $state({ page: [] })

export function setPageStatus(items) {
  statusbar.page = Array.isArray(items) ? items.filter((i) => i && i.text) : []
}
