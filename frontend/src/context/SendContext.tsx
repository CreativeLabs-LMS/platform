import { useEffect } from 'react'
import { useAuth } from './AuthContext'

export function SendProvider({ children }: { children: React.ReactNode }) {
  const { user } = useAuth()
  const flags = (user?.send_flags ?? {}) as Record<string, boolean>

  useEffect(() => {
    document.body.classList.toggle('dyslexia', !!flags.dyslexia)
    document.body.classList.toggle('high-contrast', !!flags.high_contrast)
    document.body.classList.toggle('large-targets', !!flags.large_targets)
    return () => {
      document.body.classList.remove('dyslexia', 'high-contrast', 'large-targets')
    }
  }, [flags.dyslexia, flags.high_contrast, flags.large_targets])

  return <>{children}</>
}

export function speakText(text: string, enabled?: boolean) {
  if (!enabled || !('speechSynthesis' in window)) return
  window.speechSynthesis.cancel()
  const u = new SpeechSynthesisUtterance(text)
  u.lang = 'en-GB'
  window.speechSynthesis.speak(u)
}
