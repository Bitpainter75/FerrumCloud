// Einstieg des Leselayouts für veröffentlichte Seiten (/p/<slug>). Bewusst ohne die App: wer eine
// Seite liest, lädt nur das, was zum Lesen nötig ist.
import { mount } from 'svelte'
import '../lib/theme.css'
import '../lib/markdown.css'
import Site from './Site.svelte'

mount(Site, { target: document.getElementById('site') })
