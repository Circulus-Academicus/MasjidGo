/**
 * Normalizes a file path or URL to a clean relative path compliant with backend security rules:
 * 1. Removes protocol and domain (e.g. http://localhost:8080/uploads/file.jpg -> uploads/file.jpg)
 * 2. Removes leading slashes (e.g. /uploads/file.jpg -> uploads/file.jpg)
 * 3. Removes any parent directory segments '..' and '.'
 * 4. Ensures no URI scheme prefix (e.g. data:, blob:, file:, http:, https:)
 */
export function normalizeRelativeFilePath(
  pathOrUrl?: string | null,
  fallbackFileName?: string
): string {
  if (!pathOrUrl || typeof pathOrUrl !== 'string') {
    if (fallbackFileName) {
      const cleanName = fallbackFileName.replace(/[^a-zA-Z0-9._-]/g, '_')
      return `uploads/kyc/${cleanName}`
    }
    return ''
  }

  let str = pathOrUrl.trim()

  // Handle data: or blob: URLs
  if (str.startsWith('data:') || str.startsWith('blob:')) {
    if (fallbackFileName) {
      const cleanName = fallbackFileName.replace(/[^a-zA-Z0-9._-]/g, '_')
      return `uploads/kyc/${cleanName}`
    }
    return `uploads/kyc/sk-takmir-${Date.now()}.pdf`
  }

  // 1. Remove protocol and domain/host (URL parsing)
  try {
    if (/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//.test(str)) {
      const parsed = new URL(str)
      str = parsed.pathname
    } else {
      // In case of non-standard protocol or missing scheme slash
      str = str.replace(/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\/[^/]+/, '')
      str = str.replace(/^[a-zA-Z][a-zA-Z0-9+.-]*:/, '')
    }
  } catch {
    str = str.replace(/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\/[^/]+/, '')
    str = str.replace(/^[a-zA-Z][a-zA-Z0-9+.-]*:/, '')
  }

  // 2. Remove all segments of '..' or '.'
  str = str
    .split('/')
    .filter((seg) => seg !== '..' && seg !== '.' && seg !== '')
    .join('/')

  // 3. Remove leading and trailing slashes
  str = str.replace(/^\/+/, '').replace(/\/+$/, '')

  // 4. Collapse any remaining consecutive slashes
  str = str.replace(/\/+/g, '/')

  // If path becomes empty after cleanup, fallback to safe default
  if (!str && fallbackFileName) {
    const cleanName = fallbackFileName.replace(/[^a-zA-Z0-9._-]/g, '_')
    return `uploads/kyc/${cleanName}`
  }

  return str
}

/**
 * Extracts a neat file name for UI display in summaries and badges.
 */
export function getCleanFileName(pathOrUrl?: string | null, fallbackName?: string): string {
  if (fallbackName && !fallbackName.startsWith('data:') && !fallbackName.startsWith('blob:')) {
    return fallbackName.split('/').pop() || fallbackName
  }
  if (!pathOrUrl) return '-'
  if (pathOrUrl.startsWith('data:') || pathOrUrl.startsWith('blob:')) {
    return fallbackName || 'Dokumen SK Takmir'
  }
  const cleanPath = normalizeRelativeFilePath(pathOrUrl)
  const segments = cleanPath.split('/')
  return segments[segments.length - 1] || cleanPath || '-'
}
