const $ = (id) => document.getElementById(id);
const esc = (v) => String(v ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const fmtTime = (s) => { if (!s) return "—"; const d = new Date(s); return isNaN(d) ? s : d.toLocaleString(); };
const STATE_LABEL = { ok: "已验证", limited: "未验证", down: "失效", off: "已停用" };
let STATUS = null, FILTER = { q: "", state: "ok", group: "" };

async function loadJson(path, fallback = null) {
  try { const r = await fetch(path, { cache: "no-store" }); if (!r.ok) throw new Error(r.status); return await r.json(); }
  catch (e) { console.warn(path, e); return fallback; }
}

function renderCards(rep, manifest) {
  const liveOK = (rep.live || []).filter((l) => l.ok).length;
  const feedsOK = (rep.feeds || []).filter((f) => !f.last_error && f.count > 0).length;
  const cards = [
    ["总源数", rep.total, "已跟踪接口", ""],
    ["已验证", rep.alive, "已发布到配置", "ok"],
    ["未验证", rep.unverified, "受限 / 临时异常", "warn"],
    ["失效", rep.dead, "因连续失败被移除", "bad"],
    ["直播源", `${liveOK}/${(rep.live || []).length}`, "可用直播列表", liveOK > 0 ? "ok" : "warn"],
    ["上游 Feed", `${feedsOK}/${(rep.feeds || []).length}`, `运行区域：${rep.region || manifest?.region || "全球"}`, feedsOK === (rep.feeds || []).length ? "ok" : "warn"],
  ];
  $("cards").innerHTML = cards.map(([label, value, hint, cls]) => `<div class="card ${cls}"><div class="label">${esc(label)}</div><div class="value">${esc(value)}</div><div class="hint">${esc(hint)}</div></div>`).join("");
}

function parseRawURL(u) {
  const m = /^https:\/\/raw\.githubusercontent\.com\/([^/]+)\/([^/]+)\/([^/]+)\/(.+)$/.exec(u || "");
  return m ? { owner: m[1], repo: m[2], branch: m[3], path: m[4] } : null;
}

function renderBuckets(manifest) {
  if (!manifest || !manifest.buckets) { $("buckets").innerHTML = `<div class="empty">manifest.json 暂不可用</div>`; return; }
  $("buckets").innerHTML = manifest.buckets.map((b) => {
    const path = `${b.path || "api/"}tvbox.json`;
    const parsed = parseRawURL(b.config_url) || { owner: "looomix", repo: "TVbox-Configs", branch: "main", path };
    const rawLink = `https://raw.githubusercontent.com/${parsed.owner}/${parsed.repo}/${parsed.branch}/${parsed.path}`;
    const jsd = `https://gcore.jsdelivr.net/gh/${parsed.owner}/${parsed.repo}@${parsed.branch}/${parsed.path}`;
    const ghproxy = `https://gh-proxy.com/${rawLink}`;
    return `<div class="bucket"><h3>${esc(b.name)}</h3><div class="meta">${b.count} 个已验证源 · <code>${esc(b.path)}</code></div>
      <div class="links"><a class="btn" target="_blank" rel="noopener" href="${esc(ghproxy)}">gh-proxy</a><a class="btn" target="_blank" rel="noopener" href="${esc(rawLink)}">Raw</a><a class="btn" target="_blank" rel="noopener" href="${esc(jsd)}">jsDelivr</a></div></div>`;
  }).join("");
}

function renderTrend(stats) {
  const pts = (stats?.points || []).slice(-90);
  if (!pts.length) { $("trend").innerHTML = `<div class="empty">暂无历史数据</div>`; return; }
  const max = Math.max(...pts.map((p) => p.total || 1), 1);
  $("trend").innerHTML = pts.map((p) => {
    const ok = (p.alive || 0) > 0 ? Math.max(1, Math.round((p.alive || 0) / max * 100)) : 0;
    const warn = (p.unverified || 0) > 0 ? Math.max(1, Math.round((p.unverified || 0) / max * 100)) : 0;
    const bad = (p.dead || 0) > 0 ? Math.max(1, Math.round((p.dead || 0) / max * 100)) : 0;
    return `<div class="bar" title="${esc(p.date)} · 可用 ${p.alive}，未验证 ${p.unverified}，失效 ${p.dead}">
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
  $("groups").innerHTML = rows.length ? rows.map(([g, n]) => `<div class="bar-row"><span>${esc(g)}</span><div class="bar-track"><div class="bar-fill" style="width:${n / max * 100}%"></div></div><span>${n}</span></div>`).join("") : `<div class="empty">暂无已验证源</div>`;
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
  $("rows").innerHTML = limit.map((s) => `<tr>
    <td>${s.priority || "—"}</td>
    <td class="name-cell" title="${esc(s.api)}">${esc(s.name)}${s.pinned ? ' <span class="pill">置顶</span>' : ""}</td>
    <td>${esc(s.group)}${(s.tags || []).map((t) => `<span class="tag">#${esc(t)}</span>`).join("")}</td>
    <td><span class="pill ${esc(s.state)}">${esc(STATE_LABEL[s.state] || s.state)}</span>${s.reason ? ` <span class="muted">${esc(s.reason)}</span>` : ""}</td>
    <td>${s.latency_ms ? s.latency_ms + " 毫秒" : "—"}</td>
    <td>${s.vods || "—"}</td>
    <td>${s.playable ? "是" : (s.play_checked ? "否" : "—")}</td>
    <td>${s.score ? s.score.toFixed(1) : "—"}</td>
  </tr>`).join("") || `<tr><td colspan="8" class="empty">没有符合当前筛选条件的源</td></tr>`;
  $("count").textContent = `显示 ${limit.length} / 共 ${list.length} 个匹配源（总计 ${(STATUS.sources || []).length} 个）`;
}

function renderChanges(cs) {
  if (!cs) { $("changes-panel").style.display = "none"; return; }
  const col = (title, arr) => `<div class="change-col"><h4>${esc(title)} (${arr?.length || 0})</h4><ul>${(arr || []).map((n) => `<li>${esc(n)}</li>`).join("") || "<li class='muted'>无</li>"}</ul></div>`;
  $("changes").innerHTML = col("新增", cs.added) + col("恢复", cs.recovered) + col("失效", cs.dropped) + col("移除", cs.removed);
}

async function main() {
  const [rep, stats, manifest, changes] = await Promise.all([
    loadJson("./api/status.json"), loadJson("./api/stats.json"), loadJson("./api/manifest.json"), loadJson("./api/changes.json", null),
  ]);
  if (!rep) { $("cards").innerHTML = `<div class="card bad"><div class="label">加载失败</div><div class="value">status.json 不可用</div></div>`; return; }
  STATUS = rep;
  $("updated").innerHTML = `更新时间 ${esc(fmtTime(rep.updated_at))}<br>下次更新 ${esc(fmtTime(rep.next_update_at))}`;
  renderCards(rep, manifest); renderBuckets(manifest); renderTrend(stats); renderGroups(rep); renderChanges(changes);
  const groups = [...new Set((rep.sources || []).map((s) => s.group).filter(Boolean))].sort();
  $("group").innerHTML = `<option value="">全部分组</option>` + groups.map((g) => `<option>${esc(g)}</option>`).join("");
  $("q").addEventListener("input", (e) => { FILTER.q = e.target.value; renderRows(); });
  $("state").addEventListener("change", (e) => { FILTER.state = e.target.value; renderRows(); });
  $("group").addEventListener("change", (e) => { FILTER.group = e.target.value; renderRows(); });
  renderRows();
}
main();