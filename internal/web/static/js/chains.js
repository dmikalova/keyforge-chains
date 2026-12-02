// Helpers for the Datastar expressions on the puzzle page, and the card zoom.
// The guesses live in localStorage under "chains:<puzzle id>". The server
// checks each guess, so this file never knows the answer.
(() => {
  const size = 16;
  const storageKey = (id) => "chains:" + id;

  // read returns the stored game, or null when there is none or storage is
  // blocked.
  const read = (id) => {
    try {
      const s = JSON.parse(localStorage.getItem(storageKey(id)));
      if (s && Array.isArray(s.guesses)) {
        return s;
      }
    } catch {
      // Private mode or bad JSON: start fresh.
    }
    return null;
  };

  // validOrder is true for a list of the 16 positions.
  const validOrder = (order) =>
    Array.isArray(order) &&
    order.length === size &&
    new Set(order).size === size &&
    order.every((p) => Number.isInteger(p) && p >= 0 && p < size);

  // A long press opens the zoom. The click that ends it must not select the
  // card.
  let suppressClick = false;

  const chains = {
    // state returns the page's starting signals.
    state(id, order) {
      const s = read(id);
      return {
        puzzle: id,
        guesses: s ? s.guesses : [],
        pick: [],
        order: s && validOrder(s.order) ? s.order : order,
        status: s && s.status ? s.status : "",
        // A game lost before players could keep going was saved without
        // these choices. It showed the answers, so it opens revealed.
        continued: s ? Boolean(s.continued) : false,
        revealed: s ? (s.revealed ?? s.status === "lost") : false,
        _busy: false,
        _cal: false,
      };
    },

    save(id, guesses, order, status, continued, revealed) {
      if (!guesses.length && !read(id)) {
        return;
      }
      try {
        localStorage.setItem(
          storageKey(id),
          JSON.stringify({ guesses, order, status, continued, revealed }),
        );
      } catch {
        // Storage is full or blocked; the game still works for this visit.
      }
    },

    // status is "won", "lost" or "playing" for a stored game, or "".
    status(id) {
      const s = read(id);
      if (!s) {
        return "";
      }
      return s.status || (s.guesses.length ? "playing" : "");
    },

    // toggle adds or removes a card from the selection, up to 4 cards.
    toggle(pick, pos) {
      if (suppressClick) {
        suppressClick = false;
        return pick;
      }
      if (pick.includes(pos)) {
        return pick.filter((p) => p !== pos);
      }
      return pick.length < 4 ? [...pick, pos] : pick;
    },

    shuffle(order) {
      const out = [...order];
      for (let i = out.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [out[i], out[j]] = [out[j], out[i]];
      }
      return out;
    },

    zoom(pos) {
      hidePeek();
      document.getElementById("zoom-" + pos)?.showModal();
    },

    async share(button) {
      const text = button.dataset.share;
      const status = document.querySelector(".share-status");
      try {
        if (navigator.share && matchMedia("(pointer: coarse)").matches) {
          await navigator.share({ text });
          return;
        }
        await navigator.clipboard.writeText(text);
        if (status) status.textContent = "Copied to the clipboard!";
      } catch {
        if (status) status.textContent = "Copy did not work. Select the text above.";
      }
    },
  };

  window.chains = chains;

  // Dialogs close on their close button and on a click on the backdrop.
  document.addEventListener("click", (e) => {
    if (e.target.closest("[data-close]")) {
      e.target.closest("dialog")?.close();
      return;
    }
    if (e.target instanceof HTMLDialogElement) {
      e.target.close();
    }
    if (e.target.closest("#help-open")) {
      document.getElementById("help")?.showModal();
    }
    if (e.target.closest("#feedback-open")) {
      document.getElementById("feedback-status").textContent = "";
      document.getElementById("feedback")?.showModal();
    }
  });

  // A long press on a card opens its zoom.
  let pressTimer = 0;
  let pressStart = null;
  const cancelPress = () => {
    clearTimeout(pressTimer);
    pressTimer = 0;
  };
  document.addEventListener("pointerdown", (e) => {
    const tile = e.target.closest(".tile .pick");
    if (!tile || e.pointerType === "mouse") {
      return;
    }
    pressStart = { x: e.clientX, y: e.clientY };
    cancelPress();
    pressTimer = setTimeout(() => {
      pressTimer = 0;
      suppressClick = true;
      chains.zoom(Number(tile.closest(".tile").dataset.pos));
    }, 450);
  });
  document.addEventListener("pointermove", (e) => {
    if (pressTimer && pressStart && Math.hypot(e.clientX - pressStart.x, e.clientY - pressStart.y) > 10) {
      cancelPress();
    }
  });
  document.addEventListener("pointerup", cancelPress);
  document.addEventListener("pointercancel", cancelPress);
  document.addEventListener("contextmenu", (e) => {
    if (e.target.closest(".tile, .row-card, .hist-card, .zoom-image")) {
      e.preventDefault();
    }
  });
  // A click after a long press that did not land on the card (the zoom opened
  // over it) must not select a card later.
  document.addEventListener("close", () => setTimeout(() => (suppressClick = false), 0), true);

  // On a desk, a hover over a card shows a peek of its zoom.
  const peek = document.createElement("div");
  peek.id = "peek";
  peek.className = "peek";
  peek.hidden = true;
  let hoverTimer = 0;
  function hidePeek() {
    clearTimeout(hoverTimer);
    peek.hidden = true;
  }
  const canHover = () => matchMedia("(hover: hover) and (pointer: fine)").matches;
  document.addEventListener("pointerover", (e) => {
    const tile = e.target.closest(".tile, .row-card, .hist-card");
    if (!tile || !canHover() || e.pointerType !== "mouse") {
      return;
    }
    clearTimeout(hoverTimer);
    hoverTimer = setTimeout(() => showPeek(tile), 600);
  });
  document.addEventListener("pointerout", (e) => {
    const tile = e.target.closest(".tile, .row-card, .hist-card");
    if (tile && !tile.contains(e.relatedTarget)) {
      hidePeek();
    }
  });
  const showPeek = (hovered) => {
    let tile = hovered;
    // The card under the pointer can be a node that a guess patch replaced, so
    // the peek finds the card again by its position.
    const pos = tile.closest("[data-pos]")?.dataset.pos;
    if (!tile.isConnected) {
      tile = document.querySelector(`.tile[data-pos="${pos}"]`);
    }
    const card = document.querySelector(`#zoom-${pos} .zoom-card`);
    if (!card || !tile) {
      return;
    }
    if (!peek.isConnected) {
      document.body.append(peek);
    }
    peek.replaceChildren(card.cloneNode(true));
    peek.hidden = false;
    const r = tile.getBoundingClientRect();
    const w = peek.offsetWidth;
    const h = peek.offsetHeight;
    const left = r.right + 12 + w < innerWidth ? r.right + 12 : Math.max(8, r.left - 12 - w);
    const top = Math.min(Math.max(8, r.top), Math.max(8, innerHeight - h - 8));
    peek.style.left = left + "px";
    peek.style.top = top + "px";
  };
  addEventListener("scroll", hidePeek, { passive: true });

  // The feedback form posts the message, the page and the puzzle.
  document.addEventListener("submit", async (e) => {
    if (e.target.id !== "feedback-form") {
      return;
    }
    e.preventDefault();
    const form = e.target;
    const text = document.getElementById("feedback-text");
    const status = document.getElementById("feedback-status");
    const send = form.querySelector("button[type=submit]");
    const message = text.value.trim();
    if (!message) {
      return;
    }
    send.disabled = true;
    status.textContent = "Sending…";
    try {
      const r = await fetch("/api/feedback", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ message, page: location.href, puzzle: form.dataset.puzzle }),
      });
      if (!r.ok) {
        let msg = r.statusText;
        try {
          msg = (await r.json()).error || msg;
        } catch {
          // Not JSON: keep the status text.
        }
        throw new Error(msg);
      }
      text.value = "";
      status.textContent = "Thank you! The feedback is sent.";
      setTimeout(() => form.closest("dialog")?.close(), 1500);
    } catch (err) {
      status.textContent = `Not sent: ${err.message}`;
    } finally {
      send.disabled = false;
    }
  });

  // The day changes at local midnight. localDay is the date here, as
  // YYYY-MM-DD.
  const localDay = (d = new Date()) => d.toLocaleDateString("en-CA");

  // The tz cookie tells every *.keyforge.cards site the time zone of the
  // player, so the server can pick the local day. The script writes it on
  // each page load when it changed.
  const zone = (() => {
    try {
      return Intl.DateTimeFormat().resolvedOptions().timeZone || "";
    } catch {
      return "";
    }
  })();
  const cookieZone = (() => {
    const raw = (document.cookie.match(/(?:^|; )tz=([^;]*)/) || [])[1] || "";
    // Another site may have escaped the name. Compare the name itself, so
    // the sites do not rewrite the cookie in turns.
    try {
      return decodeURIComponent(raw);
    } catch {
      return raw;
    }
  })();
  let zoneChanged = false;
  // The value is the zone name as it is: IANA names use only letters, digits,
  // "/", "_", "+" and "-", which a cookie can hold. The other sites read it
  // the same way.
  if (zone && cookieZone !== zone) {
    let c = "tz=" + zone + "; Path=/; Max-Age=31536000; SameSite=Lax";
    if (location.hostname === "keyforge.cards" || location.hostname.endsWith(".keyforge.cards")) {
      c += "; Domain=keyforge.cards; Secure";
    }
    document.cookie = c;
    zoneChanged = true;
  }

  // The page for today was made for the zone that the server knew. When the
  // script just set a new zone and the local day is another day, it loads
  // today's page again, one time. A page of a given day never reloads.
  document.addEventListener("DOMContentLoaded", () => {
    const served = document.getElementById("play")?.dataset.today;
    if (!zoneChanged || location.pathname !== "/" || !served || served === localDay()) {
      return;
    }
    try {
      if (sessionStorage.getItem("chains-tz-reload") === localDay()) {
        return;
      }
      sessionStorage.setItem("chains-tz-reload", localDay());
    } catch {
      return;
    }
    location.reload();
  });

  // The next puzzle starts at local midnight. The result shows the time to
  // it, and today's page offers the new puzzle when the day changes.
  const startDay = localDay();
  const tick = () => {
    const now = new Date();
    const next = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1).getTime();
    const left = Math.max(0, next - now.getTime());
    const h = Math.floor(left / 3600000);
    const m = Math.floor((left % 3600000) / 60000);
    document.querySelectorAll("[data-next-puzzle]").forEach((el) => {
      el.textContent = `Next daily puzzle in ${h}h ${String(m).padStart(2, "0")}m.`;
    });
    const today = localDay(now);
    const banner = document.getElementById("new-day");
    if (today !== startDay && location.pathname === "/" && !banner) {
      const p = document.createElement("p");
      p.id = "new-day";
      p.className = "new-day";
      p.innerHTML = 'A new puzzle is out. <a href="/">Play it</a>';
      document.getElementById("play")?.prepend(p);
    }
  };
  document.addEventListener("DOMContentLoaded", () => {
    tick();
    setInterval(tick, 30000);
    // The result can arrive later in a patch.
    new MutationObserver(() => {
      if (document.querySelector("[data-next-puzzle]:empty")) {
        tick();
      }
    }).observe(document.body, { childList: true, subtree: true });
  });
})();
