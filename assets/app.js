/* TVbox-Configs admin page: view, add, import, test and delete video sources.
   Static page: reads the published json, writes through the GitHub contents api
   with a token the user stores locally in this browser. */
(function () {
  'use strict';

  // The page belongs to whoever serves it: <owner>.github.io/<repo>. Forking the
  // project needs no edit, the api calls and probe polling follow the fork.
  var FALLBACK = { owner: 'looomix', repo: 'TVbox-Configs' };

  function repoContext() {
    // custom domains cannot be derived from the url: set window.TVBOX_REPO before
    // the script tag instead of editing anything else
    var forced = window.TVBOX_REPO;
    if (forced && forced.owner && forced.repo) return { owner: forced.owner, repo: forced.repo };
    var host = (location.hostname || '').toLowerCase();
    var first = (location.pathname || '').replace(/^\/+/, '').split('/')[0];
    if (/\.github\.io$/.test(host) && first) {
      return { owner: host.replace(/\.github\.io$/, ''), repo: first };
    }
    return FALLBACK;
  }

  var CTX = repoContext();
  var OWNER = CTX.owner;
  var REPO = CTX.repo;
  var BRANCH = 'main';
  var API = 'https://api.github.com/repos/' + OWNER + '/' + REPO;
  var TOKEN_KEY = 'tvbox_configs_pat';
  // 写完仓库不自动跑云端生成：每次提交都触发一次 Actions 既费额度，
  // 也会让同一条改动排进好几个队列。这里只记「有待生成的改动」，
  // 由用户点「立即重新生成」或在下次定时任务里统一生成。
  var PENDING_KEY = 'tvbox_pending_publish';
  // Search keyword sent to CMS APIs. Must stay Chinese: probe servers expect a
  // real title, an English translation would return no results.
  var KEYWORD = '庆余年';
  var HIST_MAX = 8;

  var $ = function (sel) { return document.querySelector(sel); };

  /* ---------------- i18n ---------------- */
  // The dictionary lives in assets/i18n.js so the page can be translated by
  // editing one file. Keys are the original Chinese strings; English is the
  // only alternate language, everything else falls back to the original.
  var LANG_KEY = 'tvbox_configs_lang';
  var LANG = localStorage.getItem(LANG_KEY) === 'en' ? 'en' : 'zh';
  var DICT = (window.TVBOX_I18N && window.TVBOX_I18N.en) || {};

  function t(s) {
    return LANG === 'en' ? (DICT[s] || s) : s;
  }

  function applyLang() {
    document.documentElement.lang = LANG === 'en' ? 'en' : 'zh-CN';
    document.querySelectorAll('[data-i18n]').forEach(function (el) {
      el.textContent = t(el.getAttribute('data-i18n'));
    });
    document.querySelectorAll('[data-i18n-placeholder]').forEach(function (el) {
      el.placeholder = t(el.getAttribute('data-i18n-placeholder'));
    });
    document.querySelectorAll('[data-lang]').forEach(function (btn) {
      btn.classList.toggle('on', btn.getAttribute('data-lang') === LANG);
    });
  }

  var state = {
    token: localStorage.getItem(TOKEN_KEY) || '',
    pendingPublish: localStorage.getItem(PENDING_KEY) === '1',
    status: null,
    // id → status record. Built once per load instead of scanning the array
    // for every row (and again inside the sort), which was O(n²) per render.
    statusMap: {},
    groups: [],
    sources: [],
    sourcesLoaded: false,
    removed: [],
    counts: null,
    filters: { q: '', state: 'all', group: 'all' },
    results: {},
    pending: {},
    selected: {},
    editingId: null,
    meta: { stars: null, commitAt: null, update: null }
  };

  /* ---------------- helpers ---------------- */

  function esc(v) {
    return String(v == null ? '' : v).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }

  var toastTimer = null;
  function toast(msg) {
    var el = $('#toast');
    el.textContent = msg;
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { el.classList.remove('show'); }, 3000);
  }

  function fmtTime(iso) {
    if (!iso) return '—';
    var d = new Date(iso);
    if (isNaN(d.getTime())) return iso;
    var p = function (n) { return n < 10 ? '0' + n : '' + n; };
    return p(d.getMonth() + 1) + '-' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes());
  }

  function relTime(iso) {
    if (!iso) return '—';
    var diff = Date.now() - new Date(iso).getTime();
    if (isNaN(diff)) return '—';
    if (diff < 0) {
      var h = Math.round(-diff / 3600000);
      return h >= 24 ? Math.round(h / 24) + t(' 天后') : h + t(' 小时后');
    }
    if (diff < 3600000) return Math.max(1, Math.round(diff / 60000)) + t(' 分钟前');
    if (diff < 86400000) return Math.round(diff / 3600000) + t(' 小时前');
    return Math.round(diff / 86400000) + t(' 天前');
  }

  function authHeaders() {
    var h = { Accept: 'application/vnd.github+json' };
    if (state.token) h.Authorization = 'token ' + state.token;
    return h;
  }

  function getJSON(path) {
    var local = path + (path.indexOf('?') >= 0 ? '&' : '?') + 't=' + Date.now();
    function once(url) {
      // 冷启动时 CDN 首个请求可能超过 10 秒，超时就放弃这次尝试，避免整页卡在「正在加载」
      var ctl = window.AbortController ? new AbortController() : null;
      var timer = setTimeout(function () { if (ctl) ctl.abort(); }, 10000);
      return fetch(url, ctl ? { cache: 'no-store', signal: ctl.signal } : { cache: 'no-store' }).then(function (r) {
        if (!r.ok) throw new Error('HTTP ' + r.status);
        return r.json();
      }).then(function (d) {
        clearTimeout(timer);
        return d;
      }, function (e) {
        clearTimeout(timer);
        throw e;
      });
    }
    function grab(url) {
      return once(url).catch(function () { return once(url); });
    }
    var raw = 'https://raw.githubusercontent.com/' + OWNER + '/' + REPO + '/' + BRANCH + '/' + path;
    var proxy = 'https://ghproxy.net/' + raw;
    return grab(local).catch(function () { return grab(raw).catch(function () { return grab(proxy); }); });
  }

  function withParams(api) {
    var sep = api.indexOf('?') >= 0 ? '&' : '?';
    return api + sep + 'wd=' + encodeURIComponent(KEYWORD) + '&ac=detail';
  }

  function copyText(text, okMsg) {
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).then(function () { toast(okMsg || t('已复制')); }, function () { toast(t('复制失败，请手动选择')); });
      return;
    }
    var ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand('copy'); toast(okMsg || t('已复制')); } catch (e) { toast(t('复制失败')); }
    document.body.removeChild(ta);
  }

  /* ---------------- loading ---------------- */

  function loadStatus() {
    return getJSON('api/status.json').then(function (d) {
      state.status = d;
      indexStatus();
    }).catch(function () { state.status = null; state.statusMap = {}; });
  }

  function indexStatus() {
    var map = {};
    var list = (state.status && state.status.sources) || [];
    for (var i = 0; i < list.length; i++) map[list[i].id] = list[i];
    state.statusMap = map;
  }

  function loadSources() {
    return getJSON('sources/sources.json').then(function (d) {
      state.sources = (d && d.sources) || [];
      state.removed = (d && d.removed) || [];
      state.sourcesLoaded = true;
    }).catch(function () { state.sources = []; state.removed = []; state.sourcesLoaded = false; });
  }

  function defaultGroups() {
    var files = [
      { file: 'api/tvbox.json', label: t('TVBox / 影视仓 单仓配置（type 1）'), kind: 'config' },
      { file: 'api/moontv.json', label: t('MoonTV / LunaTV / KatelyaTV / DecoTV / MoonTVPlus 视频源'), kind: 'config' },
      { file: 'api/list.json', label: t('OuonnkiTV / KVideo / LibreTV 通用源清单'), kind: 'config' },
      { file: 'api/sources.txt', label: t('纯文本源清单（可粘贴导入）'), kind: 'text' },
      { file: 'api/tvbox.txt', label: t('TVBox / 影视仓 多仓 TXT 入口'), kind: 'text' },
      { file: 'api/healthy.json', label: t('可用源健康清单（脚本 / 看板用，勿填进客户端）'), kind: 'data' }
    ];
    return files.map(function (f) {
      var raw = 'https://raw.githubusercontent.com/' + OWNER + '/' + REPO + '/' + BRANCH + '/' + f.file;
      var ms = [
        { name: t('ghproxy 加速'), kind: 'primary', url: 'https://ghproxy.net/' + raw },
        { name: t('gh-proxy 加速'), kind: 'backup', url: 'https://gh-proxy.org/' + raw },
        { name: t('ghfast 加速'), kind: 'backup', url: 'https://ghfast.top/' + raw },
        { name: t('Raw 直连'), kind: 'backup', url: raw },
        { name: t('GitHub Pages 备用'), kind: 'backup', url: 'https://' + OWNER + '.github.io/' + REPO + '/' + f.file }
      ];
      return { file: f.file, label: f.label, kind: f.kind, primary: ms[0].url, mirrors: ms };
    });
  }

  function loadMirrors() {
    // 生成器只输出 raw / 代理 / Pages 三类线路；镜像文件缺字段时回退到内置地址。
    function clean(groups) {
      var valid = (groups || []).filter(function (g) {
        return g.primary && g.mirrors && g.mirrors.length;
      });
      return valid.length ? valid : defaultGroups();
    }
    return getJSON('api/mirror.json').then(function (d) {
      state.groups = clean(d && d.files);
    }).catch(function () { state.groups = defaultGroups(); });
  }

  /* ---------------- render ---------------- */

  function statusOf(id) {
    return state.statusMap[id] || null;
  }

  // 后端 reason 码 → 可读提示。用户能看到“为什么没通过”，而不是笼统的失效。
  var REASON_TEXT = {
    not_api: '返回内容不是视频接口',
    empty: '接口正常但没有内容',
    no_playable: '有结果但没有可播放链接',
    forbidden: '站点拒绝访问（403 或限流）',
    http_404: '接口不存在（404）',
    http_5xx: '站点服务器错误',
    timeout: '连接超时',
    dns: '域名无法解析',
    tls: '证书异常',
    conn: '连接被拒绝或中断',
    budget: '本次检测未完成',
    bad_url: '接口地址无效'
  };

  function reasonText(reason) {
    if (!reason) return '';
    var key = REASON_TEXT[reason];
    return key ? t(key) : String(reason);
  }

  // 四种对外状态：可用、未验证、失效、停用。
  // 停用是用户自己的选择，不是故障，必须和失效分开统计，否则「失效 N」会
  // 一直包含一批永远不会被探测的源。
  // enabled 取自源清单：刚添加的停用源还没有 status 记录，只看 status 会把
  // 它算成「未验证」，筛选「仅停用」也找不到它。
  function verdictOf(st, enabled) {
    if (enabled === false) return 'off';
    if (st && st.enabled === false) return 'off';
    if (!st || !st.state) return 'pending';
    if (st.state === 'ok') return 'ok';
    if (st.state === 'limited') return 'limited';
    if (st.state === 'off') return 'off';
    return 'dead';
  }

  function stateMeta(st, enabled) {
    var v = verdictOf(st, enabled);
    if (v === 'ok') return { cls: 'ok', label: t('可用') };
    if (v === 'limited' || v === 'pending') return { cls: 'warn', label: t('未验证') };
    if (v === 'off') return { cls: 'mute', label: t('停用') };
    return { cls: 'bad', label: t('失效') };
  }

  function groupOf(s) {
    var st = statusOf(s.id);
    // 分类是数据，必须返回原始中文值：返回翻译后的文本会让英文界面把
    // “General” 写进 sources.json，也会让下拉框选不中任何选项。
    return s.group || (st && st.group) || '综合';
  }

  function spark(history) {
    var items = (history || []).slice(-HIST_MAX);
    var pad = HIST_MAX - items.length;
    var out = '';
    for (var i = 0; i < pad; i++) out += '<span title="' + esc(t('无记录')) + '"></span>';
    items.forEach(function (c, idx) {
      var now = idx === items.length - 1 ? ' now' : '';
      out += '<span class="' + (c.ok ? 'on' : 'off') + now + '" title="' + esc((c.t || '').slice(0, 10)) + ' · ' + (c.ok ? t('通') : t('断')) + ' · ' + (c.ms || 0) + 'ms"></span>';
    });
    return '<span class="spark">' + out + '</span>';
  }

  function renderStats() {
    var st = state.status;
    // 以源清单为准：状态文件缺记录的源同样计入失效，保证计数与列表一致。
    // 只有清单读取失败时才退回状态文件；清单读到了空数组就是 0 条，
    // 不能拿旧状态把数字撑起来。status 没加载出来时保持 "—"。
    var srcs = state.sourcesLoaded ? state.sources : (st ? (st.sources || []) : []);
    var alive = 0, unverified = 0, dead = 0, off = 0;
    srcs.forEach(function (s) {
      var v = verdictOf(statusOf(s.id), s.enabled);
      if (v === 'ok') alive++;
      else if (v === 'limited' || v === 'pending') unverified++;
      else if (v === 'off') off++;
      else dead++;
    });
    // 徽章和统计行都读这一份数字，避免同一个页面出现两套口径。
    state.counts = st ? { alive: alive, unverified: unverified, dead: dead, off: off } : null;
    $('#pillAlive').textContent = t('可用 ') + (st ? alive : '—');
    $('#pillUnverified').textContent = t('未验证 ') + (st ? unverified : '—');
    $('#pillDead').textContent = t('失效 ') + (st ? dead : '—');
    var offPill = $('#pillDisabled');
    if (offPill) {
      offPill.textContent = t('停用 ') + off;
      offPill.hidden = !(st && off);
    }
    $('#pillTime').textContent = t('更新 ') + (st ? relTime(st.updated_at) : '—');
    $('#pillTime').title = st ? (t('上次 ') + fmtTime(st.updated_at) + t(' · 下次 ') + fmtTime(st.next_update_at) +
      t(' · 共 ') + srcs.length + t(' 条')) : '';
    var pill = $('#pillToken');
    pill.textContent = state.token ? t('🔑 可编辑') : t('🔑 只读模式');
    pill.classList.toggle('ok', !!state.token);
    renderBadges();
  }

  /* ---------------- status badges & summary ---------------- */

  function setBadge(id, value, cls) {
    var el = $('#' + id);
    if (!el) return;
    el.textContent = value;
    el.className = 'bdg-v' + (cls ? ' ' + cls : '');
  }

  function renderBadges() {
    var st = state.status;
    var c = state.counts;
    setBadge('bdgSites', c ? String(c.alive) : '—', 'blue');
    // 源清单是空的（用户删光了）就是 0，不能退回 status 里的旧总数。
    var sourceCount = state.sourcesLoaded ? state.sources.length : ((st && st.total) || 0);
    setBadge('bdgSources', c ? String(sourceCount) : '—', 'blue');
    var linkCount = state.groups.reduce(function (n, g) { return n + ((g.mirrors || []).length || 0); }, 0);
    setBadge('bdgLinks', linkCount ? String(linkCount) : '—', 'blue');

    var line = $('#statusLine');
    var probe = $('#probeLine');
    if (!st || !c) {
      if (line) line.textContent = t('正在读取运行状态…');
      if (probe) probe.textContent = t('正在读取探测结果…');
      return;
    }
    if (line) {
      line.textContent = t('每 ') + (st.interval_hours || 168) + t(' 小时自动更新 · 最后更新 ') + fmtTime(st.updated_at) +
        ' · ' + t('下次 ') + fmtTime(st.next_update_at);
    }
    if (probe) {
      // 停用源既不探测也不发布，分母只算真正参与检测的三类。
      var total = c.alive + c.unverified + c.dead;
      var rate = total ? Math.round(c.alive * 100 / total) : 0;
      probe.textContent = t('最近一次探测：') + c.alive + '/' + total + t(' 个源可用 (') + rate +
        t('%)，已剔除 ') + c.dead + t(' 个失效地址');
    }
  }

  function renderRepoMeta() {
    var m = state.meta;
    if (m.stars !== null) setBadge('bdgStars', String(m.stars));
    if (m.commitAt) setBadge('bdgCommit', relTime(m.commitAt));
    if (m.update) setBadge('bdgUpdate', m.update.label, m.update.cls);
  }

  // Public GitHub metadata: all endpoints are readable without a token.
  // A failure only leaves the badge as "—", it never blocks page rendering.
  function loadRepoMeta() {
    function meta(url, onData) {
      return fetch(url, { headers: authHeaders(), cache: 'no-store' })
        .then(function (r) { return r.ok ? r.json() : null; })
        .then(function (d) { if (d) onData(d); })
        .catch(function () { /* keep placeholder */ });
    }
    var starsLink = $('#bdgStarsLink');
    if (starsLink) starsLink.href = 'https://github.com/' + OWNER + '/' + REPO + '/stargazers';
    meta(API, function (d) {
      // 只有拿到真实数字才更新：限流或异常响应会把徽章写成 "undefined"。
      if (typeof d.stargazers_count === 'number') {
        state.meta.stars = d.stargazers_count;
        renderRepoMeta();
      }
    });
    meta(API + '/commits?per_page=1', function (d) {
      if (d && d[0]) {
        state.meta.commitAt = d[0].commit && d[0].commit.author && d[0].commit.author.date;
        renderRepoMeta();
      }
    });
    meta(API + '/actions/runs?per_page=1', function (d) {
      var run = d && d.workflow_runs && d.workflow_runs[0];
      if (!run) return;
      var ok = run.conclusion === 'success';
      state.meta.update = {
        label: ok ? 'passing' : (run.conclusion === 'failure' ? 'failing' : run.status),
        cls: ok ? 'green' : (run.conclusion === 'failure' ? 'red' : '')
      };
      renderRepoMeta();
    });
  }

  // primary URL of one published artifact, used by the copy buttons so a fork
  // gets its own links instead of the hardcoded upstream ones.
  function mirrorPrimary(file) {
    for (var i = 0; i < state.groups.length; i++) {
      if (state.groups[i].file === file) return state.groups[i].primary;
    }
    return '';
  }

  function renderMirrors() {
    $('#mirrorGroups').innerHTML = state.groups.map(function (g) {
      var others = (g.mirrors || []).filter(function (m) { return m.url !== g.primary; });
      var rows = others.map(function (m) {
        return '<div class="mirror">' +
          '<span class="tag">' + esc(t(m.name)) + '</span>' +
          '<span class="url" title="' + esc(m.url) + '">' + esc(m.url) + '</span>' +
          '<button class="btn tiny copy-url" data-url="' + esc(m.url) + '">' + esc(t('复制')) + '</button>' +
          '</div>';
      }).join('');
      return '<div class="mgroup">' +
        '<div class="mgroup-head">' +
        '<span class="mgroup-title">' + esc(t(g.label)) + '</span>' +
        '<span class="badge">' + (g.kind === 'text' ? t('文本') : (g.kind === 'data' ? t('数据') : t('配置'))) + '</span>' +
        '<button class="btn tiny primary copy-url" data-url="' + esc(g.primary) + '">' + esc(t('复制')) + '</button>' +
        '</div>' +
        '<div class="primary-url" title="' + esc(g.primary) + '">' + esc(g.primary) + '</div>' +
        (others.length ? '<details><summary>' + esc(t('其他 ')) + others.length + esc(t(' 条镜像')) + '</summary>' + rows + '</details>' : '') +
        '</div>';
    }).join('');
    var primary = $('#primaryUrl');
    if (primary) primary.textContent = mirrorPrimary('api/tvbox.json') || primary.textContent;
  }

  function renderGroups() {
    var groups = {};
    state.sources.forEach(function (s) { groups[groupOf(s)] = true; });
    var opts = ['all'].concat(Object.keys(groups).sort());
    // 当前选中的分类被删光时要退回「全部分类」，否则下拉框选不中任何
    // 选项，列表会一直空着，看起来像源全丢了。
    if (opts.indexOf(state.filters.group) < 0) state.filters.group = 'all';
    $('#filterGroup').innerHTML = opts.map(function (g) {
      return '<option value="' + esc(g) + '">' + (g === 'all' ? t('全部分类') : esc(t(g))) + '</option>';
    }).join('');
    $('#filterGroup').value = state.filters.group;
  }

  function visibleSources() {
    var q = state.filters.q.toLowerCase();
    var fs = state.filters.state;
    return state.sources.filter(function (s) {
      var st = statusOf(s.id);
      if (q && (s.name + ' ' + s.api).toLowerCase().indexOf(q) < 0) return false;
      if (state.filters.group !== 'all' && groupOf(s) !== state.filters.group) return false;
      if (fs === 'all') return true;
      var v = verdictOf(st, s.enabled);
      if (fs === 'alive') return v === 'ok';
      if (fs === 'unverified') return v === 'limited' || v === 'pending';
      if (fs === 'down') return v === 'dead';
      if (fs === 'off') return v === 'off';
      // 可搜索是可用源的子集：只有探测到关键词结果才为真。
      if (fs === 'searchable') return v === 'ok' && !!st.searchable;
      return true;
    }).sort(function (a, b) {
      // 先按状态分组：可用 → 未验证 → 失效 → 停用。
      // 组内再按延迟从低到高，最后按名称，保证顺序稳定。
      var sa = statusOf(a.id);
      var sb = statusOf(b.id);
      var ra = statusRank(sa, a.enabled);
      var rb = statusRank(sb, b.enabled);
      if (ra !== rb) return ra - rb;
      var la = latencyOf(sa);
      var lb = latencyOf(sb);
      if (la !== lb) return la - lb;
      return a.name.localeCompare(b.name, 'zh-Hans-CN');
    });
  }

  function latencyOf(st) {
    if (st && st.enabled && (st.state === 'ok' || st.state === 'limited') &&
        typeof st.latency_ms === 'number' && st.latency_ms > 0) return st.latency_ms;
    return Infinity;
  }

  function statusRank(st, enabled) {
    // 0 = 可用，1 = 未验证（含尚未检测），2 = 失效，3 = 停用：停用沉到最底。
    var v = verdictOf(st, enabled);
    if (v === 'ok') return 0;
    if (v === 'limited' || v === 'pending') return 1;
    if (v === 'off') return 3;
    return 2;
  }

  function renderRows() {
    var list = visibleSources();
    var st = state.status;
    $('#listCount').textContent = t('共 ') + state.sources.length + t(' 个 · 显示 ') + list.length;
    if (!state.sources.length) {
      $('#listHint').textContent = t('还没有源：点「＋ 新增源」逐条添加，或在上方整行粘贴多个接口地址批量导入。');
    } else if (st) {
      $('#listHint').textContent = t('自动抓取 ') + (st.from_feed || 0) + t(' 条 · 去重 ') + (st.deduped || 0) + t(' 条 · 列表按可用、未验证、失效、停用排序，同状态内延迟从低到高；只有可用源才会写进订阅；「改」需要令牌。');
    } else {
      $('#listHint').textContent = t('点击接口地址可复制；「改」需要令牌。');
    }
    $('#rows').innerHTML = list.map(function (s) {
      var st2 = statusOf(s.id);
      var meta = stateMeta(st2, s.enabled);
      // 只有可用/未验证才是有意义的响应速度；失效不再显示探测耗时。
      var lat = (st2 && st2.enabled && (st2.state === 'ok' || st2.state === 'limited') && st2.latency_ms > 0)
        ? st2.latency_ms + ' ms' : '—';
      var res = state.results[s.id];
      var pending = state.pending[s.id];
      var stateLabel = pending ? t('检测中')
        : res ? (res.ok ? t('可用 ') + res.vods + t(' 条') : (res.state === 'limited' ? t('未验证') : t('失效')))
          : meta.label;
      var stateCls = pending ? 'warn'
        : res ? (res.ok ? 'ok' : (res.state === 'limited' ? 'warn' : 'bad')) : meta.cls;
      // 悬停显示原因：能区分“真失效”和“探测端到不了”。
      var hint = res && !res.ok ? (res.reason ? reasonText(res.reason) : (res.note || '')) : reasonText(st2 && st2.reason);
      var verdict = verdictOf(st2, s.enabled);
      if (!hint && verdict === 'off') hint = t('已停用：不参与探测，也不会写进订阅');
      if (!hint && verdict === 'pending') hint = t('尚未检测：点「立即重新生成」后才会验证并发布');
      // 连续失败是「即将掉出订阅」的早期信号，比单次状态更有用。
      if (verdict !== 'ok' && st2 && st2.streak >= 3) {
        hint = (hint ? hint + ' · ' : '') + t('连续失败 ') + st2.streak + t(' 次');
      }
      var auto = s.origin === 'feed';
      var checked = state.selected[s.id] ? ' checked' : '';
      return '<div class="row grid-cols" data-id="' + esc(s.id) + '">' +
        '<div class="c-check"><input type="checkbox" data-sel="' + esc(s.id) + '"' + checked +
        ' aria-label="' + esc(t('选择')) + ' ' + esc(s.name) + '"></div>' +
        '<div class="name-cell"><div class="n"><span class="txt" title="' + esc(s.name) + '">' + esc(s.name) + '</span>' +
        (auto ? '<span class="badge on">' + esc(t('自动')) + '</span>' : '') +
        (st2 && st2.searchable && verdictOf(st2, s.enabled) === 'ok' ? '<span class="badge on" title="' + esc(t('该源支持关键词搜索')) + '">' + esc(t('可搜')) + '</span>' : '') +
        '</div></div>' +
        '<div class="api-cell" data-act="copy" data-url="' + esc(s.api) + '" title="' + esc(t('点击复制：')) + esc(s.api) + '">' + esc(s.api) + '</div>' +
        '<div><span class="badge">' + esc(t(groupOf(s))) + '</span></div>' +
        '<div class="c-state"><span class="dot ' + stateCls + '"' + (hint ? ' title="' + esc(hint) + '"' : '') + '><i></i>' + esc(stateLabel) +
          '</span></div>' +
        '<div class="c-lat">' + lat + '</div>' +
        '<div class="c-spark">' + spark(st2 && st2.history) + '</div>' +
        '<div class="ops">' +
        '<button class="btn tiny" data-act="test">' + esc(t('测试')) + '</button>' +
        '<button class="btn tiny" data-act="edit">' + esc(t('改')) + '</button>' +
        '<button class="btn tiny" data-act="del">' + esc(t('删')) + '</button>' +
        '</div></div>';
    }).join('');
    syncSelection();
  }

  /* ---------------- batch delete ---------------- */

  // 源清单被删空时，把一次性导入队列也清空：否则后台下次更新会按旧订阅
  // 把刚删掉的源重新抓回来。返回是否真的清空过，供提示使用。
  function clearFeedsIfEmpty(remaining) {
    if (remaining > 0) return Promise.resolve(false);
    return ghGetFile('sources/feeds.json').then(function (res) {
      var doc = res.doc;
      if (!doc || !doc.feeds || !doc.feeds.length) return false;
      var empty = { version: doc.version || 1, feeds: [] };
      return ghPutFile('sources/feeds.json', JSON.stringify(empty, null, 2) + '\n', res.sha, 'chore: 源已删空，清空源库订阅')
        .then(function () { return true; });
    });
  }

  function selectedIds() {
    var live = {};
    state.sources.forEach(function (s) { live[s.id] = true; });
    return Object.keys(state.selected).filter(function (id) {
      if (live[id]) return true;
      delete state.selected[id];
      return false;
    });
  }

  function syncSelection() {
    var n = selectedIds().length;
    var box = $('#btnBatchDel');
    if (!box) return;
    $('#selCount').textContent = n ? String(n) : '0';
    box.disabled = n === 0;
    var on = $('#btnBatchOn');
    var off = $('#btnBatchOff');
    if (on) on.disabled = n === 0;
    if (off) off.disabled = n === 0;
    var all = $('#checkAll');
    if (all) {
      var rows = document.querySelectorAll('#rows [data-sel]');
      var checked = document.querySelectorAll('#rows [data-sel]:checked');
      all.checked = rows.length > 0 && rows.length === checked.length;
      all.indeterminate = checked.length > 0 && checked.length < rows.length;
    }
  }

  function batchDelete() {
    var ids = selectedIds();
    if (!ids.length) return;
    if (!state.token) { openToken(); return; }
    var names = ids.map(function (id) {
      var hit = state.sources.filter(function (s) { return s.id === id; })[0];
      return hit ? hit.name : id;
    });
    if (!confirm(t('确定删除选中的 ') + ids.length + t(' 个源？\n') + names.slice(0, 6).join('、') + (ids.length > 6 ? t(' 等') : '') + t('\n删除后会同步更新订阅配置。'))) return;
    var drop = {};
    ids.forEach(function (id) { drop[id] = true; });
    $('#btnBatchDel').disabled = true;
    ghGetFile('sources/sources.json').then(function (res) {
      var doc = res.doc || {};
      doc.removed = doc.removed || [];
      state.sources.forEach(function (s) {
        if (s.id && drop[s.id]) {
          var key = apiKey(s.api);
          if (doc.removed.indexOf(key) < 0) doc.removed.push(key);
        }
      });
      doc.sources = (doc.sources || []).filter(function (s) { return !drop[s.id]; });
      doc.updated_at = new Date().toISOString().slice(0, 10);
      var text = JSON.stringify(doc, null, 2) + '\n';
      return ghPutFile('sources/sources.json', text, res.sha, 'chore: 批量删除 ' + ids.length + t(' 个视频源')).then(function () {
        state.sources = doc.sources;
        state.removed = doc.removed || [];
        ids.forEach(function (id) { delete state.results[id]; delete state.pending[id]; });
        state.selected = {};
        markPending();
        return clearFeedsIfEmpty(doc.sources.length).then(function (cleared) { return { cleared: cleared }; });
      }).then(function (out) {
        renderAll();
        toast(t('已删除 ') + ids.length + t(' 个源') + (out.cleared ? t('，已清空源库订阅') : '') +
          t('，点「立即重新生成」后同步到订阅'));
      });
    }).catch(function (err) {
      renderAll();
      toast(err.message || t('批量删除失败'));
    });
  }

  // 批量启用 / 停用：停用只是把 enabled 置 false，源和删除黑名单都不动，
  // 以后想恢复直接再启用即可，不需要重新导入。
  function setEnabled(ids, enabled) {
    if (!state.token) { openToken(); return; }
    if (!ids.length) return;
    var set = {};
    ids.forEach(function (id) { set[id] = true; });
    ghGetFile('sources/sources.json').then(function (res) {
      var doc = res.doc || {};
      var list = doc.sources || [];
      var n = 0;
      list.forEach(function (s) {
        if (!set[s.id] || s.enabled === enabled) return;
        s.enabled = enabled;
        n++;
      });
      if (!n) { toast(t('所选源已是该状态')); return null; }
      doc.updated_at = new Date().toISOString().slice(0, 10);
      var text = JSON.stringify(doc, null, 2) + '\n';
      var msg = (enabled ? 'chore: 启用 ' : 'chore: 停用 ') + n + t(' 个视频源');
      return ghPutFile('sources/sources.json', text, res.sha, msg).then(function () {
        state.sources = list;
        state.selected = {};
        // 本地状态里的 enabled 也要跟着变，否则刷新前还会显示旧状态。
        ids.forEach(function (id) {
          var st = state.statusMap[id];
          if (st) st.enabled = enabled;
        });
        markPending();
        renderAll();
        toast((enabled ? t('已启用 ') : t('已停用 ')) + n + t(' 个源，点「立即重新生成」后生效'));
      });
    }).catch(function (err) { toast(err.message || t('操作失败')); });
  }

  function copyVisible() {
    var list = visibleSources();
    if (!list.length) { toast(t('当前筛选结果为空')); return; }
    copyText(list.map(function (s) { return s.name + '|' + s.api; }).join('\n'),
      t('已复制 ') + list.length + t(' 条清单'));
  }

  function renderRemoved() {
    var n = (state.removed || []).length;
    $('#removedInfo').textContent = t('删除记录 ') + n + t(' 条') + (n ? t('（屏蔽源库重新抓回）') : '');
    $('#btnRestore').disabled = !n;
    $('#btnClearRemoved').disabled = !n;
  }

  function renderAll() {
    renderStats();
    renderRepoMeta();
    renderMirrors();
    renderGroups();
    renderRows();
    renderRemoved();
    renderPending();
  }

  /* ---------------- probing: cloud workflow first ---------------- */

  var PROBE_FILE = 'https://raw.githubusercontent.com/' + OWNER + '/' + REPO + '/' + BRANCH + '/api/probe.json';

  function deadline(ms) {
    if (typeof AbortSignal !== 'undefined' && AbortSignal.timeout) return AbortSignal.timeout(ms);
    return undefined;
  }

  function quickProbe(api) {
    var url = withParams(api);
    var t0 = performance.now();
    return fetch(url, { cache: 'no-store', signal: deadline(4000) }).then(function (r) {
      if (r.status !== 200) throw new Error('HTTP ' + r.status);
      return r.text().then(function (txt) {
        var ms = Math.round(performance.now() - t0);
        var j = null;
        try { j = JSON.parse(txt); } catch (e) { j = null; }
        // 只有真正的 list 数组才算通过：能解析成 JSON 的错误响应（{"code":0,
        // "msg":"…"}）不能当成可用，否则本机测试会给源打上假阳性。
        if (!j || !Array.isArray(j.list)) {
          return { ok: false, ms: ms, vods: 0, via: t('直连'), state: 'limited', reason: 'not_api', note: t('返回内容不是标准 CMS JSON') };
        }
        return { ok: j.list.length > 0, ms: ms, vods: j.list.length, via: t('直连'), state: j.list.length ? 'ok' : 'limited', reason: j.list.length ? '' : 'empty' };
      });
    }).catch(function () {
      // 浏览器跨域失败只说明本机取不到，不能据此判定源失效。
      return { ok: false, ms: Math.round(performance.now() - t0), vods: 0, via: t('直连'), state: 'limited', reason: 'conn', note: t('跨域或网络受限') };
    });
  }

  function dispatchProbe(api) {
    return fetch(API + '/actions/workflows/probe.yml/dispatches', {
      method: 'POST',
      headers: Object.assign({ 'Content-Type': 'application/json' }, authHeaders()),
      body: JSON.stringify({ ref: BRANCH, inputs: { url: api } })
    }).then(function (r) {
      if (r.status !== 204) throw new Error(t('云端检测无法触发（HTTP ') + r.status + t('），请确认令牌含 Actions 权限'));
    });
  }

  function cloudProbe(api, onProgress) {
    var started = Date.now();
    return dispatchProbe(api).then(function () {
      return new Promise(function (resolve, reject) {
        var tries = 0;
        function poll() {
          tries++;
          if (tries > 22) { reject(new Error(t('云端检测超时，可稍后在列表里看结果'))); return; }
          setTimeout(function () {
            fetch(PROBE_FILE + '?t=' + Date.now(), { cache: 'no-store' })
              .then(function (r) { return r.ok ? r.json() : null; })
              .then(function (d) {
                if (d && d.url === api && new Date(d.checked_at).getTime() >= started - 2000) { resolve(d); return; }
                if (onProgress) onProgress(t('云端检测中…'));
                poll();
              })
              .catch(function () { poll(); });
          }, tries === 1 ? 12000 : 6500);
        }
        poll();
      });
    });
  }

  function runProbe(api, onProgress) {
    if (state.token) {
      if (onProgress) onProgress(t('云端检测中…（约 1 分钟）'));
      return cloudProbe(api, onProgress).then(function (d) {
        return { ok: d.state === 'ok', ms: d.latency_ms, vods: d.vods, via: t('云端'), state: d.state, reason: d.reason };
      }).catch(function (err) {
        if (onProgress) onProgress(t('云端不可用，改用本机浏览器…'));
        return quickProbe(api).then(function (quick) {
          quick.note = (quick.note || '') + '；' + (err.message || err);
          return quick;
        });
      });
    }
    if (onProgress) onProgress(t('检测中…（未设置令牌，只能用本机浏览器）'));
    return quickProbe(api).then(function (quick) {
      if (!quick.ok) quick.note = t('未设置令牌，无法云端检测（多数采集接口不带 CORS 头）');
      return quick;
    });
  }

  function testRow(id, api) {
    state.pending[id] = true;
    renderRows();
    return runProbe(api).then(function (res) {
      delete state.pending[id];
      state.results[id] = res;
      renderRows();
      toast(res.ok
        ? (t('可用，返回 ') + res.vods + t(' 条 · ') + res.ms + ' ms · ' + res.via)
        : ((res.state === 'limited' ? t('未验证：') : t('失效：')) +
           (res.reason ? reasonText(res.reason) : (res.note || res.via))));
      return res;
    }, function (err) {
      delete state.pending[id];
      renderRows();
      toast(t('检测失败：') + (err.message || err));
    });
  }

  /* ---------------- github writes ---------------- */

  function decodeContent(b64) {
    var bin = atob(b64.replace(/\s/g, ''));
    var bytes = new Uint8Array(bin.length);
    for (var i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    return new TextDecoder('utf-8').decode(bytes);
  }

  function encodeContent(text) {
    var bytes = new TextEncoder().encode(text);
    var bin = '';
    for (var i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
    return btoa(bin);
  }

  function ghGetFile(path) {
    return fetch(API + '/contents/' + path + '?ref=' + BRANCH, { headers: authHeaders(), cache: 'no-store' })
      .then(function (r) {
        if (r.status === 401) throw new Error(t('令牌无效，请重新设置'));
        if (r.status === 404) return { sha: '', doc: null };
        if (!r.ok) throw new Error(t('读取仓库失败（HTTP ') + r.status + '）');
        return r.json();
      })
      .then(function (d) {
        if (!d || !d.content) return { sha: (d && d.sha) || '', doc: null };
        var text = decodeContent(d.content);
        return { sha: d.sha, doc: JSON.parse(text) };
      });
  }

  function ghPutFile(path, text, sha, message) {
    var body = { message: message, content: encodeContent(text), branch: BRANCH };
    if (sha) body.sha = sha;
    return fetch(API + '/contents/' + path, {
      method: 'PUT',
      headers: Object.assign({ 'Content-Type': 'application/json' }, authHeaders()),
      body: JSON.stringify(body)
    }).then(function (r) {
      if (r.status === 409) throw new Error(t('仓库刚被更新，请刷新页面后重试'));
      if (!r.ok) return r.json().then(function (d) { throw new Error((d && d.message) || (t('写入失败 HTTP ') + r.status)); });
      return r.json();
    });
  }

  function dispatchWorkflow() {
    if (!state.token) return Promise.resolve(false);
    var inputs = { force: 'true' };
    return fetch(API + '/actions/workflows/update.yml/dispatches', {
      method: 'POST',
      headers: Object.assign({ 'Content-Type': 'application/json' }, authHeaders()),
      body: JSON.stringify({ ref: BRANCH, inputs: inputs })
    }).then(function (r) {
      var ok = r.status === 204;
      if (ok) clearPending();
      return ok;
    }).catch(function () { return false; });
  }

  /* ---------------- pending publish ---------------- */
  // 只写仓库、不跑工作流：改动先挂在本地，等用户点「立即重新生成」或
  // 下一次定时任务统一生成一次，避免每提交一次就多跑一个 Actions。

  function markPending() {
    state.pendingPublish = true;
    try { localStorage.setItem(PENDING_KEY, '1'); } catch (e) { /* 隐私模式下忽略 */ }
    renderPending();
  }

  function clearPending() {
    if (!state.pendingPublish) return;
    state.pendingPublish = false;
    try { localStorage.removeItem(PENDING_KEY); } catch (e) { /* 同上 */ }
    renderPending();
  }

  function renderPending() {
    var el = $('#pendingFlag');
    if (el) el.hidden = !state.pendingPublish;
    var btn = $('#btnDispatch');
    if (btn) btn.classList.toggle('primary', !!state.pendingPublish);
  }

  // clearRemoved drops the deleted-endpoint blocklist. Neither path runs a
  // workflow: like every other write it only marks a pending publish.
  function clearRemoved(restore) {
    if (!state.token) { openToken(); return; }
    var n = (state.removed || []).length;
    if (!n) return;
    var msg = restore
      ? t('恢复被删源？会清空 ') + n + t(' 条删除记录，源库里的条目会回来（手动删掉的、源库也没有的例外）。')
      : t('清空 ') + n + t(' 条删除记录？只解除屏蔽，不改动现有源。');
    if (!confirm(msg)) return;
    $('#btnRestore').disabled = true;
    $('#btnClearRemoved').disabled = true;
    ghGetFile('sources/sources.json').then(function (res) {
      var doc = res.doc || {};
      doc.removed = [];
      var text = JSON.stringify(doc, null, 2) + '\n';
      return ghPutFile('sources/sources.json', text, res.sha, restore ? 'feat: 恢复被删源' : 'chore: 清空删除记录')
        .then(function () {
          state.removed = [];
          markPending();
          renderRemoved();
          toast(restore ? t('已清空删除记录，点「立即重新生成」后重新抓取') : t('已清空删除记录，点「立即重新生成」后生效'));
        });
    }).catch(function (err) {
      renderRemoved();
      toast(err.message || t('操作失败'));
    });
  }

  function saveSource(payload) {
    if (!state.token) {
      openToken();
      return Promise.reject(new Error(t('请先设置访问令牌')));
    }
    return ghGetFile('sources/sources.json').then(function (res) {
      var doc = res.doc || {};
      var list = doc.sources || (doc.sources = []);
      if (doc.removed && doc.removed.length) {
        var key = apiKey(payload.api);
        doc.removed = doc.removed.filter(function (k) { return k !== key; });
        state.removed = doc.removed;
      }
      var idx = -1;
      for (var i = 0; i < list.length; i++) if (list[i].id === payload.id) { idx = i; break; }
      if (idx >= 0) list[idx] = Object.assign({}, list[idx], payload);
      else list.push(payload);
      if (!doc.version) doc.version = 1;
      doc.updated_at = new Date().toISOString().slice(0, 10);
      var text = JSON.stringify(doc, null, 2) + '\n';
      var msg = (idx >= 0 ? 'chore: 更新视频源 ' : 'feat: 新增视频源 ') + payload.name;
      return ghPutFile('sources/sources.json', text, res.sha, msg).then(function () {
        state.sources = list;
        markPending();
        renderAll();
        toast(idx >= 0 ? t('已保存，点「立即重新生成」或等下次自动更新生效')
          : t('已新增，点「立即重新生成」验证并发布'));
      });
    });
  }

  function deleteSource(id) {
    if (!state.token) { openToken(); return Promise.reject(new Error(t('请先设置访问令牌'))); }
    return ghGetFile('sources/sources.json').then(function (res) {
      var doc = res.doc || {};
      var name = '';
      doc.sources = (doc.sources || []).filter(function (s) {
        if (s.id === id) { name = s.name; return false; }
        return true;
      });
      var hit = state.sources.filter(function (s) { return s.id === id; })[0];
      if (hit) {
        doc.removed = doc.removed || [];
        if (doc.removed.indexOf(apiKey(hit.api)) < 0) doc.removed.push(apiKey(hit.api));
      }
      doc.updated_at = new Date().toISOString().slice(0, 10);
      var text = JSON.stringify(doc, null, 2) + '\n';
      return ghPutFile('sources/sources.json', text, res.sha, 'chore: 删除视频源 ' + (name || id)).then(function () {
        state.sources = doc.sources;
        state.removed = doc.removed || [];
        delete state.results[id];
        markPending();
        return clearFeedsIfEmpty(doc.sources.length).then(function (cleared) {
          renderAll();
          toast(t('已删除') + (cleared ? t('，已清空源库订阅') : '') + t('，点「立即重新生成」后同步到订阅'));
        });
      });
    });
  }

  function addInterfaces(lines) {
    if (!state.token) { openToken(); return; }
    var known = {};
    state.sources.forEach(function (s) { known[apiKey(s.api)] = true; });
    var fresh = [], dup = 0;
    lines.forEach(function (api) {
      var key = apiKey(api);
      if (known[key]) { dup++; return; }
      known[key] = true;
      fresh.push({
        id: stableId(api),
        name: hostKey(api),
        api: api,
        group: '综合',
        note: '',
        enabled: true,
        origin: 'manual',
        added_at: new Date().toISOString().slice(0, 10)
      });
    });
    if (!fresh.length) { toast(dup ? (t('这些接口都已存在（') + dup + t(' 个重复）')) : t('没有可用的接口地址')); return; }
    ghGetFile('sources/sources.json').then(function (res) {
      var doc = res.doc || {};
      var list = doc.sources || (doc.sources = []);
      var keys = {};
      fresh.forEach(function (f) { keys[apiKey(f.api)] = true; });
      var unblocked = 0;
      if (doc.removed && doc.removed.length) {
        var before = doc.removed.length;
        doc.removed = doc.removed.filter(function (k) { return !keys[k]; });
        unblocked = before - doc.removed.length;
        state.removed = doc.removed;
      }
      var exist = {};
      var existKey = {};
      list.forEach(function (s) { exist[s.id] = true; existKey[apiKey(s.api)] = true; });
      var added = 0;
      fresh.forEach(function (f) {
        // 页面里的清单可能比仓库旧：仓库已有的同一条接口不能再加一遍，
        // 否则要等云端去重才消失。
        if (existKey[apiKey(f.api)]) return;
        var id = f.id;
        while (exist[id]) id = id + '-' + Math.random().toString(36).slice(2, 4);
        exist[id] = true;
        existKey[apiKey(f.api)] = true;
        f.id = id;
        list.push(f);
        added++;
      });
      if (!added && !unblocked) {
        toast(t('这些接口都已存在，无需重复添加'));
        return null;
      }
      if (!doc.version) doc.version = 1;
      doc.updated_at = new Date().toISOString().slice(0, 10);
      var text = JSON.stringify(doc, null, 2) + '\n';
      return ghPutFile('sources/sources.json', text, res.sha, 'feat: 新增 ' + added + t(' 个视频接口')).then(function () {
        state.sources = list;
        markPending();
        renderAll();
        toast(t('已加入 ') + added + t(' 个接口') + (dup ? t('（跳过 ') + dup + t(' 个重复）') : '') +
          t('，点「立即重新生成」验证并发布'));
      });
    }).catch(function (err) { toast(err.message || t('写入失败')); });
  }

  /* same key the generator uses, so deletions survive the next feed merge */
  // must stay in sync with gen.NormalizeAPI on the server
  // 与后端 PathKey 同口径：参数键连同它的值一起跳过，所以
  // /api.php/provide/vod、/provide/vod/from/x、/provide/vod/from/x/at/json 都算同一条
  var API_PATH_NOISE = { 'api.php': 1, 'index.php': 1, at: 1, from: 1, xml: 1, json: 1, ac: 1, wd: 1, pg: 1, p: 1, t: 1, h: 1, ids: 1, page: 1 };
  var API_PATH_PARAMS = { at: 1, from: 1, ac: 1, wd: 1, pg: 1, p: 1, t: 1, h: 1, ids: 1, page: 1 };

  function pathKey(rawPath) {
    var segs = String(rawPath || '').toLowerCase().replace(/^\/+|\/+$/g, '').split('/');
    var kept = [];
    for (var i = 0; i < segs.length; i++) {
      var seg = segs[i];
      if (!seg || API_PATH_NOISE[seg]) {
        if (API_PATH_PARAMS[seg]) i++;
        continue;
      }
      kept.push(seg);
      if (kept.length === 3) break;
    }
    return kept.join('/');
  }

  function apiKey(raw) {
    try {
      var u = new URL(raw);
      var host = u.hostname.toLowerCase().replace(/^www\./, '');
      var target = u.searchParams.get('url');
      if (target) {
        try {
          var t = new URL(target);
          var th = t.hostname.toLowerCase().replace(/^www\./, '');
          var pk = pathKey(t.pathname);
          return host + '|' + th + (pk ? '/' + pk : '');
        } catch (e) { /* keep host only */ }
      }
      var pk2 = pathKey(u.pathname);
      return pk2 ? host + '/' + pk2 : host;
    } catch (e) {
      return String(raw).toLowerCase();
    }
  }

  function hostKey(url) {
    var h = '';
    try { h = new URL(url).hostname.toLowerCase().replace(/^www\./, ''); } catch (e) { h = url.toLowerCase(); }
    return h;
  }

  function hostOf(url) {
    try { return new URL(url).hostname.replace(/^www\./, ''); } catch (e) { return url; }
  }

  // setFeeds enables all given list urls in one write and drops junk entries
  // (a feed entry must be one plain http(s) link, never a glued blob).
  function setFeeds(urls) {
    if (!state.token) { openToken(); return; }
    ghGetFile('sources/feeds.json').then(function (res) {
      var doc = res.doc || { version: 1, feeds: [] };
      var feeds = doc.feeds || (doc.feeds = []);
      var seen = {};
      var clean = [];
      feeds.filter(function (f) { return validFeedUrl(f.url); }).forEach(function (f) {
        var k = feedKey(f.url);
        if (seen[k]) return;
        seen[k] = true;
        clean.push(f);
      });
      urls.forEach(function (u) {
        var k = feedKey(u);
        if (seen[k]) {
          for (var i = 0; i < clean.length; i++) if (feedKey(clean[i].url) === k) { clean[i].enabled = true; break; }
          return;
        }
        seen[k] = true;
        clean.push({ name: hostOf(u), url: u, enabled: true });
      });
      doc.feeds = clean;
      var text = JSON.stringify(doc, null, 2) + '\n';
      return ghPutFile('sources/feeds.json', text, res.sha, 'feat: 导入源库 ' + urls.length + t(' 个')).then(function () {
        markPending();
        toast(t('已保存 ') + urls.length + t(' 个源库，点「立即重新生成」后抓取'));
      });
    }).catch(function (err) {
      toast(err.message || t('操作失败'));
    });
  }

  // 与后端 fetchFeeds / consumeFeeds 完全同口径：去首尾空白 + 去尾斜杠。
  // 大小写、www、query 都保留，避免把 ?url= 不同的代理源误合并成一条。
  function feedKey(raw) {
    return String(raw || '').trim().replace(/\/+$/, '');
  }

  function validFeedUrl(u) {
    return /^https?:\/\/[^\s,，、]+$/i.test(String(u || '').trim());
  }

  // splitUrls pulls every link out of a pasted block, even when links are glued
  // together without a separator.
  function splitUrls(raw) {
    var out = [];
    raw.split(/[\n,，、;；]+/).forEach(function (chunk) {
      chunk.split(/(?=https?:\/\/)/i).forEach(function (part) {
        part = part.trim();
        if (/^https?:\/\/\S+$/i.test(part)) out.push(part);
      });
    });
    return out;
  }


  var refreshTimer = null;
  function scheduleRefresh() {
    clearTimeout(refreshTimer);
    refreshTimer = setTimeout(function () {
      Promise.all([loadStatus(), loadSources(), loadMirrors()]).then(renderAll);
    }, 100000);
  }

  /* ---------------- modals ---------------- */

  function openModal(sel) { $(sel).classList.add('open'); }
  function closeModal(sel) { $(sel).classList.remove('open'); }

  function openToken() {
    $('#fToken').value = state.token;
    $('#tokenHint').textContent = state.token ? t('当前已保存令牌，可编辑源清单和源库。') : t('当前为只读模式：可浏览、可测试，不能新增或修改。');
    openModal('#modalToken');
  }

  function openEdit(source) {
    state.editingId = source ? source.id : null;
    $('#editTitle').textContent = source ? t('修改视频源') : t('新增视频源');
    $('#fName').value = source ? source.name : '';
    $('#fApi').value = source ? source.api : '';
    $('#fGroup').value = source ? groupOf(source) : '综合';
    $('#fEnabled').value = source && source.enabled === false ? '0' : '1';
    $('#fNote').value = source ? (source.note || '') : '';
    $('#editHint').textContent = t('保存会提交到仓库的 sources/sources.json，不会自动跑云端生成；需要发布时点「立即重新生成」。令牌只留在本机浏览器。');
    $('#editHint').className = 'hint';
    openModal('#modalEdit');
  }

  // Id-safe hostname: only [a-z0-9-], used as the stable id prefix.
  function slug(api) {
    var host = '';
    try { host = new URL(api).hostname.replace(/^www\./, ''); } catch (e) { host = ''; }
    var base = (host || 'source').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
    return base || 'source';
  }

  // Stable id derived from the normalized endpoint: two sources on the same
  // host but with different paths must not collide on an id.
  function stableId(api) {
    var key = apiKey(api);
    var h = 0;
    for (var i = 0; i < key.length; i++) h = ((h << 5) - h + key.charCodeAt(i)) | 0;
    var suffix = (h >>> 0).toString(36);
    return (slug(api) + '-' + suffix).slice(0, 64);
  }

  function submitEdit() {
    var name = $('#fName').value.trim();
    var api = $('#fApi').value.trim();
    var hint = $('#editHint');
    if (!name) { hint.textContent = t('请填写名称'); hint.className = 'hint err'; return; }
    if (!/^https?:\/\//i.test(api)) { hint.textContent = t('接口地址需以 http(s):// 开头'); hint.className = 'hint err'; return; }
    var id = state.editingId || stableId(api);
    var exists = state.sources.some(function (s) { return s.id === id && s.id !== state.editingId; });
    if (exists) id = id + '-' + Math.random().toString(36).slice(2, 5);
    var payload = {
      id: id,
      name: name,
      api: api,
      group: $('#fGroup').value,
      note: $('#fNote').value.trim(),
      enabled: $('#fEnabled').value === '1',
      origin: 'manual',
      added_at: new Date().toISOString().slice(0, 10)
    };
    $('#btnSave').disabled = true;
    saveSource(payload).then(function () {
      closeModal('#modalEdit');
    }).catch(function (err) {
      hint.textContent = err.message || t('保存失败');
      hint.className = 'hint err';
    }).then(function () { $('#btnSave').disabled = false; });
  }

  /* ---------------- events ---------------- */

  function bind() {
    $('#q').addEventListener('input', function (e) { state.filters.q = e.target.value.trim(); renderRows(); });
    $('#filterState').addEventListener('change', function (e) { state.filters.state = e.target.value; renderRows(); });
    $('#filterGroup').addEventListener('change', function (e) { state.filters.group = e.target.value; renderRows(); });

    $('#btnAdd').addEventListener('click', function () { openEdit(null); });

    $('#checkAll').addEventListener('change', function (e) {
      var on = e.target.checked;
      document.querySelectorAll('#rows [data-sel]').forEach(function (box) {
        var id = box.getAttribute('data-sel');
        box.checked = on;
        if (on) state.selected[id] = true; else delete state.selected[id];
      });
      syncSelection();
    });

    $('#rows').addEventListener('change', function (e) {
      var box = e.target.closest('[data-sel]');
      if (!box) return;
      var id = box.getAttribute('data-sel');
      if (box.checked) state.selected[id] = true; else delete state.selected[id];
      syncSelection();
    });

    $('#btnBatchDel').addEventListener('click', batchDelete);
    $('#btnBatchOn').addEventListener('click', function () { setEnabled(selectedIds(), true); });
    $('#btnBatchOff').addEventListener('click', function () { setEnabled(selectedIds(), false); });
    $('#btnCopyVisible').addEventListener('click', copyVisible);
    var repoLink = $('#repoLink');
    if (repoLink) repoLink.href = 'https://github.com/' + OWNER + '/' + REPO;

    $('#btnRestore').addEventListener('click', function () { clearRemoved(true); });
    $('#btnClearRemoved').addEventListener('click', function () { clearRemoved(false); });

    $('#btnToken').addEventListener('click', openToken);
    $('#pillToken').addEventListener('click', openToken);

    $('#btnCopyPrimary').addEventListener('click', function () {
      copyText(mirrorPrimary('api/tvbox.json') ||
        ('https://ghproxy.net/https://raw.githubusercontent.com/' + OWNER + '/' + REPO + '/' + BRANCH + '/api/tvbox.json'));
    });

    $('#mirrorGroups').addEventListener('click', function (e) {
      var btn = e.target.closest('.copy-url');
      if (btn) copyText(btn.getAttribute('data-url'));
    });

    $('#btnCopyMulti').addEventListener('click', function () {
      copyText(mirrorPrimary('api/tvbox.txt') ||
        ('https://ghproxy.net/https://raw.githubusercontent.com/' + OWNER + '/' + REPO + '/' + BRANCH + '/api/tvbox.txt'));
    });

    $('#btnFeedAdd').addEventListener('click', function () {
      var raw = $('#feedCustom').value.trim();
      if (!raw) { toast(t('请填入接口地址或源库链接')); return; }
      var urls = splitUrls(raw);
      if (!urls.length) { toast(t('没有识别到 http(s) 链接')); return; }
      var ifaces = [], feeds = [];
      urls.forEach(function (u) {
        if (/api\.php|provide\/vod|ac=detail|inc\/api|\/vod/i.test(u)) ifaces.push(u);
        else feeds.push(u);
      });
      $('#feedCustom').value = '';
      if (ifaces.length) addInterfaces(ifaces);
      if (feeds.length) setFeeds(feeds);
    });

    $('#rows').addEventListener('click', function (e) {
      var cell = e.target.closest('[data-act]');
      if (!cell) return;
      var row = e.target.closest('.row');
      var id = row && row.getAttribute('data-id');
      var act = cell.getAttribute('data-act');
      if (act === 'copy') { copyText(cell.getAttribute('data-url')); return; }
      var src = state.sources.filter(function (s) { return s.id === id; })[0];
      if (!src) return;
      if (act === 'test') {
        if (state.pending[id]) return;
        testRow(id, src.api);
      } else if (act === 'edit') {
        openEdit(src);
      } else if (act === 'del') {
        if (!state.token) { openToken(); return; }
        if (confirm(t('确定删除「') + src.name + t('」？删除后会同步更新订阅配置。'))) {
          deleteSource(id).catch(function (err) { toast(err.message || t('删除失败')); });
        }
      }
    });

    $('#btnDispatch').addEventListener('click', function () {
      if (!state.token) { openToken(); return; }
      dispatchWorkflow().then(function (ok) {
        toast(ok ? t('已触发后台检测，约 2 分钟后刷新') : t('触发失败，请检查令牌的 Actions 权限'));
        if (ok) scheduleRefresh();
      });
    });

    $('#btnTestForm').addEventListener('click', function () {
      var api = $('#fApi').value.trim();
      var hint = $('#editHint');
      if (!/^https?:\/\//i.test(api)) { hint.textContent = t('接口地址需以 http(s):// 开头'); hint.className = 'hint err'; return; }
      hint.className = 'hint';
      runProbe(api, function (msg) { hint.textContent = msg; }).then(function (res) {
        hint.textContent = res.ok
          ? (t('可用：返回 ') + res.vods + t(' 条 · ') + res.ms + ' ms · ' + res.via)
          : ((res.state === 'limited' ? t('未验证：') : t('失效：')) +
             (res.reason ? reasonText(res.reason) : (res.note || res.via)));
        hint.className = 'hint ' + (res.ok ? '' : 'err');
      });
    });

    $('#btnSave').addEventListener('click', submitEdit);

    $('#btnTokenSave').addEventListener('click', function () {
      var token = $('#fToken').value.trim();
      if (!token) { $('#tokenHint').textContent = t('请填写令牌'); return; }
      state.token = token;
      localStorage.setItem(TOKEN_KEY, token);
      fetch(API + '/contents/sources/sources.json?ref=' + BRANCH, { headers: authHeaders(), cache: 'no-store' })
        .then(function (r) {
          if (r.ok) { toast(t('令牌已保存，可编辑')); closeModal('#modalToken'); renderStats(); }
          else { $('#tokenHint').textContent = t('令牌权限不足（HTTP ') + r.status + t('），需要 Contents: Read and write'); }
        })
        .catch(function () { $('#tokenHint').textContent = t('校验失败，请检查网络或令牌'); });
    });

    $('#btnTokenClear').addEventListener('click', function () {
      state.token = '';
      localStorage.removeItem(TOKEN_KEY);
      $('#fToken').value = '';
      $('#tokenHint').textContent = t('已清除，切换为只读模式。');
      renderStats();
    });

    document.querySelectorAll('[data-close]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        closeModal('#modalEdit');
        closeModal('#modalToken');
      });
    });
    document.querySelectorAll('.modal').forEach(function (m) {
      m.addEventListener('click', function (e) { if (e.target === m) m.classList.remove('open'); });
    });

    document.querySelectorAll('[data-lang]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var next = btn.getAttribute('data-lang');
        if (next === LANG) return;
        LANG = next;
        localStorage.setItem(LANG_KEY, LANG);
        applyLang();
        renderAll();
      });
    });
  }

  /* ---------------- boot ---------------- */

  applyLang();
  Promise.all([loadStatus(), loadSources(), loadMirrors()]).then(function () {
    // 只有源清单读取失败时才用状态文件兜底。清单本身是空数组（用户删光了）
    // 时必须保持为空，否则旧状态里的源会被重新显示出来，删了等于没删。
    if (!state.sourcesLoaded && state.status) {
      state.sources = state.status.sources.map(function (s) {
        return { id: s.id, name: s.name, api: s.api, group: s.group, enabled: s.enabled, origin: s.origin };
      });
    }
    if (!state.status) {
      $('#pillTime').textContent = t('尚无数据');
      if (!$('#rows').children.length) {
        $('#listHint').textContent = t('数据没加载出来：先刷新一次页面；还是空的，去仓库 Actions 看「Update Configs」是否成功跑过。');
      }
    }
    bind();
    renderAll();
  });
  loadRepoMeta();
})();
