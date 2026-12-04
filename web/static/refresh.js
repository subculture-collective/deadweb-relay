/* Slow page refresh that waits while someone is typing. Without JavaScript,
   a <noscript> meta refresh does the same job without the wait. */
(() => {
  "use strict";
  const seconds = Number(document.currentScript?.dataset.seconds) || 45;
  const typing = () => {
    const active = document.activeElement;
    if (active && active.matches("input, textarea, select")) return true;
    return [...document.querySelectorAll("form input[type=text], form textarea")].some(field => field.value.trim() !== "");
  };
  const tick = () => {
    if (typing()) setTimeout(tick, 5000);
    else location.reload();
  };
  setTimeout(tick, seconds * 1000);
})();
