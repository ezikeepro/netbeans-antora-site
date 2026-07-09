// Popup UI logic: renders current shift + token counter and lets the operator
// configure the CRM connection and finish their shift.

const $ = (id) => document.getElementById(id);

async function render() {
  const state = await chrome.runtime.sendMessage({ kind: "get_state" });
  $("tokens").textContent = state?.buffer?.tokens ?? "—";
  $("apiBase").value = state?.apiBase ?? "";
  $("apiKey").value = state?.apiKey ?? "";
  $("activeShiftId").value = state?.activeShiftId ?? "";
  $("shift").textContent = state?.activeShiftId
    ? "Shift active"
    : "No active shift";

  const online = !!state?.online;
  $("statusDot").className = "dot " + (online ? "online" : "offline");
  $("statusText").textContent = online ? "Connected" : "Not connected";
}

$("save").addEventListener("click", async () => {
  await chrome.storage.local.set({
    apiBase: $("apiBase").value.trim(),
    apiKey: $("apiKey").value.trim(),
    activeShiftId: $("activeShiftId").value.trim(),
  });
  render();
});

$("end").addEventListener("click", async () => {
  $("end").textContent = "Sending…";
  const res = await chrome.runtime.sendMessage({ kind: "end_shift" });
  $("end").textContent = res?.ok ? "Shift finished ✓" : "Failed — retry";
  render();
});

render();
