'use strict';
function allowedNavigation(value, origin) {
  try {
    const url = new URL(value);
    return url.origin === origin && !url.username && !url.password;
  } catch { return false; }
}
function allowedPermission(permission, url, origin, isMainFrame) {
  return isMainFrame === true && allowedNavigation(url, origin) &&
    ['clipboard-read', 'clipboard-sanitized-write'].includes(permission);
}
module.exports = { allowedNavigation, allowedPermission };
