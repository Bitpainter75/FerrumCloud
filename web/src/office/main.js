// Einstieg des Office-Editors (/office/edit). Eigene Seite: Rahmen mit Leiste, Speichern und
// Versionen; der Editor selbst läuft abgeschottet in einem iframe (EoEngine.svelte).
import { mount } from 'svelte'
import '../lib/fonts.css'
import '../lib/theme.css'
import { applyAppearance, storedAppearance } from '../lib/theme.js'
import OfficeApp from './OfficeApp.svelte'

applyAppearance(storedAppearance())

mount(OfficeApp, { target: document.getElementById('office') })
