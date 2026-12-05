import { ref, onMounted, onUnmounted } from 'vue'

export function usePwaInstall() {
  const canPromptInstall = ref(typeof window !== 'undefined' && !!window.__deferredPwaPrompt)
  const isStandalone = ref(
    typeof window !== 'undefined' &&
    (window.matchMedia?.('(display-mode: standalone)')?.matches || window.navigator?.standalone === true)
  )
  const isIos = ref(
    typeof navigator !== 'undefined' &&
    /iphone|ipad|ipod/i.test(navigator.userAgent || '')
  )
  const showInstallGuide = ref(false)

  function onPromptAvailable() {
    canPromptInstall.value = !!window.__deferredPwaPrompt
  }

  function onAppInstalled() {
    window.__deferredPwaPrompt = null
    canPromptInstall.value = false
    isStandalone.value = true
    showInstallGuide.value = false
  }

  async function installPwa() {
    const promptEvent = typeof window !== 'undefined' ? window.__deferredPwaPrompt : null
    if (promptEvent) {
      promptEvent.prompt()
      const choice = await promptEvent.userChoice.catch(() => null)
      if (choice?.outcome === 'accepted') {
        window.__deferredPwaPrompt = null
        canPromptInstall.value = false
        return 'installed'
      }
      return 'dismissed'
    }
    showInstallGuide.value = !showInstallGuide.value
    return 'guide'
  }

  onMounted(() => {
    window.addEventListener('pwa-install-available', onPromptAvailable)
    window.addEventListener('appinstalled', onAppInstalled)
  })

  onUnmounted(() => {
    window.removeEventListener('pwa-install-available', onPromptAvailable)
    window.removeEventListener('appinstalled', onAppInstalled)
  })

  return {
    canPromptInstall,
    isStandalone,
    isIos,
    showInstallGuide,
    installPwa,
  }
}
