/* Optional nonsense. The real site works without this file. */
(() => {
  "use strict";
  document.documentElement.classList.add("js");
  const dialog = document.querySelector("#haunt-dialog");
  const message = document.querySelector("#haunt-message");
  let lastFocus;
  const show = (title, body) => {
    if (!dialog || typeof dialog.showModal !== "function") return;
    document.querySelector("#haunt-title").textContent = title;
    message.textContent = body;
    if (!dialog.open) { lastFocus = document.activeElement; dialog.showModal(); }
  };
  document.querySelectorAll("[data-close]").forEach(button => button.addEventListener("click", () => dialog.close()));
  dialog?.addEventListener("close", () => lastFocus?.focus());
  document.querySelectorAll("[data-theme]").forEach(button => button.addEventListener("click", () => {
    document.body.dataset.theme = button.dataset.theme;
    document.querySelectorAll("[data-theme]").forEach(item => item.setAttribute("aria-pressed", String(item === button)));
  }));
  document.querySelectorAll("[data-theme]").forEach(button => button.setAttribute("aria-pressed", String(button.dataset.theme === "default")));
  let forbiddenClicks = 0;
  const forbidden = ["Well, now we both know you cannot follow instructions.", "The button has filed a complaint with human resources.", "You have been promoted to assistant regional webmaster.", "Fine. The secret is: there is no correct way to spend a life. But this is certainly one of the ways."];
  document.querySelectorAll("[data-egg]").forEach(button => button.addEventListener("click", () => {
    if (button.dataset.egg === "modem") show("Dial-up connection", "ATDT 1997\nKRRR SHHHH BEEP KRRRR\n\nConnected at 0 baud.\nSomeone picked up the other phone.\n\n(No sound. Your household has suffered enough.)");
    else show("You had one job", forbidden[Math.min(forbiddenClicks++, forbidden.length - 1)]);
  }));
  const skull = document.querySelector(".skull-trigger");
  if (skull) {
    const button = document.createElement("button");
    button.type = "button"; button.className = "skull-button"; button.setAttribute("aria-label", "Consult the skull");
    skull.replaceWith(button); button.append(skull);
    let taps = 0;
    button.addEventListener("click", () => { if (++taps === 3) { show("The skull has something to say", "I used to be a pop-up blocker like you.\nThen I took a toolbar to the browser.\n\nTry the old cheat code. You know the one."); taps = 0; } });
  }
  const code = ["ArrowUp","ArrowUp","ArrowDown","ArrowDown","ArrowLeft","ArrowRight","ArrowLeft","ArrowRight","b","a"];
  let progress = 0;
  document.addEventListener("keydown", event => {
    if (event.target.closest("input,textarea,select,[contenteditable]")) return;
    if (event.ctrlKey || event.altKey || event.metaKey) return;
    const key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
    progress = key === code[progress] ? progress + 1 : key === code[0] ? 1 : 0;
    if (progress === code.length) {
      progress = 0; document.body.classList.toggle("ghost-mode");
      show("A wild webmaster appears", "↑ ↑ ↓ ↓ ← → ← → B A\n\nGHOST MODE " + (document.body.classList.contains("ghost-mode") ? "ENABLED" : "DISABLED") + "\nYou now have 30 extra lives.\nThey are all spent maintaining this website.");
    }
  });
  const form = document.querySelector("#terminal-form");
  const output = document.querySelector("#terminal-output");
  const input = document.querySelector("#terminal-input");
  const commands = {
    help: "HELP  DIR  WHOAMI  CAT  PING  DOOM  DATE\nCOFFEE  FRIEND  XYZZY  MATRIX  CLEAR  EXIT\n\nNo command does anything useful. That is the contract.",
    dir: "Volume in drive C has no ambition.\n\nHOMEWORK ZIP    1,474,560 bytes of regret\nGHOST    EXE           0 bytes (suspicious)\nVIBES    SYS           ∞ bytes\n\n3 files. No disk space. No urgency.",
    whoami: "A person sitting in front of a screen.\nThat is enough for today.",
    cat: " /\\_/\\\n( o.o )\n > ^ <\n\npacket has interrupted your command.",
    ping: "Pinging the void...\nReply from void: are you okay?\nReply from void: drink some water.\nPackets: sent = 2, received = emotional support.",
    doom: "DOOM requires 4 MB of RAM.\nThis website has spent it all on borders.",
    coffee: "ERROR 418: I am a teapot.\nYou knew this would happen.",
    friend: "You have added the webmaster as a friend.\nThe webmaster does not know how to respond,\nbut is quietly delighted.",
    xyzzy: "A hollow voice says: nice reference.\nYou found the emergency nostalgia supply.",
    matrix: "Wake up, webmaster.\nThe guestbook has you.\nFollow the broken hyperlink.",
    exit: "There is no exit.\nActually there is. It is the browser tab.\nThanks for visiting. Really."
  };
  form?.addEventListener("submit", event => {
    event.preventDefault();
    const raw = input.value.trim(); input.value = "";
    if (!raw) return;
    const command = raw.toLowerCase();
    if (command === "safe" || command === "win") {
      window.deadwebDisplay?.setMode(command === "safe" ? "safe" : "retro");
      output.textContent = (output.textContent + "\n\nC:\\> " + raw + "\n" + (command === "safe" ? "Display driver misplaced. Welcome to 320×240.\nType WIN to return to civilization." : "1024×768 restored. Civilization is a strong word.")).slice(-6000);
      return;
    }
    if (command === "clear" || command === "cls") { output.textContent = "C:\\> A clean slate. Suspicious."; return; }
    const result = command === "date" ? "It is " + new Date().getFullYear() + ".\nThis website has chosen not to participate." : commands[command] || "Bad command or file name.\nGood effort, though. Type HELP.";
    output.textContent = (output.textContent + "\n\nC:\\> " + raw + "\n" + result).slice(-6000);
    output.scrollTop = output.scrollHeight;
  });
  console.info("DEADWEB RELAY: the console is not a secret room.\nOkay, it is. Try XYZZY in the basement terminal.");
})();
