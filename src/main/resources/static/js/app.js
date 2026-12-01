import Api from './api.js';

const PREF_KEY = 'sonovel_prefs_v2';
const HISTORY_KEY = 'sonovel_search_history_v1';

const state = {
  activeTab: 'search',
  prefsVisible: false,
  serverConfig: {},
  ruleFiles: [],
  sources: [],
  prefs: {
    format: '',
    language: '',
    pageSize: 20,
    concurrency: ''
  },
  searchMode: 'aggregated',
  selectedSourceId: '',
  keyword: '',
  suggestions: [],
  searchHistory: [],
  searchResults: [],
  searchPage: 1,
  isSearching: false,

  // URL 直链与预览
  directUrl: '',
  urlPreview: null,
  urlFormat: '',
  startChapter: '',
  endChapter: '',
  isPreviewing: false,

  // 批量下载
  batchText: '',
  batchSourceId: '',
  batchFormat: '',
  batchSummary: null,
  isSubmittingBatch: false,

  // 下载任务与本地书籍
  tasks: [],
  localBooks: [],
  sseConnected: false,

  // 运行日志
  logSource: 'runtime',
  logFilter: 'ALL',
  logFiles: [],
  logLines: [],
  logTimer: null,

  // 弹窗：选章节范围下载
  rangeModal: null
};

const $ = (id) => document.getElementById(id);

function escapeHtml(str) {
  return String(str ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

function showToast(msg, type = 'info') {
  const stack = $('toastStack');
  const el = document.createElement('div');
  el.className = `toast ${type}`;
  el.textContent = msg;
  stack.appendChild(el);
  setTimeout(() => el.remove(), 3500);
}

function formatSize(bytes) {
  if (!bytes) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB'];
  let idx = 0;
  let val = bytes;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx++;
  }
  return `${val.toFixed(idx === 0 ? 0 : 2)} ${units[idx]}`;
}

function formatTime(ts) {
  if (!ts) return '';
  return new Date(ts).toLocaleString('zh-CN', { hour12: false });
}

function loadPrefs() {
  try {
    const saved = JSON.parse(localStorage.getItem(PREF_KEY) || '{}');
    Object.assign(state.prefs, saved);
  } catch (_) {}
  try {
    state.searchHistory = JSON.parse(localStorage.getItem(HISTORY_KEY) || '[]');
  } catch (_) {
    state.searchHistory = [];
  }
}

function savePrefs() {
  localStorage.setItem(PREF_KEY, JSON.stringify(state.prefs));
}

function pushSearchHistory(kw) {
  const list = [kw, ...state.searchHistory.filter((x) => x !== kw)].slice(0, 12);
  state.searchHistory = list;
  localStorage.setItem(HISTORY_KEY, JSON.stringify(list));
  renderSearchHistory();
}

function switchTab(tab) {
  state.activeTab = tab;
  document.querySelectorAll('.nav-tab').forEach((btn) => {
    btn.classList.toggle('active', btn.dataset.tab === tab);
  });
  document.querySelectorAll('.tab-panel').forEach((panel) => {
    panel.classList.toggle('hidden', panel.id !== `panel-${tab}`);
  });
  if (tab === 'books') refreshLocalBooks();
  if (tab === 'settings') {
    refreshSources(false);
    renderConfigForm();
  }
  if (tab === 'logs') {
    refreshLogs();
    syncLogPolling();
  } else {
    stopLogPolling();
  }
}

function updateActiveTaskBadge() {
  const activeCount = state.tasks.filter((t) => t.status === 'QUEUED' || t.status === 'RUNNING').length;
  const badge = $('activeTaskBadge');
  badge.textContent = String(activeCount);
  badge.classList.toggle('hidden', activeCount === 0);
}

function renderSearchSourcesDropdown() {
  const searchable = state.sources.filter((s) => !s.disabled && s.searchSupported);
  const allActive = state.sources.filter((s) => !s.disabled);

  const searchSel = $('singleSourceSelect');
  searchSel.innerHTML = searchable.map((s) =>
    `<option value="${s.id}">${escapeHtml(s.id)}. ${escapeHtml(s.name)}</option>`
  ).join('');
  if (state.selectedSourceId) searchSel.value = state.selectedSourceId;

  const batchSel = $('batchSourceSelect');
  batchSel.innerHTML = `<option value="">自动聚合匹配所有可搜索书源</option>` +
    allActive.filter((s) => s.searchSupported).map((s) =>
      `<option value="${s.id}">${escapeHtml(s.id)}. ${escapeHtml(s.name)}</option>`
    ).join('');
  if (state.batchSourceId) batchSel.value = state.batchSourceId;
}

function renderSearchHistory() {
  const box = $('searchHistoryBox');
  if (!state.searchHistory.length) {
    box.innerHTML = '';
    return;
  }
  box.innerHTML = state.searchHistory.map((kw) =>
    `<button type="button" class="chip" data-history="${escapeHtml(kw)}">${escapeHtml(kw)}</button>`
  ).join('') + `<button type="button" class="chip" id="clearHistoryBtn">清空记录</button>`;
}

function renderSearchResults() {
  const container = $('searchResultsContainer');
  const total = state.searchResults.length;
  if (total === 0) {
    container.innerHTML = '';
    return;
  }

  const pageSize = Math.max(5, Number(state.prefs.pageSize) || 20);
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  if (state.searchPage > totalPages) state.searchPage = totalPages;
  const start = (state.searchPage - 1) * pageSize;
  const items = state.searchResults.slice(start, start + pageSize);
  const defaultFmt = (state.prefs.format || state.serverConfig.extName || 'epub').toUpperCase();

  const rows = items.map((item, idx) => `
    <tr>
      <td>${start + idx + 1}</td>
      <td><strong>${escapeHtml(item.bookName)}</strong></td>
      <td>${escapeHtml(item.author || '-')}</td>
      <td>${escapeHtml(item.latestChapter || '-')}</td>
      <td class="muted">${escapeHtml(item.lastUpdateTime || '-')}</td>
      <td><a href="${escapeHtml(item.url)}" target="_blank" rel="noopener">${escapeHtml(item.sourceName)}</a></td>
      <td>
        <div class="action-group">
          <button type="button" class="btn btn-primary btn-sm" data-dl-idx="${start + idx}" data-fmt="">下载 (${defaultFmt})</button>
          <button type="button" class="btn btn-sm" data-dl-idx="${start + idx}" data-fmt="epub">EPUB</button>
          <button type="button" class="btn btn-sm" data-dl-idx="${start + idx}" data-fmt="txt">TXT</button>
          <button type="button" class="btn btn-sm" data-range-idx="${start + idx}">范围</button>
        </div>
      </td>
    </tr>
  `).join('');

  container.innerHTML = `
    <div class="table-wrap" style="margin-top:16px">
      <table>
        <thead>
          <tr>
            <th>#</th><th>书名</th><th>作者</th><th>最新章节</th><th>最后更新</th><th>源站</th><th>操作</th>
          </tr>
        </thead>
        <tbody>${rows}</tbody>
      </table>
    </div>
    <div class="pagination">
      <span class="muted">共 ${total} 条结果，第 ${state.searchPage} / ${totalPages} 页</span>
      <div class="pagination-btns">
        <button type="button" class="btn btn-sm" id="prevPageBtn" ${state.searchPage <= 1 ? 'disabled' : ''}>上一页</button>
        <button type="button" class="btn btn-sm" id="nextPageBtn" ${state.searchPage >= totalPages ? 'disabled' : ''}>下一页</button>
      </div>
    </div>
  `;
}

function renderTasks() {
  updateActiveTaskBadge();
  const box = $('taskListBox');
  if (!state.tasks.length) {
    box.innerHTML = `<p class="muted">当前暂无下载任务。</p>`;
    return;
  }

  const statusText = {
    QUEUED: '排队中',
    RUNNING: '进行中',
    COMPLETED: '已完成',
    FAILED: '失败',
    CANCELLED: '已取消'
  };

  box.innerHTML = state.tasks.map((t) => {
    const pct = t.total > 0 ? Math.min(100, Math.round((t.completed / t.total) * 100)) : (t.status === 'COMPLETED' ? 100 : 0);
    const pillClass = `pill pill-${t.status.toLowerCase()}`;
    const fillClass = `progress-fill ${t.status.toLowerCase()}`;
    const rangeLabel = (t.startChapter || t.endChapter)
      ? `第 ${t.startChapter || 1}~${t.endChapter || '末'} 章`
      : '全本';
    const canCancel = t.status === 'QUEUED' || t.status === 'RUNNING';
    return `
      <div class="task-item">
        <div class="task-top">
          <div>
            <strong>${escapeHtml(t.bookName || t.url)}</strong>
            ${t.author ? `<span class="muted">（${escapeHtml(t.author)}）</span>` : ''}
            <div class="muted" style="margin-top:2px">
              书源：${escapeHtml(t.sourceName || t.sourceId)} · 格式：${escapeHtml((t.format || '').toUpperCase())} · 范围：${rangeLabel}
              ${t.elapsedSeconds != null ? ` · 耗时 ${t.elapsedSeconds}s` : ''}
            </div>
          </div>
          <div class="action-group">
            <span class="${pillClass}">${statusText[t.status] || t.status}</span>
            ${canCancel ? `<button type="button" class="btn btn-danger btn-sm" data-cancel-task="${escapeHtml(t.taskId)}">取消</button>` : ''}
          </div>
        </div>
        <div class="progress-track">
          <div class="${fillClass}" style="width:${pct}%"></div>
        </div>
        <div class="task-top" style="margin-top:6px;margin-bottom:0">
          <span class="muted">${escapeHtml(t.message || '')}</span>
          <span class="muted">${t.total > 0 ? `${t.completed} / ${t.total} (${pct}%)` : ''}</span>
        </div>
      </div>
    `;
  }).join('');
}

function renderLocalBooks() {
  const box = $('localBooksBox');
  if (!state.localBooks.length) {
    box.innerHTML = `<p class="muted">下载目录暂无电子书文件。</p>`;
    return;
  }

  const rows = state.localBooks.map((b) => `
    <tr>
      <td><strong>${escapeHtml(b.name)}</strong></td>
      <td>${formatSize(b.size)}</td>
      <td class="muted">${formatTime(b.timestamp)}</td>
      <td>
        <div class="action-group">
          <a class="btn btn-primary btn-sm" href="/book-download?filename=${encodeURIComponent(b.name)}">下载到本地</a>
          <button type="button" class="btn btn-danger btn-sm" data-delete-book="${escapeHtml(b.name)}">删除</button>
        </div>
      </td>
    </tr>
  `).join('');

  box.innerHTML = `
    <div class="table-wrap">
      <table>
        <thead>
          <tr><th>文件名</th><th>大小</th><th>修改时间</th><th>操作</th></tr>
        </thead>
        <tbody>${rows}</tbody>
      </table>
    </div>
  `;
}

function renderSources() {
  const box = $('sourcesBox');
  if (!state.sources.length) {
    box.innerHTML = `<p class="muted">暂无书源数据。</p>`;
    return;
  }

  const rows = state.sources.map((s) => `
    <tr>
      <td>${s.id}</td>
      <td>
        <strong>${escapeHtml(s.name)}</strong>
        ${s.comment ? `<div class="muted">${escapeHtml(s.comment)}</div>` : ''}
      </td>
      <td><a href="${escapeHtml(s.url)}" target="_blank" rel="noopener">${escapeHtml(s.url)}</a></td>
      <td>${s.searchSupported ? '支持' : '<span class="muted">仅 URL</span>'}</td>
      <td>${s.needProxy ? '<span class="pill pill-cancelled">需代理</span>' : '直连'}</td>
      <td>${s.disabled ? '<span class="pill pill-failed">禁用</span>' : '<span class="pill pill-completed">启用</span>'}</td>
      <td>${s.delay == null ? '-' : (s.delay < 0 ? '<span class="pill pill-failed">超时/失败</span>' : `${s.delay} ms (${s.code})`)}</td>
    </tr>
  `).join('');

  box.innerHTML = `
    <div class="table-wrap">
      <table>
        <thead>
          <tr><th>ID</th><th>名称</th><th>地址</th><th>搜索</th><th>网络</th><th>状态</th><th>延迟测试</th></tr>
        </thead>
        <tbody>${rows}</tbody>
      </table>
    </div>
  `;
}

function renderConfigForm() {
  const c = state.serverConfig || {};
  const ruleSel = $('cfgActiveRules');
  const files = state.ruleFiles.length ? state.ruleFiles : [c.activeRules || 'main.json'];
  ruleSel.innerHTML = files.map((f) =>
    `<option value="${escapeHtml(f)}">${escapeHtml(f)}</option>`
  ).join('');
  ruleSel.value = c.activeRules || files[0];

  $('cfgDownloadPath').value = c.downloadPath || 'downloads';
  $('cfgExtName').value = (c.extName || 'epub').toLowerCase();
  $('cfgTxtEncoding').value = c.txtEncoding || 'UTF-8';
  $('cfgLanguage').value = c.language || '';
  $('cfgSearchLimit').value = c.searchLimit > 0 ? c.searchLimit : '';
  $('cfgSearchFilter').value = String(c.searchFilter ?? 1);
  $('cfgConcurrency').value = c.concurrency > 0 ? c.concurrency : '';
  $('cfgMinInterval').value = c.minInterval ?? 200;
  $('cfgMaxInterval').value = c.maxInterval ?? 400;
  $('cfgEnableRetry').value = String(c.enableRetry ?? 1);
  $('cfgMaxRetries').value = c.maxRetries ?? 3;
  $('cfgProxyEnabled').value = String(c.proxyEnabled ?? 0);
  $('cfgProxyHost').value = c.proxyHost || '127.0.0.1';
  $('cfgProxyPort').value = c.proxyPort > 0 ? c.proxyPort : '';
  $('cfgCfBypass').value = c.cfBypass || '';
  $('cfgQidianCookie').value = c.qidianCookie || '';
  $('cfgWebToken').value = c.webToken || '';
}

function renderUrlPreview() {
  const box = $('urlPreviewBox');
  const p = state.urlPreview;
  if (!p) {
    box.innerHTML = '';
    return;
  }
  box.innerHTML = `
    <div class="preview-box">
      <div><strong>《${escapeHtml(p.bookName)}》</strong> · ${escapeHtml(p.author)} <span class="muted">（书源：${escapeHtml(p.sourceName)}，共 ${p.chapterCount} 章）</span></div>
      <div class="muted" style="margin-top:4px">首章：${escapeHtml(p.firstChapter || '-')} ｜ 末章：${escapeHtml(p.lastChapter || '-')}</div>
    </div>
  `;
}

async function performSearch() {
  const kw = $('searchKeyword').value.trim();
  if (!kw) {
    showToast('请输入书名或作者关键词', 'error');
    return;
  }
  state.isSearching = true;
  $('searchBtn').disabled = true;
  $('suggestionsBox').classList.add('hidden');
  pushSearchHistory(kw);

  try {
    const limit = state.prefs.pageSize ? Number(state.prefs.pageSize) * 3 : '';
    const data = state.searchMode === 'single'
      ? await Api.searchSingle($('singleSourceSelect').value, kw, limit)
      : await Api.searchAggregated(kw, limit);
    state.searchResults = data || [];
    state.searchPage = 1;
    renderSearchResults();
    if (state.searchResults.length === 0) {
      showToast('未搜索到匹配结果，可尝试更换关键词或切换书源', 'error');
    }
  } catch (e) {
    showToast(e.message, 'error');
  } finally {
    state.isSearching = false;
    $('searchBtn').disabled = false;
  }
}

async function enqueueBookDownload({ url, bookName, author, format, startChapter, endChapter }) {
  try {
    const params = new URLSearchParams({ url });
    if (bookName) params.set('bookName', bookName);
    if (author) params.set('author', author);
    const effectiveFormat = format || state.prefs.format;
    if (effectiveFormat) params.set('format', effectiveFormat);
    if (state.prefs.language) params.set('language', state.prefs.language);
    if (state.prefs.concurrency) params.set('concurrency', String(state.prefs.concurrency));
    if (startChapter) params.set('startChapter', String(startChapter));
    if (endChapter) params.set('endChapter', String(endChapter));

    const task = await Api.submitDownload(params);
    upsertTask(task);
    showToast(`已加入下载队列：${task.bookName}`, 'success');
  } catch (e) {
    showToast(e.message, 'error');
  }
}

function upsertTask(task) {
  if (!task || !task.taskId) return;
  const idx = state.tasks.findIndex((t) => t.taskId === task.taskId);
  const prev = idx >= 0 ? state.tasks[idx] : null;
  if (idx >= 0) {
    state.tasks[idx] = task;
  } else {
    state.tasks.unshift(task);
  }
  renderTasks();
  if (task.status === 'COMPLETED') {
    if (prev && prev.status !== 'COMPLETED' && task.failedCount > 0) {
      showToast(`《${task.bookName || '书籍'}》下载完成，但有 ${task.failedCount} 章抓取失败`, 'error');
    }
    refreshLocalBooks();
  }
}

async function refreshLocalBooks() {
  try {
    state.localBooks = (await Api.getLocalBooks()) || [];
    renderLocalBooks();
  } catch (e) {
    showToast(e.message, 'error');
  }
}

async function refreshSources(checkDelay) {
  try {
    if (checkDelay) {
      $('checkSourcesBtn').disabled = true;
      $('checkSourcesBtn').textContent = '测速中...';
      const checked = (await Api.checkSources()) || [];
      const metaMap = new Map(state.sources.map((s) => [s.id, s]));
      state.sources = checked.map((c) => ({ ...(metaMap.get(c.id) || {}), ...c }));
    } else {
      const [sources, fileMeta] = await Promise.all([Api.getSources(), Api.getRuleFiles()]);
      state.sources = sources || [];
      state.ruleFiles = (fileMeta && fileMeta.files) || [];
      renderSearchSourcesDropdown();
    }
    renderSources();
  } catch (e) {
    showToast(e.message, 'error');
  } finally {
    $('checkSourcesBtn').disabled = false;
    $('checkSourcesBtn').textContent = '测试连通与延迟';
  }
}

function connectSse() {
  const es = new EventSource('/download-progress');
  const dot = $('sseDot');
  const text = $('sseText');

  es.onopen = () => {
    state.sseConnected = true;
    dot.className = 'sse-dot online';
    text.textContent = '实时推送已连接';
  };

  es.onmessage = (evt) => {
    try {
      const msg = JSON.parse(evt.data);
      if (msg.type === 'task-snapshot' && Array.isArray(msg.tasks)) {
        state.tasks = msg.tasks;
        renderTasks();
      } else if (msg.type === 'task-update' && msg.task) {
        upsertTask(msg.task);
      }
    } catch (_) {}
  };

  es.onerror = () => {
    state.sseConnected = false;
    dot.className = 'sse-dot offline';
    text.textContent = '推送重连中...';
  };
}

function bindEvents() {
  // Tabs
  document.querySelectorAll('.nav-tab').forEach((btn) => {
    btn.addEventListener('click', () => switchTab(btn.dataset.tab));
  });

  // Preferences drawer
  $('togglePrefsBtn').addEventListener('click', () => {
    state.prefsVisible = !state.prefsVisible;
    $('prefsPanel').classList.toggle('hidden', !state.prefsVisible);
  });

  $('prefFormat').value = state.prefs.format;
  $('prefLanguage').value = state.prefs.language;
  $('prefPageSize').value = state.prefs.pageSize;
  $('prefConcurrency').value = state.prefs.concurrency;

  ['prefFormat', 'prefLanguage', 'prefPageSize', 'prefConcurrency'].forEach((id) => {
    $(id).addEventListener('change', () => {
      state.prefs.format = $('prefFormat').value;
      state.prefs.language = $('prefLanguage').value;
      state.prefs.pageSize = Number($('prefPageSize').value) || 20;
      state.prefs.concurrency = $('prefConcurrency').value ? Number($('prefConcurrency').value) : '';
      savePrefs();
      renderSearchResults();
      showToast('浏览器本地偏好已保存', 'success');
    });
  });

  // Search controls
  $('searchModeSelect').addEventListener('change', (e) => {
    state.searchMode = e.target.value;
    $('singleSourceWrap').classList.toggle('hidden', state.searchMode !== 'single');
  });

  $('searchBtn').addEventListener('click', performSearch);
  $('searchKeyword').addEventListener('keydown', (e) => {
    if (e.key === 'Enter') performSearch();
  });

  let suggestTimer = null;
  $('searchKeyword').addEventListener('input', (e) => {
    clearTimeout(suggestTimer);
    const val = e.target.value.trim();
    if (!val) {
      $('suggestionsBox').classList.add('hidden');
      return;
    }
    suggestTimer = setTimeout(async () => {
      try {
        const list = (await Api.getSuggestions(val)) || [];
        const box = $('suggestionsBox');
        if (!list.length) {
          box.classList.add('hidden');
          return;
        }
        box.innerHTML = list.map((s) =>
          `<div class="suggestion-item" data-suggest="${escapeHtml(s)}">${escapeHtml(s)}</div>`
        ).join('');
        box.classList.remove('hidden');
      } catch (_) {}
    }, 300);
  });

  $('suggestionsBox').addEventListener('mousedown', (e) => {
    const item = e.target.closest('[data-suggest]');
    if (!item) return;
    $('searchKeyword').value = item.dataset.suggest;
    $('suggestionsBox').classList.add('hidden');
    performSearch();
  });

  $('searchKeyword').addEventListener('blur', () => {
    setTimeout(() => $('suggestionsBox').classList.add('hidden'), 150);
  });

  $('searchHistoryBox').addEventListener('click', (e) => {
    if (e.target.id === 'clearHistoryBtn') {
      state.searchHistory = [];
      localStorage.removeItem(HISTORY_KEY);
      renderSearchHistory();
      return;
    }
    const chip = e.target.closest('[data-history]');
    if (chip) {
      $('searchKeyword').value = chip.dataset.history;
      performSearch();
    }
  });

  $('searchResultsContainer').addEventListener('click', (e) => {
    if (e.target.id === 'prevPageBtn') {
      state.searchPage--;
      renderSearchResults();
      return;
    }
    if (e.target.id === 'nextPageBtn') {
      state.searchPage++;
      renderSearchResults();
      return;
    }
    const dlBtn = e.target.closest('[data-dl-idx]');
    if (dlBtn) {
      const item = state.searchResults[Number(dlBtn.dataset.dlIdx)];
      if (item) {
        enqueueBookDownload({
          url: item.url,
          bookName: item.bookName,
          author: item.author,
          format: dlBtn.dataset.fmt
        });
      }
      return;
    }
    const rangeBtn = e.target.closest('[data-range-idx]');
    if (rangeBtn) {
      const item = state.searchResults[Number(rangeBtn.dataset.rangeIdx)];
      if (item) openRangeModal(item);
    }
  });

  // Range modal
  $('rangeModalCancel').addEventListener('click', closeRangeModal);
  $('rangeModalConfirm').addEventListener('click', () => {
    if (!state.rangeModal) return;
    const startVal = $('modalStartChapter').value.trim();
    const endVal = $('modalEndChapter').value.trim();
    const fmt = $('modalFormat').value;
    enqueueBookDownload({
      url: state.rangeModal.url,
      bookName: state.rangeModal.bookName,
      author: state.rangeModal.author,
      format: fmt,
      startChapter: startVal ? Number(startVal) : null,
      endChapter: endVal ? Number(endVal) : null
    });
    closeRangeModal();
  });

  // Direct URL download
  $('previewUrlBtn').addEventListener('click', async () => {
    const url = $('directUrlInput').value.trim();
    if (!url) {
      showToast('请输入书籍详情页链接', 'error');
      return;
    }
    $('previewUrlBtn').disabled = true;
    $('previewUrlBtn').textContent = '解析中...';
    try {
      state.urlPreview = await Api.previewToc(url);
      renderUrlPreview();
    } catch (e) {
      showToast(e.message, 'error');
    } finally {
      $('previewUrlBtn').disabled = false;
      $('previewUrlBtn').textContent = '解析目录预览';
    }
  });

  $('directDownloadBtn').addEventListener('click', () => {
    const url = $('directUrlInput').value.trim();
    if (!url) {
      showToast('请输入书籍详情页链接', 'error');
      return;
    }
    const startVal = $('directStartChapter').value.trim();
    const endVal = $('directEndChapter').value.trim();
    enqueueBookDownload({
      url,
      bookName: state.urlPreview ? state.urlPreview.bookName : '',
      author: state.urlPreview ? state.urlPreview.author : '',
      format: $('directFormatSelect').value,
      startChapter: startVal ? Number(startVal) : null,
      endChapter: endVal ? Number(endVal) : null
    });
  });

  // Batch download
  $('batchDownloadBtn').addEventListener('click', async () => {
    const lines = $('batchLinesInput').value.split(/\r?\n/).map((l) => l.trim()).filter(Boolean);
    if (!lines.length) {
      showToast('请输入至少一行书名', 'error');
      return;
    }
    $('batchDownloadBtn').disabled = true;
    $('batchDownloadBtn').textContent = '匹配入队中...';
    try {
      const sourceIdVal = $('batchSourceSelect').value;
      const res = await Api.submitBatchDownload({
        lines,
        sourceId: sourceIdVal ? Number(sourceIdVal) : null,
        format: $('batchFormatSelect').value || state.prefs.format || null,
        language: state.prefs.language || null,
        concurrency: state.prefs.concurrency ? Number(state.prefs.concurrency) : null
      });
      const queued = (res && res.queuedTasks) || [];
      const notFound = (res && res.notFound) || [];
      queued.forEach(upsertTask);
      $('batchResultBox').innerHTML = `
        <div class="preview-box">
          <div>已成功加入队列 <strong>${queued.length}</strong> 本，未匹配 <strong>${notFound.length}</strong> 本。</div>
          ${notFound.length ? `<div class="muted" style="margin-top:6px">未找到：${escapeHtml(notFound.join('、'))}</div>` : ''}
        </div>
      `;
      showToast(`批量入队完成：${queued.length} 本`, 'success');
    } catch (e) {
      showToast(e.message, 'error');
    } finally {
      $('batchDownloadBtn').disabled = false;
      $('batchDownloadBtn').textContent = '批量匹配并入队';
    }
  });

  // Tasks
  $('clearTasksBtn').addEventListener('click', async () => {
    try {
      await Api.clearFinishedTasks();
      state.tasks = await Api.getTasks();
      renderTasks();
    } catch (e) {
      showToast(e.message, 'error');
    }
  });

  $('taskListBox').addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-cancel-task]');
    if (!btn) return;
    try {
      await Api.cancelTask(btn.dataset.cancelTask);
      showToast('已请求取消任务');
    } catch (e2) {
      showToast(e2.message, 'error');
    }
  });

  // Local books
  $('refreshBooksBtn').addEventListener('click', refreshLocalBooks);
  $('localBooksBox').addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-delete-book]');
    if (!btn) return;
    const filename = btn.dataset.deleteBook;
    if (!confirm(`确定删除 ${filename} 吗？`)) return;
    try {
      await Api.deleteBook(filename);
      showToast('已删除', 'success');
      refreshLocalBooks();
    } catch (e2) {
      showToast(e2.message, 'error');
    }
  });

  // Settings & Sources
  $('checkSourcesBtn').addEventListener('click', () => refreshSources(true));
  $('reloadSourcesBtn').addEventListener('click', async () => {
    try {
      state.sources = (await Api.reloadSources()) || [];
      renderSources();
      renderSearchSourcesDropdown();
      showToast('书源规则已热重载', 'success');
    } catch (e) {
      showToast(e.message, 'error');
    }
  });

  // Logs
  $('logSourceSelect').addEventListener('change', (e) => {
    state.logSource = e.target.value || 'runtime';
    $('clearLogsBtn').classList.toggle('hidden', state.logSource !== 'runtime');
    syncLogPolling();
    refreshLogs();
  });
  $('logFilterSelect').addEventListener('change', (e) => {
    state.logFilter = e.target.value || 'ALL';
    renderLogs();
  });
  $('logAutoRefresh').addEventListener('change', () => syncLogPolling());
  $('refreshLogsBtn').addEventListener('click', () => refreshLogs());
  $('clearLogsBtn').addEventListener('click', async () => {
    try {
      await Api.clearRuntimeLogs();
      state.logLines = [];
      renderLogs();
      showToast('已清空实时日志缓冲区', 'success');
    } catch (e) {
      showToast(e.message, 'error');
    }
  });

  $('saveConfigBtn').addEventListener('click', async () => {
    const payload = {
      ...state.serverConfig,
      downloadPath: $('cfgDownloadPath').value.trim(),
      extName: $('cfgExtName').value,
      txtEncoding: $('cfgTxtEncoding').value.trim(),
      language: $('cfgLanguage').value,
      activeRules: $('cfgActiveRules').value,
      searchLimit: $('cfgSearchLimit').value ? Number($('cfgSearchLimit').value) : -1,
      searchFilter: Number($('cfgSearchFilter').value),
      concurrency: $('cfgConcurrency').value ? Number($('cfgConcurrency').value) : -1,
      minInterval: Number($('cfgMinInterval').value) || 200,
      maxInterval: Number($('cfgMaxInterval').value) || 400,
      enableRetry: Number($('cfgEnableRetry').value),
      maxRetries: Number($('cfgMaxRetries').value) || 3,
      proxyEnabled: Number($('cfgProxyEnabled').value),
      proxyHost: $('cfgProxyHost').value.trim(),
      proxyPort: $('cfgProxyPort').value ? Number($('cfgProxyPort').value) : 0,
      cfBypass: $('cfgCfBypass').value.trim(),
      qidianCookie: $('cfgQidianCookie').value.trim(),
      webToken: $('cfgWebToken').value
    };

    try {
      state.serverConfig = await Api.saveConfig(payload);
      await refreshSources(false);
      renderConfigForm();
      showToast('服务器配置已保存并热生效', 'success');
    } catch (e) {
      showToast(e.message, 'error');
    }
  });
}

async function refreshLogs() {
  try {
    const data = await Api.getLogs(state.logSource, 300);
    state.logFiles = (data && Array.isArray(data.files)) ? data.files : [];
    state.logLines = (data && Array.isArray(data.lines)) ? data.lines : [];
    if (data && data.source) {
      state.logSource = data.source;
    }
    renderLogSources();
    renderLogs();
  } catch (e) {
    showToast(e.message, 'error');
  }
}

function renderLogSources() {
  const sel = $('logSourceSelect');
  const prev = state.logSource;
  const opts = ['<option value="runtime">实时控制台日志</option>'];
  state.logFiles.forEach((name) => {
    opts.push(`<option value="${escapeHtml(name)}">${escapeHtml(name)}</option>`);
  });
  sel.innerHTML = opts.join('');
  sel.value = (prev === 'runtime' || state.logFiles.includes(prev)) ? prev : 'runtime';
  state.logSource = sel.value;
  $('clearLogsBtn').classList.toggle('hidden', state.logSource !== 'runtime');
}

function isErrorLogLine(line) {
  return /\[ERROR\]|出错|失败|异常|Exception|Error:|timeout|PROTOCOL_ERROR/i.test(line);
}

function isWarnLogLine(line) {
  return /\[WARN\]|⚠️|跳过|重试/.test(line);
}

function renderLogs() {
  const box = $('logViewerBox');
  const lines = state.logFilter === 'ERROR'
    ? state.logLines.filter((line) => isErrorLogLine(line))
    : state.logLines;
  if (!lines.length) {
    box.innerHTML = '<span class="muted">暂无日志记录</span>';
    return;
  }
  const atBottom = box.scrollHeight - box.scrollTop - box.clientHeight < 40;
  box.innerHTML = lines.map((line) => {
    const cls = isErrorLogLine(line) ? 'log-line error' : (isWarnLogLine(line) ? 'log-line warn' : 'log-line');
    return `<span class="${cls}">${escapeHtml(line)}</span>`;
  }).join('');
  if (atBottom || state.logSource === 'runtime') {
    box.scrollTop = box.scrollHeight;
  }
}

function syncLogPolling() {
  stopLogPolling();
  if (state.activeTab === 'logs' && state.logSource === 'runtime' && $('logAutoRefresh').checked) {
    state.logTimer = setInterval(() => {
      if (state.activeTab === 'logs' && state.logSource === 'runtime' && !document.hidden) {
        refreshLogs();
      }
    }, 2500);
  }
}

function stopLogPolling() {
  if (state.logTimer) {
    clearInterval(state.logTimer);
    state.logTimer = null;
  }
}

function openRangeModal(item) {
  state.rangeModal = item;
  $('modalBookTitle').textContent = `《${item.bookName}》(${item.author || '未知作者'})`;
  $('modalStartChapter').value = '';
  $('modalEndChapter').value = '';
  $('modalFormat').value = state.prefs.format || '';
  $('rangeModal').classList.remove('hidden');
}

function closeRangeModal() {
  state.rangeModal = null;
  $('rangeModal').classList.add('hidden');
}

function openAuthModal() {
  $('authTokenInput').value = '';
  $('authModal').classList.remove('hidden');
  setTimeout(() => $('authTokenInput').focus(), 50);
}

function closeAuthModal() {
  $('authModal').classList.add('hidden');
}

async function initAuthenticatedData() {
  const [cfg, tasks, books] = await Promise.all([
    Api.getConfig(),
    Api.getTasks(),
    Api.getLocalBooks()
  ]);
  state.serverConfig = cfg || {};
  state.tasks = tasks || [];
  state.localBooks = books || [];
  $('versionBadge').textContent = `v${state.serverConfig.version || 'dev'}`;
  renderTasks();
  renderLocalBooks();
  await refreshSources(false);
  renderConfigForm();
  connectSse();
}

async function submitLogin() {
  const token = $('authTokenInput').value;
  if (!token) {
    showToast('请输入访问口令', 'error');
    return;
  }
  try {
    await Api.login(token);
    closeAuthModal();
    $('logoutBtn').classList.remove('hidden');
    await initAuthenticatedData();
    showToast('验证成功', 'success');
  } catch (e) {
    showToast(e.message, 'error');
  }
}

async function bootstrap() {
  loadPrefs();
  bindEvents();
  renderSearchHistory();

  window.addEventListener('sonovel:unauthorized', () => openAuthModal());
  $('authLoginBtn').addEventListener('click', submitLogin);
  $('authTokenInput').addEventListener('keydown', (e) => {
    if (e.key === 'Enter') submitLogin();
  });
  $('logoutBtn').addEventListener('click', async () => {
    await Api.logout().catch(() => {});
    location.reload();
  });

  try {
    const auth = await Api.getAuthStatus();
    if (auth && auth.required) {
      if (!auth.authenticated) {
        $('sseText').textContent = '等待登录验证';
        openAuthModal();
        return;
      }
      $('logoutBtn').classList.remove('hidden');
    }
    await initAuthenticatedData();
  } catch (e) {
    showToast(`初始化失败: ${e.message}`, 'error');
  }
}

bootstrap();
