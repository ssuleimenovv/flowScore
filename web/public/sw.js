// The service worker shows the push notifications, also with the site closed.
// It keeps no pages: the site always comes from the network.

self.addEventListener('install', () => self.skipWaiting())
// Without this a tap could not steer a tab opened before the worker was there
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  // A browser takes the permission back from a site whose push shows nothing,
  // so even a message that cannot be read is shown
  let message = {}
  try {
    message = event.data.json()
  } catch {
    // the defaults below
  }
  event.waitUntil(
    self.registration.showNotification(message.title || 'FlowScore', {
      body: message.body || 'Есть новости о твоих командах',
      tag: message.tag,
      icon: '/icons/icon-192.png',
      badge: '/icons/badge-96.png',
      data: { url: message.url || '/notifications' },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  event.waitUntil(open(new URL(event.notification.data.url, self.location.origin).href))
})

// A tab of the site that is open already is used again
async function open(url) {
  const [tab] = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
  if (!tab) return self.clients.openWindow(url)
  try {
    await tab.focus()
    if (tab.url !== url) await tab.navigate(url)
  } catch {
    await self.clients.openWindow(url)
  }
}
