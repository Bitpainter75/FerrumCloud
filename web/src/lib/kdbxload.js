// Lädt die KeePass-Unterstützung (lib/kdbx.js mit kdbxweb) erst bei Bedarf und schließt Argon2
// an einen eigenen Worker an (src/workers/argon2.worker.js). Je Berechnung ein Worker, der danach
// beendet wird: so bleibt kein Speicher von 64 MiB und mehr liegen.

function fail(code) {
  return Object.assign(new Error(code), { code })
}

function workerArgon2(args) {
  return new Promise((resolve, reject) => {
    let w
    try {
      w = new Worker(new URL('../workers/argon2.worker.js', import.meta.url), { type: 'module', name: 'argon2' })
    } catch {
      reject(fail('kdbx_worker_failed'))
      return
    }
    const done = (fn, v) => {
      w.terminate()
      fn(v)
    }
    w.onmessage = (ev) => {
      if (ev.data?.hash) done(resolve, ev.data.hash)
      else done(reject, fail(ev.data?.error || 'kdbx_argon2_failed'))
    }
    w.onerror = (ev) => {
      ev.preventDefault?.()
      done(reject, fail('kdbx_worker_failed'))
    }
    const password = args.password.slice()
    w.postMessage({ id: 1, ...args, password }, [password.buffer])
  })
}

let loaded = null

// kdbxModule liefert lib/kdbx.js mit angeschlossenem Argon2.
export function kdbxModule() {
  loaded ||= import('./kdbx.js')
    .then((m) => {
      m.useArgon2(workerArgon2)
      return m
    })
    .catch((err) => {
      loaded = null
      throw err
    })
  return loaded
}
