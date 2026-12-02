export function safeRedirect(path: string | undefined) {
  if (
    path &&
    path.startsWith('/') &&
    !path.startsWith('//') &&
    !path.startsWith('/\\')
  ) {
    return path
  }
  return '/'
}
