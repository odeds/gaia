const CACHE_NAME = "gaia-shell-v2";
const APP_SHELL = [
  "./",
  "./index.html",
  "./style.css",
  "./app.js",
  "./manifest.webmanifest",
  "./icon.svg",
  "./icon-192.png",
  "./icon-512.png",
  "./apple-touch-icon.png",
  "./fonts/Fredoka.ttf",
  "./wasm_exec.js",
];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME)
      .then((cache) => cache.addAll(APP_SHELL))
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys()
      .then((keys) => Promise.all(
        keys.filter((key) => key.startsWith("gaia-shell-") && key !== CACHE_NAME)
          .map((key) => caches.delete(key)),
      ))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (event) => {
  const request = event.request;
  if (request.method !== "GET" || new URL(request.url).origin !== self.location.origin) {
    return;
  }

  const networkResponse = fetch(request);
  event.waitUntil(
    networkResponse.then((response) => {
      if (!response.ok) {
        return;
      }
      return caches.open(CACHE_NAME).then((cache) => cache.put(request, response.clone()));
    }).catch((error) => {
      console.error("Could not update the offline cache:", error);
    }),
  );
  event.respondWith(
    networkResponse.catch(async () => {
      const cached = await caches.match(request);
      if (cached) {
        return cached;
      }
      if (request.mode === "navigate") {
        const shell = await caches.match("./index.html");
        if (shell) {
          return shell;
        }
      }
      return Response.error();
    }),
  );
});
