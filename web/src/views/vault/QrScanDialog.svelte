<script>
  // QR-Code mit der Kamera lesen (vor allem auf dem Handy). Braucht einen sicheren Kontext; das
  // Bild verlässt den Browser nie. Liefert den Text des ersten erkannten Codes.
  import { onMount } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import { t } from '../../lib/i18n.js'
  import { decodeCanvas } from '../../lib/qrscan.js'

  let { onresult, onclose } = $props()

  let video = $state(null)
  let error = $state('')
  let stream = null
  let stopped = false

  onMount(() => {
    start()
    return stop
  })

  async function start() {
    try {
      stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' }, audio: false })
      if (stopped) return stop()
      video.srcObject = stream
      await video.play()
      scan()
    } catch {
      error = t('vault.cameraFailed')
    }
  }

  function stop() {
    stopped = true
    for (const tr of stream?.getTracks() || []) tr.stop()
    stream = null
  }

  async function scan() {
    const canvas = document.createElement('canvas')
    while (!stopped) {
      await new Promise((r) => setTimeout(r, 250))
      if (stopped || !video || !video.videoWidth) continue
      const scale = Math.min(1, 800 / Math.max(video.videoWidth, video.videoHeight))
      canvas.width = Math.round(video.videoWidth * scale)
      canvas.height = Math.round(video.videoHeight * scale)
      canvas.getContext('2d', { willReadFrequently: true }).drawImage(video, 0, 0, canvas.width, canvas.height)
      let text = null
      try {
        text = await decodeCanvas(canvas)
      } catch {
        text = null
      }
      if (text && !stopped) {
        stop()
        onresult?.(text)
        return
      }
    }
  }

  function close() {
    stop()
    onclose?.()
  }
</script>

<Dialog title={t('vault.scanTitle')} onclose={close}>
  {#if error}
    <p class="error">{error}</p>
  {:else}
    <!-- svelte-ignore a11y_media_has_caption -->
    <video bind:this={video} playsinline muted></video>
    <p class="dim">{t('vault.scanHint')}</p>
  {/if}
  {#snippet actions()}
    <button onclick={close}>{t('vault.cancel')}</button>
  {/snippet}
</Dialog>

<style>
  video {
    display: block;
    width: 100%;
    max-height: 60vh;
    border-radius: var(--radius);
    background: #000;
    object-fit: cover;
  }
</style>
