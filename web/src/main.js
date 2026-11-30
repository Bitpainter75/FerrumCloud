import { mount } from 'svelte'
import './lib/fonts.css'
import './lib/theme.css'
import './lib/markdown.css'
import { applyAppearance, storedAppearance } from './lib/theme.js'
import { registerServiceWorker } from './lib/push.js'
import App from './App.svelte'

// Thema vor dem ersten Zeichnen setzen, sonst blitzt kurz das falsche auf.
applyAppearance(storedAppearance())

mount(App, { target: document.getElementById('app') })

// Service Worker für Web-Push und "Offline lesen" (siehe public/sw.js); über http im Heimnetz
// tut das nichts.
registerServiceWorker()
