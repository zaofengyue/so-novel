const Api = {
  async requestJson(url, options = {}) {
    const resp = await fetch(url, options);
    const payload = await resp.json().catch(() => null);
    if (resp.status === 401) {
      window.dispatchEvent(new CustomEvent('sonovel:unauthorized'));
      throw new Error((payload && payload.message) || '需要验证访问口令');
    }
    if (!resp.ok || (payload && payload.code && payload.code >= 400)) {
      const msg = (payload && payload.message) ? payload.message : `请求失败 (HTTP ${resp.status})`;
      throw new Error(msg);
    }
    return payload ? payload.data : null;
  },

  getAuthStatus() {
    return this.requestJson('/auth/status');
  },

  login(token) {
    return this.requestJson('/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token })
    });
  },

  logout() {
    return this.requestJson('/auth/logout', { method: 'POST' });
  },

  getConfig() {
    return this.requestJson('/config');
  },

  saveConfig(config) {
    return this.requestJson('/config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(config)
    });
  },

  getLocalBooks() {
    return this.requestJson('/local-books');
  },

  deleteBook(filename) {
    return this.requestJson(`/book-delete?filename=${encodeURIComponent(filename)}`);
  },

  searchAggregated(keyword, searchLimit) {
    const params = new URLSearchParams({ kw: keyword });
    if (searchLimit) params.set('searchLimit', String(searchLimit));
    return this.requestJson(`/search/aggregated?${params.toString()}`);
  },

  searchSingle(sourceId, keyword, searchLimit) {
    const params = new URLSearchParams({ sourceId: String(sourceId), kw: keyword });
    if (searchLimit) params.set('searchLimit', String(searchLimit));
    return this.requestJson(`/search/single?${params.toString()}`);
  },

  previewToc(url) {
    return this.requestJson(`/book-toc?url=${encodeURIComponent(url)}`);
  },

  submitDownload(params) {
    return this.requestJson(`/book-fetch?${params.toString()}`);
  },

  submitBatchDownload(payload) {
    return this.requestJson('/batch-download', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });
  },

  getTasks() {
    return this.requestJson('/tasks');
  },

  cancelTask(taskId) {
    return this.requestJson(`/tasks/cancel?taskId=${encodeURIComponent(taskId)}`, { method: 'POST' });
  },

  clearFinishedTasks() {
    return this.requestJson('/tasks/clear', { method: 'POST' });
  },

  getSuggestions(kw) {
    return this.requestJson(`/suggestion?kw=${encodeURIComponent(kw)}`);
  },

  getSources() {
    return this.requestJson('/sources');
  },

  checkSources() {
    return this.requestJson('/sources/check');
  },

  getRuleFiles() {
    return this.requestJson('/sources/files');
  },

  reloadSources() {
    return this.requestJson('/sources/reload', { method: 'POST' });
  },

  getLogs(source = 'runtime', limit = 300) {
    return this.requestJson(`/logs?source=${encodeURIComponent(source)}&limit=${encodeURIComponent(limit)}`);
  },

  clearRuntimeLogs() {
    return this.requestJson('/logs/clear', { method: 'POST' });
  }
};

export default Api;
