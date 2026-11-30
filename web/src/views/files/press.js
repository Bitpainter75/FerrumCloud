// Langes Drücken auf dem Handy als Ersatz für den Rechtsklick. Als Svelte-Aktion:
//   <div use:longpress={() => ...}>
// Bewegt sich der Finger, gilt es als Wischen und nicht als Drücken.
export function longpress(node, callback) {
  let timer = null
  let startX = 0
  let startY = 0
  let fired = false

  function start(e) {
    if (e.touches.length !== 1) return
    fired = false
    startX = e.touches[0].clientX
    startY = e.touches[0].clientY
    timer = setTimeout(() => {
      fired = true
      if (navigator.vibrate) navigator.vibrate(10)
      callback(e)
    }, 500)
  }

  function move(e) {
    if (!timer) return
    const t = e.touches[0]
    if (Math.abs(t.clientX - startX) > 10 || Math.abs(t.clientY - startY) > 10) cancel()
  }

  function cancel() {
    clearTimeout(timer)
    timer = null
  }

  // Nach einem langen Drücken darf der folgende Klick nicht auch noch öffnen.
  function click(e) {
    if (fired) {
      e.preventDefault()
      e.stopPropagation()
      fired = false
    }
  }

  node.addEventListener('touchstart', start, { passive: true })
  node.addEventListener('touchmove', move, { passive: true })
  node.addEventListener('touchend', cancel)
  node.addEventListener('touchcancel', cancel)
  node.addEventListener('click', click, true)

  return {
    update(cb) {
      callback = cb
    },
    destroy() {
      cancel()
      node.removeEventListener('touchstart', start)
      node.removeEventListener('touchmove', move)
      node.removeEventListener('touchend', cancel)
      node.removeEventListener('touchcancel', cancel)
      node.removeEventListener('click', click, true)
    },
  }
}

// Grobe Zeiger (Finger) öffnen mit einem Tipp; Maus wählt mit einem Klick und öffnet mit zweien.
export function coarsePointer() {
  return typeof matchMedia !== 'undefined' && matchMedia('(pointer: coarse)').matches
}
