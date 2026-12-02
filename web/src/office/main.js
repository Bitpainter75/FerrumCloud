// Einstieg des Office-Editors (/office/edit). Eigene Seite, weil nur sie WebAssembly laden darf
// (Inhaltsrichtlinie mit 'wasm-unsafe-eval', siehe internal/server/server.go); die App selbst
// bleibt ohne.
import { mount } from 'svelte'
import '../lib/fonts.css'
import '../lib/theme.css'
import { applyAppearance, storedAppearance } from '../lib/theme.js'
import OfficeApp from './OfficeApp.svelte'

applyAppearance(storedAppearance())

mount(OfficeApp, { target: document.getElementById('office') })
