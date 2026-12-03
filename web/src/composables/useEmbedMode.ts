const APP_UA_PATTERN = /\bPersonalPortalApp\b/

export function isAppEmbed(): boolean {
  if (typeof document !== 'undefined' && document.documentElement.dataset.embed === 'app') {
    return true
  }
  if (typeof navigator !== 'undefined' && APP_UA_PATTERN.test(navigator.userAgent)) {
    return true
  }
  return false
}

export function initEmbedMode(): boolean {
  const embedded = isAppEmbed()
  if (embedded && typeof document !== 'undefined') {
    document.documentElement.dataset.embed = 'app'
  }
  return embedded
}
