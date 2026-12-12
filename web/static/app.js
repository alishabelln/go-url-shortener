// Frontend for the Go URL shortener.
// Talks to the backend at POST /create-short-url (same origin, so no CORS needed).
(function () {
  "use strict";

  const USER_ID_KEY = "urlShortener.userId";
  const HISTORY_KEY = "urlShortener.history";
  const HISTORY_LIMIT = 10;

  const form = document.getElementById("shorten-form");
  const input = document.getElementById("long-url");
  const shortenBtn = document.getElementById("shorten-btn");
  const errorEl = document.getElementById("error");
  const resultEl = document.getElementById("result");
  const shortLinkEl = document.getElementById("short-link");
  const originalEl = document.getElementById("result-original");
  const copyBtn = document.getElementById("copy-btn");
  const historySection = document.getElementById("history-section");
  const historyList = document.getElementById("history");
  const clearHistoryBtn = document.getElementById("clear-history");

  // The API requires a user_id. We generate an anonymous random ID once
  // and keep it in this browser, so the same browser gets stable IDs.
  function getUserId() {
    let id = localStorage.getItem(USER_ID_KEY);
    if (!id) {
      id = randomId();
      localStorage.setItem(USER_ID_KEY, id);
    }
    return id;
  }

  function randomId() {
    if (window.crypto && crypto.randomUUID) {
      return crypto.randomUUID();
    }
    // crypto.randomUUID only exists on secure origins (https / localhost).
    const bytes = new Uint8Array(16);
    crypto.getRandomValues(bytes);
    return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
  }

  // Accept "example.com" by assuming https://, and only allow http(s) URLs.
  // The backend validates this too; this check just gives faster feedback.
  function normalizeUrl(raw) {
    let value = raw.trim();
    if (!value) return null;
    if (!/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(value)) {
      value = "https://" + value;
    }
    try {
      const url = new URL(value);
      if ((url.protocol === "http:" || url.protocol === "https:") && url.hostname) {
        return url.href;
      }
    } catch (_) {
      // fall through
    }
    return null;
  }

  function showError(message) {
    errorEl.textContent = message;
    errorEl.hidden = false;
  }

  function clearError() {
    errorEl.textContent = "";
    errorEl.hidden = true;
  }

  function setLoading(loading) {
    shortenBtn.disabled = loading;
    shortenBtn.textContent = loading ? "Shortening…" : "Shorten";
  }

  async function copyText(text, button) {
    try {
      await navigator.clipboard.writeText(text);
    } catch (_) {
      // Clipboard API is unavailable on non-secure origins; use a fallback.
      const tmp = document.createElement("textarea");
      tmp.value = text;
      document.body.appendChild(tmp);
      tmp.select();
      document.execCommand("copy");
      tmp.remove();
    }
    const label = button.textContent;
    button.textContent = "Copied!";
    button.classList.add("copied");
    setTimeout(() => {
      button.textContent = label;
      button.classList.remove("copied");
    }, 1500);
  }

  function showResult(shortUrl, longUrl) {
    shortLinkEl.href = shortUrl;
    shortLinkEl.textContent = shortUrl;
    originalEl.textContent = "→ " + longUrl;
    resultEl.hidden = false;
  }

  // ---- History (localStorage only) ----

  function loadHistory() {
    try {
      const items = JSON.parse(localStorage.getItem(HISTORY_KEY) || "[]");
      return Array.isArray(items) ? items : [];
    } catch (_) {
      return [];
    }
  }

  function saveToHistory(shortUrl, longUrl) {
    const items = loadHistory().filter((item) => item.shortUrl !== shortUrl);
    items.unshift({ shortUrl, longUrl, createdAt: Date.now() });
    localStorage.setItem(HISTORY_KEY, JSON.stringify(items.slice(0, HISTORY_LIMIT)));
    renderHistory();
  }

  function renderHistory() {
    const items = loadHistory();
    historyList.replaceChildren();
    historySection.hidden = items.length === 0;

    for (const item of items) {
      const li = document.createElement("li");

      const text = document.createElement("div");
      text.className = "item-text";

      // textContent (not innerHTML) so stored URLs can never inject HTML.
      const shortA = document.createElement("a");
      shortA.className = "item-short";
      shortA.href = item.shortUrl;
      shortA.target = "_blank";
      shortA.rel = "noopener noreferrer";
      shortA.textContent = item.shortUrl;

      const longSpan = document.createElement("span");
      longSpan.className = "item-long";
      longSpan.textContent = item.longUrl;
      longSpan.title = item.longUrl;

      text.append(shortA, longSpan);

      const copy = document.createElement("button");
      copy.type = "button";
      copy.className = "secondary";
      copy.textContent = "Copy";
      copy.addEventListener("click", () => copyText(item.shortUrl, copy));

      li.append(text, copy);
      historyList.appendChild(li);
    }
  }

  // ---- Submit ----

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    clearError();

    const longUrl = normalizeUrl(input.value);
    if (!longUrl) {
      showError("Please enter a valid web address starting with http:// or https://");
      input.focus();
      return;
    }

    setLoading(true);
    try {
      const response = await fetch("/create-short-url", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ long_url: longUrl, user_id: getUserId() }),
      });

      const data = await response.json().catch(() => ({}));
      if (!response.ok) {
        throw new Error(data.error || "Server error (" + response.status + ")");
      }

      showResult(data.short_url, longUrl);
      saveToHistory(data.short_url, longUrl);
      input.value = "";
    } catch (err) {
      const message = err instanceof TypeError
        ? "Could not reach the server. Is it running?"
        : err.message;
      showError(message);
    } finally {
      setLoading(false);
    }
  });

  copyBtn.addEventListener("click", () => copyText(shortLinkEl.textContent, copyBtn));

  clearHistoryBtn.addEventListener("click", () => {
    localStorage.removeItem(HISTORY_KEY);
    renderHistory();
  });

  renderHistory();
  input.focus();
})();
