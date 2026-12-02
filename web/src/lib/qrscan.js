// QR-Codes lesen (für TOTP im Passwort-Tresor): aus einem Bild (Datei, Einfügen, Ziehen) oder
// aus einem Bild der Kamera. Mit BarcodeDetector, wo der Browser ihn hat, sonst mit jsQR
// (Apache-2.0, erst bei Bedarf geladen). Alles bleibt im Browser.

let detector = null

async function nativeDetector() {
	if (detector !== null) return detector
	detector = false
	try {
		if (typeof globalThis.BarcodeDetector === 'function') {
			const formats = await globalThis.BarcodeDetector.getSupportedFormats?.()
			if (!formats || formats.includes('qr_code')) detector = new globalThis.BarcodeDetector({ formats: ['qr_code'] })
		}
	} catch {
		detector = false
	}
	return detector
}

let jsqr = null
async function loadJsQR() {
	if (!jsqr) jsqr = (await import('jsqr')).default
	return jsqr
}

// decodeCanvas liest einen QR-Code aus einer Leinwand (oder null).
export async function decodeCanvas(canvas) {
	const det = await nativeDetector()
	if (det) {
		try {
			const found = await det.detect(canvas)
			if (found?.length) return found[0].rawValue
		} catch {
			// weiter mit jsQR
		}
	}
	const ctx = canvas.getContext('2d', { willReadFrequently: true })
	const img = ctx.getImageData(0, 0, canvas.width, canvas.height)
	const fn = await loadJsQR()
	const res = fn(img.data, img.width, img.height, { inversionAttempts: 'attemptBoth' })
	return res?.data || null
}

// decodeImage liest einen QR-Code aus einer Bilddatei oder einem Blob (Bildschirmfoto).
export async function decodeImage(blob) {
	const bmp = await createImageBitmap(blob)
	// Große Bildschirmfotos verkleinern, jsQR wird sonst langsam.
	const scale = Math.min(1, 1600 / Math.max(bmp.width, bmp.height))
	const canvas = document.createElement('canvas')
	canvas.width = Math.max(1, Math.round(bmp.width * scale))
	canvas.height = Math.max(1, Math.round(bmp.height * scale))
	canvas.getContext('2d').drawImage(bmp, 0, 0, canvas.width, canvas.height)
	bmp.close?.()
	return decodeCanvas(canvas)
}

// cameraAvailable: die Kamera geht nur in einem sicheren Kontext mit getUserMedia.
export function cameraAvailable() {
	return typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getUserMedia && globalThis.isSecureContext !== false
}

// imageFromClipboardEvent holt ein eingefügtes Bild aus einem paste-Ereignis (oder null).
export function imageFromTransfer(dt) {
	for (const item of dt?.items || []) {
		if (item.kind === 'file' && item.type.startsWith('image/')) return item.getAsFile()
	}
	for (const f of dt?.files || []) if (f.type.startsWith('image/')) return f
	return null
}
