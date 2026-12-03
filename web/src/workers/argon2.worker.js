// Argon2 für KeePass-Dateien (lib/kdbx.js) als WebAssembly über hash-wasm. Läuft als eigener
// Worker, weil nur diese Datei vom Server eine Inhaltsrichtlinie mit 'wasm-unsafe-eval' bekommt
// (Namensmuster assets/argon2-worker-*.js, internal/server); die App selbst darf kein WebAssembly.
// Nachricht hinein: {id, password, salt, memory (KiB), iterations, length, parallelism, type}
// (type 0 Argon2d, 2 Argon2id); heraus: {id, hash} oder {id, error}. Nie etwas protokollieren.
import { argon2d, argon2id } from 'hash-wasm'

self.onmessage = async (ev) => {
  const { id, password, salt, memory, iterations, length, parallelism, type } = ev.data || {}
  try {
    const fn = type === 2 ? argon2id : argon2d
    const hash = await fn({ password, salt, memorySize: memory, iterations, parallelism, hashLength: length, outputType: 'binary' })
    password.fill(0)
    self.postMessage({ id, hash }, [hash.buffer])
  } catch (err) {
    const blocked = err instanceof WebAssembly.CompileError || /WebAssembly|wasm|Content.Security/i.test(String(err?.message))
    self.postMessage({ id, error: blocked ? 'kdbx_wasm_blocked' : 'kdbx_argon2_failed' })
  }
}
