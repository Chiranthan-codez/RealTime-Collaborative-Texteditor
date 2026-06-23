package main

const uiHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>collab-sync · RGA CRDT</title>
<style>
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}
:root{
  --bg:#0d1117;--surface:#161b22;--surface2:#21262d;
  --border:#30363d;--accent:#58a6ff;--green:#3fb950;
  --red:#f85149;--yellow:#d29922;--text:#e6edf3;
  --muted:#8b949e;--mono:'JetBrains Mono','Fira Code',monospace;
}
html,body{height:100%;overflow:hidden}
body{background:var(--bg);color:var(--text);font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;display:flex;flex-direction:column}

/* ── Header ── */
header{
  display:flex;align-items:center;gap:10px;padding:10px 16px;
  border-bottom:1px solid var(--border);background:var(--surface);
  flex-shrink:0;
}
header h1{font-size:14px;font-weight:700;letter-spacing:.04em;color:var(--text)}
.pill{
  font-size:11px;padding:2px 9px;border-radius:99px;
  border:1px solid var(--border);color:var(--muted);background:var(--bg);
  transition:color .2s,border-color .2s;
}
.pill.ok{color:var(--green);border-color:var(--green)}
.pill.warn{color:var(--yellow);border-color:var(--yellow)}
#hdr-client{margin-left:auto;font-family:var(--mono);font-size:11px;color:var(--muted)}
#hdr-peers{font-size:11px;color:var(--muted)}

/* ── Layout ── */
main{flex:1;display:grid;grid-template-columns:1fr 340px;overflow:hidden;min-height:0}

/* ── Editor pane ── */
.editor-pane{display:flex;flex-direction:column;overflow:hidden}
#editor{
  flex:1;background:var(--bg);color:var(--text);
  font-family:var(--mono);font-size:14px;line-height:1.7;
  padding:20px 24px;border:none;resize:none;outline:none;
  tab-size:2;white-space:pre-wrap;word-break:break-word;
}
#editor::placeholder{color:var(--muted)}

/* ── Status bar ── */
.status-bar{
  display:flex;gap:16px;align-items:center;padding:5px 16px;
  border-top:1px solid var(--border);font-size:11px;color:var(--muted);
  background:var(--surface);flex-shrink:0;
}
.status-bar span b{color:var(--text);font-weight:600}
#pending-badge{
  display:none;background:var(--yellow);color:#000;
  border-radius:4px;padding:1px 7px;font-weight:700;font-size:10px;
}

/* ── Side pane ── */
.side-pane{
  display:flex;flex-direction:column;overflow:hidden;
  border-left:1px solid var(--border);background:var(--surface);
}
.pane-section{flex-shrink:0;border-bottom:1px solid var(--border)}
.pane-hdr{
  padding:8px 14px;font-size:10px;font-weight:700;letter-spacing:.1em;
  text-transform:uppercase;color:var(--muted);
  display:flex;align-items:center;justify-content:space-between;
}
.pane-hdr button{
  font-size:10px;padding:2px 8px;border-radius:4px;
  background:var(--surface2);border:1px solid var(--border);
  color:var(--text);cursor:pointer;letter-spacing:0;text-transform:none;font-weight:500;
}
.pane-hdr button:hover{background:var(--border)}

/* Offline queue panel */
#offline-panel{padding:10px 14px}
.offline-row{display:flex;gap:8px;align-items:center}
.offline-row label{font-size:11px;color:var(--muted);min-width:70px}
.toggle{
  width:36px;height:20px;border-radius:99px;background:var(--border);
  border:none;cursor:pointer;position:relative;transition:background .2s;flex-shrink:0;
}
.toggle.on{background:var(--green)}
.toggle::after{
  content:'';position:absolute;width:14px;height:14px;border-radius:50%;
  background:#fff;top:3px;left:3px;transition:left .2s;
}
.toggle.on::after{left:19px}
#queue-count{font-family:var(--mono);font-size:12px;color:var(--yellow)}

/* Revert panel */
#revert-panel{padding:10px 14px}
.revert-row{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.revert-row label{font-size:11px;color:var(--muted)}
input[type=range]{
  flex:1;min-width:80px;accent-color:var(--accent);
}
input[type=number]{
  width:60px;background:var(--bg);border:1px solid var(--border);
  color:var(--text);padding:3px 6px;border-radius:4px;font-size:11px;
  font-family:var(--mono);
}
.btn{
  padding:4px 10px;border-radius:5px;font-size:11px;font-weight:600;
  border:none;cursor:pointer;transition:opacity .15s;
}
.btn-accent{background:var(--accent);color:#000}
.btn-ghost{background:transparent;border:1px solid var(--border);color:var(--text)}
.btn-danger{background:var(--red);color:#fff}
.btn:hover{opacity:.8}
#revert-preview{
  margin-top:8px;padding:8px;border-radius:5px;background:var(--bg);
  border:1px solid var(--border);font-family:var(--mono);font-size:12px;
  color:var(--text);white-space:pre-wrap;word-break:break-all;
  max-height:80px;overflow-y:auto;display:none;
}

/* History log */
.log-wrap{flex:1;overflow-y:auto;min-height:0}
#log{padding:6px}
.log-entry{
  display:flex;gap:6px;align-items:baseline;padding:4px 6px;
  border-radius:4px;cursor:default;font-size:11px;
  transition:background .1s;
}
.log-entry:hover{background:var(--surface2)}
.log-idx{color:var(--accent);font-family:var(--mono);min-width:28px;text-align:right;flex-shrink:0}
.log-kind{font-weight:700;font-family:var(--mono);min-width:28px;flex-shrink:0}
.log-kind.insert{color:var(--green)}
.log-kind.delete{color:var(--red)}
.log-site{color:var(--muted);flex-shrink:0}
.log-val{color:var(--text);opacity:.8;font-family:var(--mono)}
.log-empty{padding:16px;text-align:center;color:var(--muted);font-size:12px}
</style>
</head>
<body>

<header>
  <h1>collab&#8209;sync</h1>
  <span class="pill" id="conn-pill">connecting…</span>
  <span style="font-size:11px;color:var(--muted)">RGA&nbsp;CRDT&nbsp;·&nbsp;HTTP+SSE</span>
  <span id="hdr-peers"></span>
  <span id="hdr-client"></span>
</header>

<main>
  <div class="editor-pane">
    <textarea id="editor" spellcheck="false"
      placeholder="Start typing — edits sync to all connected clients in real-time…"></textarea>
    <div class="status-bar">
      <span>chars: <b id="stat-chars">0</b></span>
      <span>ops: <b id="stat-ops">0</b></span>
      <span>pending: <b id="stat-pending">0</b></span>
      <span id="pending-badge">OFFLINE QUEUE</span>
    </div>
  </div>

  <div class="side-pane">

    <!-- Offline simulation -->
    <div class="pane-section">
      <div class="pane-hdr">
        Offline simulation
        <button onclick="flushOfflineQueue()">Reconnect&nbsp;&amp;&nbsp;Flush</button>
      </div>
      <div id="offline-panel">
        <div class="offline-row">
          <label>Go offline</label>
          <button class="toggle" id="offline-toggle" onclick="toggleOffline()"></button>
          <span id="queue-count"></span>
        </div>
      </div>
    </div>

    <!-- History revert -->
    <div class="pane-section">
      <div class="pane-hdr">
        Time travel
        <button class="btn btn-ghost" onclick="commitRevert()">Commit revert</button>
      </div>
      <div id="revert-panel">
        <div class="revert-row">
          <label>Op index</label>
          <input type="range" id="revert-slider" min="0" value="0" oninput="onRevertSlide(this.value)">
          <input type="number" id="revert-num" min="0" value="0" oninput="onRevertNum(this.value)">
          <button class="btn btn-accent" onclick="previewRevert()">Preview</button>
        </div>
        <div id="revert-preview"></div>
      </div>
    </div>

    <!-- Op log -->
    <div class="pane-hdr" style="border-bottom:1px solid var(--border)">
      Op history
      <button onclick="refreshHistory()">↻</button>
    </div>
    <div class="log-wrap">
      <div id="log"><div class="log-empty">No ops yet.</div></div>
    </div>

  </div>
</main>

<script>
// ── Identity ──────────────────────────────────────────────────────────────────
const CLIENT_ID = 'c-' + Math.random().toString(36).slice(2, 7);
document.getElementById('hdr-client').textContent = CLIENT_ID;
let localSeq = Date.now(); // seed Lamport clock with epoch for uniqueness

// ── State ─────────────────────────────────────────────────────────────────────
let prevText = '';          // last known editor text (for diffing)
let logLen   = 0;           // number of ops the server has committed
let offline  = false;       // simulated offline mode
let offlineQueue = [];      // ops buffered while "offline"
let ignoreInput  = false;   // prevent re-entrant editor change handler

const editor = document.getElementById('editor');

// ── SSE ───────────────────────────────────────────────────────────────────────
let evtSrc;

function connect() {
  if (evtSrc) { evtSrc.close(); }
  evtSrc = new EventSource('/api/stream/' + CLIENT_ID);
  evtSrc.onopen  = () => setPill(true);
  evtSrc.onerror = () => { setPill(false); setTimeout(reconnect, 2500); };
  evtSrc.onmessage = handleSSE;
}

function reconnect() {
  setPill(false);
  // Fetch ops we missed while disconnected.
  fetchSince(logLen).then(connect);
}

async function handleSSE(e) {
  const msg = JSON.parse(e.data);
  if (msg.type === 'snapshot') {
    setEditorText(msg.extra.text);
    logLen = msg.extra.logLen;
    refreshHistory();
    updateStats();
  } else if (msg.type === 'op') {
    // A remote op was committed; pull fresh text (simple & correct).
    await fetchDoc(/*silent*/true);
  }
}

function setPill(ok) {
  const p = document.getElementById('conn-pill');
  p.textContent = ok ? 'connected' : 'reconnecting…';
  p.className   = 'pill ' + (ok ? 'ok' : 'warn');
}

// ── Editor → Ops ─────────────────────────────────────────────────────────────
editor.addEventListener('input', async () => {
  if (ignoreInput) return;
  const cur = editor.value;
  const ops = textDiff(prevText, cur);
  prevText = cur;
  updateStats();
  for (const localOp of ops) {
    await dispatchLocalOp(localOp);
  }
});

// Naive diff: find changed region, emit deletes then inserts.
function textDiff(prev, next) {
  let lo = 0;
  while (lo < prev.length && lo < next.length && prev[lo] === next[lo]) lo++;
  let hi = 0;
  const maxHi = Math.min(prev.length - lo, next.length - lo);
  while (hi < maxHi && prev[prev.length-1-hi] === next[next.length-1-hi]) hi++;

  const ops = [];
  const delCount = prev.length - lo - hi;
  const insStr   = next.slice(lo, next.length - hi);

  // Deletes right-to-left so positions stay stable.
  for (let k = lo + delCount - 1; k >= lo; k--) {
    ops.push({ kind: 'delete-at', pos: k });
  }
  // Inserts left-to-right.
  for (let k = 0; k < insStr.length; k++) {
    ops.push({ kind: 'insert-at', pos: lo + k, value: insStr[k] });
  }
  return ops;
}

async function dispatchLocalOp(local) {
  let op;
  if (local.kind === 'insert-at') {
    op = await buildInsert(local.pos, local.value);
  } else {
    op = await buildDelete(local.pos);
  }
  if (!op) return;

  if (offline) {
    offlineQueue.push(op);
    updateOfflineUI();
    return;
  }
  await sendOp(op);
}

async function buildInsert(pos, ch) {
  try {
    const r = await fetch('/api/after-pos/' + pos);
    if (!r.ok) return null;
    const { after } = await r.json();
    localSeq++;
    return {
      kind:   'insert',
      id:     { seq: localSeq, siteID: CLIENT_ID },
      after,
      value:  ch.codePointAt(0),
      siteId: CLIENT_ID,
    };
  } catch { return null; }
}

async function buildDelete(pos) {
  try {
    const r = await fetch('/api/node-at/' + pos);
    if (!r.ok) return null;
    const { nodeID } = await r.json();
    localSeq++;
    return {
      kind:   'delete',
      id:     nodeID,
      siteId: CLIENT_ID,
    };
  } catch { return null; }
}

async function sendOp(op) {
  try {
    const r = await fetch('/api/op', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ clientId: CLIENT_ID, op }),
    });
    if (!r.ok) return;
    const data = await r.json();
    logLen = data.logLen ?? logLen;
    refreshHistory();
    updateStats();
  } catch (err) {
    console.error('sendOp failed:', err);
  }
}

// ── Offline simulation ─────────────────────────────────────────────────────────
function toggleOffline() {
  offline = !offline;
  const btn = document.getElementById('offline-toggle');
  btn.classList.toggle('on', offline);
  updateOfflineUI();
}

function updateOfflineUI() {
  const c = offlineQueue.length;
  document.getElementById('queue-count').textContent =
    c ? c + ' op' + (c===1?'':'s') + ' queued' : '';
  const badge = document.getElementById('pending-badge');
  badge.style.display = (offline && c > 0) ? '' : 'none';
  document.getElementById('stat-pending').textContent = c;
}

async function flushOfflineQueue() {
  offline = false;
  document.getElementById('offline-toggle').classList.remove('on');
  const q = offlineQueue.splice(0);
  updateOfflineUI();
  for (const op of q) {
    await sendOp(op);
  }
  await fetchDoc();
}

// ── Fetch helpers ─────────────────────────────────────────────────────────────
async function fetchDoc(silent=false) {
  try {
    const r    = await fetch('/api/doc');
    const data = await r.json();
    if (!silent || data.text !== editor.value) {
      setEditorText(data.text);
    }
    logLen = data.logLen;
    document.getElementById('hdr-peers').textContent =
      data.clients > 1 ? data.clients + ' clients' : '';
    updateStats();
    if (!silent) refreshHistory();
  } catch {}
}

async function fetchSince(afterIdx) {
  // In production replay each op locally; here we just do a full refetch.
  await fetchDoc(true);
}

async function refreshHistory() {
  try {
    const r = await fetch('/api/history');
    const entries = await r.json();
    renderHistory(entries);
    const slider = document.getElementById('revert-slider');
    slider.max   = Math.max(0, entries.length - 1);
    document.getElementById('stat-ops').textContent = entries.length;
  } catch {}
}

function renderHistory(entries) {
  const log = document.getElementById('log');
  if (!entries.length) {
    log.innerHTML = '<div class="log-empty">No ops yet.</div>';
    return;
  }
  log.innerHTML = entries.slice().reverse().map(e => {
    const ins  = e.op.kind === 'insert';
    const site = (e.op.siteId || e.op.id?.siteID || '?').slice(-5);
    const val  = ins ? escHtml(String.fromCodePoint(e.op.value)) : '';
    return '<div class="log-entry">' +
      '<span class="log-idx">#' + e.index + '</span>' +
      '<span class="log-kind ' + e.op.kind + '">' + (ins?'INS':'DEL') + '</span>' +
      '<span class="log-site">·' + site + '</span>' +
      (ins ? '<span class="log-val">' + val + '</span>' : '') +
      '</div>';
  }).join('');
}

// ── Time travel ───────────────────────────────────────────────────────────────
function onRevertSlide(v) {
  document.getElementById('revert-num').value = v;
}
function onRevertNum(v) {
  const slider = document.getElementById('revert-slider');
  slider.value = Math.min(Math.max(0, +v), +slider.max);
}

async function previewRevert() {
  const idx = document.getElementById('revert-slider').value;
  try {
    const r    = await fetch('/api/revert/' + idx);
    const data = await r.json();
    const box  = document.getElementById('revert-preview');
    box.style.display = '';
    box.textContent = data.text || '(empty)';
  } catch {}
}

async function commitRevert() {
  const idx = document.getElementById('revert-slider').value;
  if (!confirm('Revert document to state after op #' + idx + '?\n\nThis replaces the live document (non-destructive — ops are preserved in history).')) return;
  const r    = await fetch('/api/revert/' + idx);
  const data = await r.json();
  // Replay: build delete-all + insert-all from scratch.
  // Simplest approach for demo: replace editor text and diffuse as new ops.
  const cur  = editor.value;
  setEditorText('');
  prevText = '';
  // Trigger full diff by setting to target text via programmatic input.
  setEditorText(data.text);
  // Generate ops for the diff (cur → target).
  const ops = textDiff(cur, data.text);
  for (const local of ops) await dispatchLocalOp(local);
  document.getElementById('revert-preview').style.display = 'none';
}

// ── Utilities ─────────────────────────────────────────────────────────────────
function setEditorText(text) {
  ignoreInput = true;
  const sel = editor.selectionStart;
  editor.value = text;
  editor.selectionStart = editor.selectionEnd = sel;
  prevText = text;
  ignoreInput = false;
  document.getElementById('stat-chars').textContent = text.length;
}

function updateStats() {
  document.getElementById('stat-chars').textContent = editor.value.length;
  updateOfflineUI();
}

function escHtml(s) {
  return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}

// ── Boot ──────────────────────────────────────────────────────────────────────
connect();
fetchDoc();
</script>
</body>
</html>`
