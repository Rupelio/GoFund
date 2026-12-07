import { Capacitor, registerPlugin } from '@capacitor/core'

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

export async function syncNativeNotificationConfig({ token, enabledPackages, captureEnabled = true } = {}) {
  if (!isNativeAndroid()) return false
  try {
    const apiBase = (import.meta.env.VITE_API_URL || 'https://gestao-api.fly.dev').replace(/\/+$/, '')
    await BankNotificationBridge.configure({
      token: String(token || ''),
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
      apiBase: 'https://gestao-api.fly.dev',
      enabledPackages: [],
      captureEnabled: false,
    })
    return true
  } catch {
    return false
  }
}
