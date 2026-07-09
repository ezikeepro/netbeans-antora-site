// Content script: watches the platform's token counter via MutationObserver and
// forwards changes to the background service worker. Injected only on the
// whitelisted platform hosts (see manifest host_permissions).

import {
  PLATFORM_SELECTORS,
  detectPlatform,
  parseTokens,
} from "./selectors.js";

const platform = detectPlatform(location.hostname);

if (platform) {
  const config = PLATFORM_SELECTORS[platform];
  let lastValue = null;

  function findCounterElement() {
    for (const sel of config.candidates) {
      const el = document.querySelector(sel);
      if (el) return el;
    }
    return null;
  }

  function readAndReport() {
    const el = findCounterElement();
    if (!el) {
      chrome.runtime.sendMessage({
        kind: "parse_error",
        platform,
        selectorVersion: config.version,
      });
      return;
    }
    const value = parseTokens(el.textContent);
    if (value === null || value === lastValue) return;
    lastValue = value;
    chrome.runtime.sendMessage({
      kind: "tokens",
      platform,
      tokens: value,
      recordedAt: new Date().toISOString(),
    });
  }

  // Observe the whole document; the counter node may be re-rendered.
  const observer = new MutationObserver(() => readAndReport());
  observer.observe(document.body, {
    childList: true,
    subtree: true,
    characterData: true,
  });

  // Initial read + a periodic safety poll in case mutations are missed.
  readAndReport();
  setInterval(readAndReport, 15000);
}
