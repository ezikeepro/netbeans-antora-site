// Versioned per-platform token-counter selectors. The spec calls out that
// platforms change their markup, so selectors are grouped by platform with an
// ordered list of candidates — the first that resolves wins. When none match,
// the content script reports a parse error to the CRM (risk mitigation §10).

export const PLATFORM_SELECTORS = {
  bongacams: {
    version: 1,
    candidates: [
      ".earning_tokens .value",
      "[data-testid='token-balance']",
      "#tokens_amount",
    ],
  },
  chaturbate: {
    version: 1,
    candidates: [
      "#token_balance",
      ".tokencount",
      "[data-paction='TokenBalance']",
    ],
  },
  stripchat: {
    version: 1,
    candidates: [
      "[data-test='tokens-value']",
      ".tokens-amount",
      ".wallet-balance",
    ],
  },
  livejasmin: {
    version: 1,
    candidates: [".credit-value", "#credits", "[data-testid='credits']"],
  },
};

// detectPlatform maps the current hostname to a platform key.
export function detectPlatform(hostname) {
  if (hostname.includes("bongacams")) return "bongacams";
  if (hostname.includes("chaturbate")) return "chaturbate";
  if (hostname.includes("stripchat")) return "stripchat";
  if (hostname.includes("livejasmin")) return "livejasmin";
  return null;
}

// parseTokens extracts an integer token count from arbitrary element text.
export function parseTokens(text) {
  if (!text) return null;
  const digits = text.replace(/[^0-9]/g, "");
  if (!digits) return null;
  return parseInt(digits, 10);
}
