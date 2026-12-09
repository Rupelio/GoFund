import { Capacitor, registerPlugin } from '@capacitor/core'
import { LocalNotifications } from '@capacitor/local-notifications'

const BankNotificationBridge = registerPlugin('BankNotificationBridge')

export function isNativeAndroid() {
  try {
    return Capacitor.isNativePlatform() && Capacitor.getPlatform() === 'android'
  } catch {
    return false
  }
}

export function isNativeApp() {
  try {
    return Capacitor.isNativePlatform()
  } catch {
    return false
  }
}

export async function checkNotificationAccess() {
  if (!isNativeAndroid()) return { granted: false, supported: false }
  try {
    const res = await BankNotificationBridge.isPermissionGranted()
    return { granted: Boolean(res?.granted), supported: true }
  } catch {
    return { granted: false, supported: false }
  }
}

export async function openNotificationAccessSettings() {
  if (!isNativeAndroid()) return false
  try {
    await BankNotificationBridge.openNotificationListenerSettings()
    return true
  } catch {
    return false
  }
}

export async function requestPostNotificationsPermission() {
  if (!isNativeAndroid()) return false
  try {
    const status = await LocalNotifications.checkPermissions()
    if (status?.display !== 'granted') {
      const req = await LocalNotifications.requestPermissions()
      return req?.display === 'granted'
    }
    return true
  } catch {
    return false
  }
}

export async function rebindNativeNotificationListener() {
  if (!isNativeAndroid()) return false
  try {
    await BankNotificationBridge.requestRebind()
    return true
  } catch {
    return false
  }
}

export async function getNativeNotificationDiagnostics() {
  if (!isNativeAndroid()) return null
  try {
    return await BankNotificationBridge.getDiagnostics()
  } catch {
    return null
  }
}

export async function scanActiveNativeNotifications() {
  if (!isNativeAndroid()) return { connected: false, scanned: 0 }
  try {
    const res = await BankNotificationBridge.scanActiveNotifications()
    return {
      connected: Boolean(res?.connected),
      scanned: Number(res?.scanned || 0),
      pendingQueue: Number(res?.pendingQueue || 0),
    }
  } catch {
    return { connected: false, scanned: 0, pendingQueue: 0 }
  }
}

export async function flushPendingNativeNotifications() {
  if (!isNativeAndroid()) return { ok: false, pendingBefore: 0 }
  try {
    const res = await BankNotificationBridge.flushPendingQueue()
    return { ok: Boolean(res?.ok), pendingBefore: Number(res?.pendingBefore || 0) }
  } catch {
    return { ok: false, pendingBefore: 0 }
  }
}

export async function syncNativeNotificationConfig({ token, inboxToken, enabledPackages, captureEnabled = true } = {}) {
  if (!isNativeAndroid()) return false
  try {
    const apiBase = (import.meta.env.VITE_API_URL || 'https://gestao-api.fly.dev').replace(/\/+$/, '')
    await BankNotificationBridge.configure({
      token: String(token || ''),
      inboxToken: String(inboxToken || ''),
      apiBase,
      enabledPackages: Array.isArray(enabledPackages) ? enabledPackages : [],
      captureEnabled: Boolean(captureEnabled),
    })
    return true
  } catch {
    return false
  }
}

export async function clearNativeNotificationConfig() {
  if (!isNativeAndroid()) return false
  try {
    await BankNotificationBridge.configure({
      token: '',
      inboxToken: '',
      apiBase: 'https://gestao-api.fly.dev',
      enabledPackages: [],
      captureEnabled: false,
    })
    return true
  } catch {
    return false
  }
}
