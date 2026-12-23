let context: AudioContext | undefined

/** A browser plays no sound until the person has used the page; the first click or key unlocks it. */
const unlock = (): void => {
  context ??= new AudioContext()
  void context.resume()
}
if (typeof window !== 'undefined' && 'AudioContext' in window) {
  for (const type of ['pointerdown', 'keydown'])
    window.addEventListener(type, unlock, { once: true, passive: true })
}

/** A short two-note ping, made on the spot so there is no sound file to load. */
export const ping = (): void => {
  if (context?.state !== 'running') return // locked, or not supported: stay quiet
  const now = context.currentTime
  for (const [i, hz] of [880, 1318.5].entries()) {
    const osc = context.createOscillator()
    const gain = context.createGain()
    const at = now + i * 0.11
    osc.type = 'sine'
    osc.frequency.value = hz
    gain.gain.setValueAtTime(0.0001, at)
    gain.gain.exponentialRampToValueAtTime(0.18, at + 0.02)
    gain.gain.exponentialRampToValueAtTime(0.0001, at + 0.35)
    osc.connect(gain).connect(context.destination)
    osc.start(at)
    osc.stop(at + 0.4)
  }
}
