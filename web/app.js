const status = document.querySelector("#status");

async function startGame() {
  try {
    const go = new Go();
    const response = await fetch("./gaia.wasm");
    if (!response.ok) {
      throw new Error(`Could not load Gaia (${response.status} ${response.statusText})`);
    }

    if ("caches" in window) {
      const copy = response.clone();
      caches.open("gaia-shell-v2")
        .then((cache) => cache.put("./gaia.wasm", copy))
        .catch((error) => console.error("Could not cache Gaia for offline play:", error));
    }

    const { instance } = await WebAssembly.instantiateStreaming(response, go.importObject);
    status.hidden = true;
    go.run(instance).catch((error) => {
      console.error("Gaia stopped unexpectedly:", error);
      status.textContent = "Gaia had to stop. Refresh the page to try again.";
      status.hidden = false;
    });
  } catch (error) {
    console.error("Could not start Gaia:", error);
    status.textContent = "Gaia could not start. Check your connection and refresh.";
    status.hidden = false;
  }
}

startGame();

if ("serviceWorker" in navigator) {
  navigator.serviceWorker.register("./service-worker.js").catch((error) => {
    console.error("Could not register the offline app worker:", error);
  });
}
