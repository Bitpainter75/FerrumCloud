// Hilfe: das Handbuch steckt im Programm und liegt unter /help/<sprache>/. Reine Funktionen ohne
// Oberfläche, damit sie sich prüfen lassen.
import { activeNav, railActive } from './appnav.js'

// Sprachen, in denen es das Handbuch gibt; alle anderen bekommen das englische.
export const helpLanguages = ['de', 'en']

// Kapitel je Eintrag der Symbolleiste (railActive). Seiten ohne eigenes Kapitel öffnen die
// Startseite des Handbuchs.
const chapters = {
  overview: '02-overview.html',
  files: '03-files.html',
  docs: '04-documents.html',
  wiki: '05-wiki.html',
  mail: '06-mail.html',
  contacts: '07-contacts-calendar.html',
  calendar: '07-contacts-calendar.html',
  music: '08-music.html',
  books: '09-books.html',
  bookmarks: '10-bookmarks-watch.html',
  watch: '10-bookmarks-watch.html',
  admin: '12-administration.html',
}

// helpChapter nennt die Seite des Handbuchs zu einem Eintrag der Symbolleiste ('' heißt Startseite).
export function helpChapter(railId) {
  return chapters[railId] || ''
}

// helpLang wählt die Sprache des Handbuchs zur Sprache der Oberfläche.
export function helpLang(lang) {
  const l = String(lang || '').toLowerCase().split('-')[0]
  return helpLanguages.includes(l) ? l : 'en'
}

// helpUrl ist die Adresse einer Seite des Handbuchs in der Sprache lang.
export function helpUrl(lang, page = '') {
  return `/help/${helpLang(lang)}/${page}`
}

// helpUrlForRoute: die Hilfe zur gerade offenen Seite (Route aus parseRoute).
// Die Seite Bereiche liegt in der Ablage, beschrieben ist sie bei der Verwaltung.
export function helpUrlForRoute(lang, route) {
  if (route?.view === 'module' && route.id === 'files' && (route.rest || '').split('?')[0] === 'areas') return helpUrl(lang, chapters.admin)
  return helpUrl(lang, helpChapter(railActive(activeNav(route))))
}

// isHelpKey: F1 ohne Umschalt, STRG, Alt oder Befehlstaste öffnet die Hilfe.
export function isHelpKey(e) {
  return !!e && e.key === 'F1' && !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey
}
