// Network-first, with an offline fallback for pages already visited.
var CACHE = "recept-v1";

self.addEventListener("install", function (event) {
	event.waitUntil(
		caches.open(CACHE).then(function (cache) {
			return cache.addAll(["/", "/favicon.svg", "/apple-touch-icon.png"]);
		}).then(function () {
			return self.skipWaiting();
		})
	);
});

self.addEventListener("activate", function (event) {
	event.waitUntil(
		caches.keys().then(function (keys) {
			return Promise.all(keys.filter(function (key) {
				return key !== CACHE;
			}).map(function (key) {
				return caches.delete(key);
			}));
		}).then(function () {
			return self.clients.claim();
		})
	);
});

self.addEventListener("fetch", function (event) {
	var request = event.request;
	if (request.method !== "GET") {
		return;
	}

	var url = new URL(request.url);
	if (url.origin !== self.location.origin || url.pathname === "/sw.js") {
		return;
	}

	event.respondWith(
		fetch(request).then(function (response) {
			if (response.ok && response.type === "basic") {
				var copy = response.clone();
				caches.open(CACHE).then(function (cache) {
					cache.put(request, copy);
				});
			}
			return response;
		}).catch(function () {
			return caches.match(request).then(function (hit) {
				if (hit) {
					return hit;
				}
				if (request.mode === "navigate") {
					return caches.match("/");
				}
				return Response.error();
			});
		})
	);
});
