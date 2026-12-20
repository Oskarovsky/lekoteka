package web

import "net/http"

func (s *Server) manifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+json")
	_, _ = w.Write([]byte(`{
  "name": "Lekoteka — leki rodziny",
  "short_name": "Lekoteka",
  "start_url": "/",
  "scope": "/",
  "display": "standalone",
  "background_color": "#f4f6f8",
  "theme_color": "#2f7d73",
  "icons": [
    { "src": "/static/icons/icon.svg", "sizes": "any", "type": "image/svg+xml", "purpose": "any" }
  ]
}`))
}

// serviceWorker: rejestracja push + pokazanie powiadomienia + klik → otwarcie apki.
func (s *Server) serviceWorker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(`
self.addEventListener('install', e => self.skipWaiting());
self.addEventListener('activate', e => e.waitUntil(self.clients.claim()));
self.addEventListener('push', function(e){
  var d = {};
  try { d = e.data.json(); } catch(_) {}
  e.waitUntil(self.registration.showNotification(d.title || 'Lekoteka', {
    body: d.body || '',
    tag: d.tag || 'lekoteka',
    renotify: true,
    requireInteraction: true,
    data: { url: d.url || '/' }
  }));
});
self.addEventListener('notificationclick', function(e){
  e.notification.close();
  var url = (e.notification.data && e.notification.data.url) || '/';
  e.waitUntil(self.clients.matchAll({type:'window', includeUncontrolled:true}).then(function(cs){
    for (var i=0;i<cs.length;i++){ if (cs[i].url.indexOf(url) !== -1 && 'focus' in cs[i]) return cs[i].focus(); }
    if (self.clients.openWindow) return self.clients.openWindow(url);
  }));
});
`))
}
