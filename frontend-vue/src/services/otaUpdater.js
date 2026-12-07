import { CapacitorUpdater } from '@capgo/capacitor-updater'
import { isNativeApp } from './nativeNotifications.js'

const OTA_MANIFEST_URL = 'https://www.gofund.com.br/ota/version.json'
const STORAGE_VERSION_KEY = 'gf_ota_applied_version'

let notifiedReady = false

export async function initOtaUpdater() {
  if (!isNativeApp()) return
  if (!notifiedReady) {
    notifiedReady = true
    try {
      await CapacitorUpdater.notifyAppReady()
    } catch {
      // Ignore outside native runtime
    }
  }
  // Check silently shortly after boot so startup stays instant
  setTimeout(() => {
    checkAndApplyOtaUpdate({ silent: true })
  }, 4500)
}

export function getInstalledOtaVersion() {
  try {
    return localStorage.getItem(STORAGE_VERSION_KEY) || 'embutida'
  } catch {
    return 'embutida'
  }
}

export async function checkAndApplyOtaUpdate({ silent = false } = {}) {
  if (!isNativeApp()) {
    return { status: 'web', message: 'Atualização OTA ativa somente no aplicativo instalado.' }
  }
  try {
    const res = await fetch(`${OTA_MANIFEST_URL}?t=${Date.now()}`, { cache: 'no-store' })
    if (!res.ok) {
      return { status: 'error', message: `Não foi possível consultar atualização (HTTP ${res.status}).` }
    }
    const manifest = await res.json()
    const remoteVersion = String(manifest?.version || '').trim()
    const remoteUrl = String(manifest?.url || '').trim()
    if (!remoteVersion || !remoteUrl) {
      return { status: 'up_to_date', message: 'Nenhuma atualização disponível.' }
    }

    const currentSaved = getInstalledOtaVersion()
    if (currentSaved === remoteVersion) {
      return { status: 'up_to_date', version: remoteVersion, message: `Você já está na versão mais recente (${remoteVersion}).` }
    }

    const bundle = await CapacitorUpdater.download({
      url: remoteUrl,
      version: remoteVersion,
    })

    if (bundle?.id) {
      localStorage.setItem(STORAGE_VERSION_KEY, remoteVersion)
      if (!silent) {
        await CapacitorUpdater.set(bundle)
      } else {
        // Apply immediately on next background/launch without interrupting active form
        await CapacitorUpdater.set(bundle)
      }
      return { status: 'updated', version: remoteVersion, message: `Atualização ${remoteVersion} aplicada com sucesso.` }
    }
    return { status: 'up_to_date', version: currentSaved, message: 'Aplicativo já atualizado.' }
  } catch (err) {
    return { status: 'error', message: err?.message || 'Falha ao verificar atualização OTA.' }
  }
}
