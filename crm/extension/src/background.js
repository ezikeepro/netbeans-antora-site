// Background service worker: buffers token readings, debounces network calls,
// and flushes to the CRM every 5 minutes or when the count jumps by >50 tokens
// (per the extension spec §6). Configuration (API base + operator API key) and
// the active shift id live in chrome.storage.local.

const FLUSH_ALARM = "crm-flush";
const FLUSH_THRESHOLD = 50;

chrome.runtime.onInstalled.addListener(() => {
  chrome.alarms.create(FLUSH_ALARM, { periodInMinutes: 5 });
});

chrome.alarms.onAlarm.addListener((alarm) => {
  if (alarm.name === FLUSH_ALARM) flush("interval");
});

chrome.runtime.onMessage.addListener((msg, _sender, sendResponse) => {
  if (msg.kind === "tokens") {
    handleTokens(msg);
  } else if (msg.kind === "parse_error") {
    reportParseError(msg);
  } else if (msg.kind === "get_state") {
    getState().then(sendResponse);
    return true; // async response
  } else if (msg.kind === "end_shift") {
    endShift().then(sendResponse);
    return true;
  }
});

async function config() {
  const { apiBase, apiKey, activeShiftId } = await chrome.storage.local.get([
    "apiBase",
    "apiKey",
    "activeShiftId",
  ]);
  return {
    apiBase: apiBase || "http://localhost:8080",
    apiKey: apiKey || "",
    activeShiftId: activeShiftId || "",
  };
}

async function handleTokens(msg) {
  const buf = (await chrome.storage.local.get("buffer")).buffer || {
    tokens: 0,
    platform: msg.platform,
    lastFlushed: 0,
  };
  buf.tokens = msg.tokens;
  buf.platform = msg.platform;
  buf.recordedAt = msg.recordedAt;
  await chrome.storage.local.set({ buffer: buf });

  if (Math.abs(buf.tokens - (buf.lastFlushed || 0)) >= FLUSH_THRESHOLD) {
    flush("threshold");
  }
}

// flush posts the buffered cumulative token count to the CRM. On failure the
// buffer is retained so the next flush retries (spec risk §10: retry logic).
async function flush(reason) {
  const { apiBase, apiKey, activeShiftId } = await config();
  const buf = (await chrome.storage.local.get("buffer")).buffer;
  if (!buf || !apiKey || !activeShiftId) return;

  try {
    const res = await fetch(
      `${apiBase}/api/v1/shifts/${activeShiftId}/tokens`,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-API-Key": apiKey,
        },
        body: JSON.stringify({
          tokens: buf.tokens,
          platform: buf.platform,
          recorded_at: buf.recordedAt || new Date().toISOString(),
        }),
      },
    );
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    buf.lastFlushed = buf.tokens;
    await chrome.storage.local.set({ buffer: buf, lastSync: Date.now(), online: true });
  } catch (err) {
    await chrome.storage.local.set({ online: false, lastError: String(err) });
    console.warn("flush failed", reason, err);
  }
}

async function endShift() {
  await flush("end");
  const { apiBase, apiKey, activeShiftId } = await config();
  if (!apiKey || !activeShiftId) return { ok: false };
  try {
    await fetch(`${apiBase}/api/v1/shifts/${activeShiftId}/end`, {
      method: "POST",
      headers: { "X-API-Key": apiKey },
    });
    await chrome.storage.local.remove("activeShiftId");
    return { ok: true };
  } catch (err) {
    return { ok: false, error: String(err) };
  }
}

async function reportParseError(msg) {
  // Surface a desktop notification so the operator can fall back to manual
  // entry, and record it for diagnostics.
  await chrome.storage.local.set({
    parseError: { platform: msg.platform, at: Date.now() },
  });
  chrome.notifications.create({
    type: "basic",
    iconUrl: "icon.png",
    title: "Studio CRM",
    message: `Could not read token counter on ${msg.platform}. Report tokens manually.`,
  });
}

async function getState() {
  const store = await chrome.storage.local.get([
    "buffer",
    "activeShiftId",
    "apiBase",
    "apiKey",
    "online",
    "lastSync",
  ]);
  return store;
}
