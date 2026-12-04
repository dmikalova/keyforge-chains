// Helpers for the Datastar expressions on the puzzle page. The card views are
// peek.js of mklv-ui.
// The guesses live in localStorage under "chains:<puzzle id>". The server
// checks each guess, so this file never knows the answer. ui.js of mklv-ui
// does the header, the menu, the dialogs and the keys. The script loads with
// defer, so the page is parsed when it runs.
(() => {
  // A page without the puzzle, such as the 404 page, needs nothing here.
  if (!document.getElementById("play")) {
    return;
  }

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
      // The calendar colors the day by its new status.
      globalThis.mklvCalendar?.refresh?.();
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

  // The calendar of the header colors each day by the stored game. The
  // calendar script of mklv-ui runs after this file and calls the hook.
  globalThis.mklvCalendar = Object.assign(globalThis.mklvCalendar || {}, {
    status: chains.status,
  });

  // The day changes at local midnight. tz.js of mklv-ui writes the tz cookie
  // and gives the local day as YYYY-MM-DD.
  const tz = globalThis.mklvTZ;
  const localDay = (d = new Date()) => (tz ? tz.localDay(d) : d.toLocaleDateString("en-CA"));

  // The page for today was made for the zone that the server knew. When
  // tz.js just wrote a new zone and the local day is another day, tz.js
  // loads today's page again (data-day, from layout.Page.TZDay). A page of a
  // given day never reloads.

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
