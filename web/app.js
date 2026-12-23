const $ = (id) => document.getElementById(id);
const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const fmtTime = (s) => { if (!s) return "—"; const d = new Date(s); return isNaN(d) ? s : d.toLocaleString(); };
let STATUS = null, FILTER = { q: "", state: "ok", group: "" };

async function loadJson(path, fallback = null) {
  try { const r = await fetch(path, { cache: "no-store" }); if (!r.ok) throw new Error(r.status); return await r.json(); }
  catch (e) { console.warn(path, e); return fallback; }
}

function renderCards(rep, manifest) {
  const liveOK = (rep.live || []).filter((l) => l.ok).length;
  const feedsOK = (rep.feeds || []).filter((f) => !f.last_error && f.count > 0).length;
  const cards = [
    ["Total", rep.total, "tracked endpoints", ""],
    ["Verified", rep.alive, "published in configs", "ok"],
    ["Unverified", rep.unverified, "limited / transient", "warn"],
    ["Dead", rep.dead, "removed by failure streak", "bad"],
    ["Live TV", `${liveOK}/${(rep.live || []).length}`, "healthy playlists", liveOK > 0 ? "ok" : "warn"],
    ["Feeds", `${feedsOK}/${(rep.feeds || []).length}`, `region: ${rep.region || manifest?.region || "global"}`, feedsOK === (rep.feeds || []).length ? "ok" : "warn"],
  ];
  $("cards").innerHTML = cards.map(([label, value, hint, cls]) => `<div class="card ${cls}"><div class="label">${esc(label)}</div><div class="value">${esc(value)}</div><div class="hint">${esc(hint)}</div></div>`).join("");
}

function renderBuckets(manifest) {
  if (!manifest || !manifest.buckets) { $("buckets").innerHTML = `<div class="empty">manifest.json not available</div>`; return; }
  const raw = "https://raw.githubusercontent.com/looomix/TVbox-Configs/main/";
  $("buckets").innerHTML = manifest.buckets.map((b) => {
    const u = b.config_url || (raw + b.path + "tvbox.json");
    const rawLink = raw + b.path + "tvbox.json";
    const jsd = `https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/${b.path}tvbox.json`;
    return `<div class="bucket"><h3>${esc(b.name)}</h3><div class="meta">${b.count} verified sources · <code>${esc(b.path)}</code></div>
      <div class="links"><a class="btn" target="_blank" rel="noopener" href="${esc(rawLink)}">Raw</a><a class="btn" target="_blank" rel="noopener" href="${esc(jsd)}">jsDelivr</a><a class="btn" target="_blank" rel="noopener" href="${esc(u)}">Primary</a></div></div>`;
  }).join("");
}

function renderTrend(stats) {
  const pts = (stats?.points || []).slice(-90);
  if (!pts.length) { $("trend").innerHTML = `<div class="empty">No history yet</div>`; return; }
  const max = Math.max(...pts.map((p) => p.total || 1), 1);
  $("trend").innerHTML = pts.map((p) => {
    const total = p.total || 1;
    const ok = Math.max(0, Math.round((p.alive || 0) / max * 100));
    const warn = Math.round((p.unverified || 0) / max * 100);
    const bad = Math.max(1, Math.round((p.dead || 0) / max * 100));
    return `<div class="bar" title="${esc(p.date)} · alive ${p.alive}, unverified ${p.unverified}, dead ${p.dead}">
      <div class="seg ok" style="height:${ok}%"></div><div class="seg warn" style="height:${warn}%"></div><div class="seg bad" style="height:${bad}%"></div>
    </div>`;
  }).join("");
}

function renderGroups(rep) {
  const counts = {};
  for (const s of rep.sources || []) {
    if (!s.enabled || s.state !== "ok" || s.blacklisted) continue;
    counts[s.group || "其他"] = (counts[s.group || "其他"] || 0) + 1;
  }
  const rows = Object.entries(counts).sort((a, b) => b[1] - a[1]);
  const max = Math.max(...rows.map((r) => r[1]), 1);
  $("groups").innerHTML = rows.length ? rows.map(([g, n]) => `<div class="bar-row"><span>${esc(g)}</span><div class="bar-track"><div class="bar-fill" style="width:${n / max * 100}%"></div></div><span>${n}</span></div>`).join("") : `<div class="empty">No verified sources</div>`;
}

function renderRows() {
  if (!STATUS) return;
  const list = (STATUS.sources || []).filter((s) => {
    if (FILTER.state && s.state !== FILTER.state) return false;
    if (FILTER.group && s.group !== FILTER.group) return false;
    if (FILTER.q) {
      const hay = `${s.name} ${s.api} ${s.group} ${(s.tags || []).join(" ")}`.toLowerCase();
      if (!hay.includes(FILTER.q.toLowerCase())) return false;
    }
    return true;
  }).sort((a, b) => (a.priority || 9999) - (b.priority || 9999) || b.score - a.score);
  const limit = list.slice(0, 300);
  $("rows").innerHTML = limit.map((s, i) => `<tr>
    <td>${s.priority || "—"}</td>
    <td class="name-cell" title="${esc(s.api)}">${esc(s.name)}${s.pinned ? ' <span class="pill">pinned</span>' : ""}</td>
    <td>${esc(s.group)}${(s.tags || []).map((t) => `<span class="tag">#${esc(t)}</span>`).join("")}</td>
    <td><span class="pill ${esc(s.state)}">${esc(s.state)}</span>${s.reason ? ` <span class="muted">${esc(s.reason)}</span>` : ""}</td>
    <td>${s.latency_ms ? s.latency_ms + " ms" : "—"}</td>
    <td>${s.vods || "—"}</td>
    <td>${s.playable ? "yes" : (s.play_checked ? "no" : "—")}</td>
    <td>${s.score ? s.score.toFixed(1) : "—"}</td>
  </tr>`).join("") || `<tr><td colspan="8" class="empty">No sources match the current filter</td></tr>`;
  $("count").textContent = `Showing ${limit.length} of ${list.length} matching sources (${(STATUS.sources || []).length} total)`;
}

function renderChanges(cs) {
  if (!cs) { $("changes-panel").style.display = "none"; return; }
  const col = (title, arr) => `<div class="change-col"><h4>${esc(title)} (${arr?.length || 0})</h4><ul>${(arr || []).map((n) => `<li>${esc(n)}</li>`).join("") || "<li class='muted'>none</li>"}</ul></div>`;
  $("changes").innerHTML = col("Added", cs.added) + col("Recovered", cs.recovered) + col("Dropped", cs.dropped) + col("Removed", cs.removed);
}

async function main() {
  const [rep, stats, manifest, changes] = await Promise.all([
    loadJson("./api/status.json"), loadJson("./api/stats.json"), loadJson("./api/manifest.json"), loadJson("./api/changes.json", null),
  ]);
  if (!rep) { $("cards").innerHTML = `<div class="card bad"><div class="label">Error</div><div class="value">status.json unavailable</div></div>`; return; }
  STATUS = rep;
  $("updated").innerHTML = `Updated ${esc(fmtTime(rep.updated_at))}<br>Next update ${esc(fmtTime(rep.next_update_at))}`;
  renderCards(rep, manifest); renderBuckets(manifest); renderTrend(stats); renderGroups(rep); renderChanges(changes);
  const groups = [...new Set((rep.sources || []).map((s) => s.group).filter(Boolean))].sort();
  $("group").innerHTML = `<option value="">All groups</option>` + groups.map((g) => `<option>${esc(g)}</option>`).join("");
  $("q").addEventListener("input", (e) => { FILTER.q = e.target.value; renderRows(); });
  $("state").addEventListener("change", (e) => { FILTER.state = e.target.value; renderRows(); });
  $("group").addEventListener("change", (e) => { FILTER.group = e.target.value; renderRows(); });
  renderRows();
}
main();