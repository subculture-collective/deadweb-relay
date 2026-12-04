/* Display driver. Loaded before the page paints; no network or cookies. */
(() => {
  "use strict";
  const root = document.documentElement;
  const key = "deadweb-display-v1";
  const modes = { retro: "1024×768 / 256 COLORS", native: "FULL RESOLUTION / TOO MANY COLORS", safe: "SAFE MODE: 320×240 / DRIVER NOT FOUND" };
  let mode = "retro";
  try {
    const saved = JSON.parse(localStorage.getItem(key));
    if (saved && Object.hasOwn(modes, saved.mode)) mode = saved.mode;
  } catch (_) { /* Private browsers may refuse storage. The driver still works. */ }
  const apply = () => {
    root.dataset.display = mode;
    document.querySelectorAll("button[data-display]").forEach(button => button.setAttribute("aria-pressed", String(button.dataset.display === mode)));
    document.querySelectorAll("[data-display-toggle]").forEach(button => {
      button.textContent = mode === "native" ? "switch to 1024×768" : "restore full resolution";
    });
    document.querySelectorAll("[data-display-status]").forEach(label => { label.textContent = modes[mode]; });
    document.querySelectorAll("img[data-coarse-src]").forEach(img => {
      img.src = mode === "native" ? img.dataset.originalSrc : img.dataset.coarseSrc;
    });
  };
  const save = () => {
    try { localStorage.setItem(key, JSON.stringify({ mode })); } catch (_) {}
  };
  const setMode = next => {
    if (!Object.hasOwn(modes, next)) return;
    mode = next; apply(); save();
    document.querySelector(".wrap")?.scrollTo({ top: 0, left: 0, behavior: "instant" });
    window.scrollTo({ top: 0, left: 0, behavior: "instant" });
  };
  window.deadwebDisplay = { setMode };
  apply();
  document.addEventListener("DOMContentLoaded", () => {
    document.querySelectorAll("img[src^='/static/']").forEach(img => {
      const name = img.getAttribute("src").split("/").pop();
      if (["skull.svg", "sparkle.svg", "globe.svg"].includes(name)) {
        img.dataset.originalSrc = img.getAttribute("src");
        img.dataset.coarseSrc = "/static/coarse-" + name.replace(".svg", ".png");
      }
    });
    apply();
    document.querySelectorAll("button[data-display]").forEach(button => button.addEventListener("click", () => setMode(button.dataset.display)));
    document.querySelectorAll("[data-display-toggle]").forEach(button => button.addEventListener("click", () => setMode(mode === "native" ? "retro" : "native")));
  });
})();
