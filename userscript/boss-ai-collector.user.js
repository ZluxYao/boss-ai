// ==UserScript==
// @name         Boss AI Browser Worker
// @namespace    local.bossai.app
// @version      0.5.4
// @description  执行 Boss AI 客户端下发的岗位采集任务
// @match        https://www.zhipin.com/*
// @grant        GM_xmlhttpRequest
// @grant        GM_getValue
// @grant        GM_setValue
// @grant        GM_registerMenuCommand
// @connect      127.0.0.1
// @connect      localhost
// @run-at       document-idle
// ==/UserScript==

(function () {
  'use strict';

  const API_BASES = [17890, 17891, 17892, 17893, 17894].map((port) => `http://127.0.0.1:${port}/api/v1`);
  let activeAPIBase = GM_getValue('apiBase', API_BASES[0]);
  const WORKER_VERSION = '0.5.4';
  const workerId = getOrCreateWorkerId();
  const tabId = getOrCreateTabId();
  const leaderKey = 'workerLeader';
  const detailSessionKey = 'boss-ai-current-detail';
  let panel;
  let running = false;
  let verificationHits = 0;

  GM_registerMenuCommand('配置 Boss AI 访问令牌', configureToken);
  GM_registerMenuCommand('立即检查采集任务', () => tick(true));

  createPanel();
  window.setInterval(() => tick(false), 5000);
  window.setTimeout(() => tick(true), 800);

  function getOrCreateWorkerId() {
    const existing = GM_getValue('workerId', '');
    if (existing) return existing;
    const id = crypto.randomUUID ? crypto.randomUUID() : `worker-${Date.now()}-${Math.random()}`;
    GM_setValue('workerId', id);
    return id;
  }

  function getOrCreateTabId() {
    const existing = sessionStorage.getItem('boss-ai-tab-id');
    if (existing) return existing;
    const value = crypto.randomUUID ? crypto.randomUUID() : `tab-${Date.now()}-${Math.random()}`;
    sessionStorage.setItem('boss-ai-tab-id', value);
    return value;
  }

  // 多个 BOSS 标签页共享油猴存储，只允许一个标签页成为 Worker 主控。
  function acquireLeadership() {
    const now = Date.now();
    const current = GM_getValue(leaderKey, null);
    if (current?.tabId && current.tabId !== tabId && current.expiresAt > now) return false;
    GM_setValue(leaderKey, { tabId, expiresAt: now + 12000 });
    return GM_getValue(leaderKey, null)?.tabId === tabId;
  }

  function configureToken() {
    const current = GM_getValue('collectorToken', '');
    const value = window.prompt('请输入 Boss AI 客户端“设置”页面中的油猴访问令牌：', current);
    if (value !== null) {
      GM_setValue('collectorToken', value.trim());
      setStatus(value.trim() ? '令牌已保存，正在连接本地服务' : '访问令牌已清空', 'waiting');
      tick(true);
    }
  }

  function createPanel() {
    panel = document.createElement('div');
    panel.id = 'boss-ai-worker-panel';
    panel.innerHTML = `
      <div class="boss-ai-title">Boss AI Worker</div>
      <div class="boss-ai-status">等待本地任务</div>
      <button type="button" class="boss-ai-config">设置令牌</button>
    `;
    const style = document.createElement('style');
    style.textContent = `
      #boss-ai-worker-panel { position: fixed; right: 18px; bottom: 18px; z-index: 2147483647;
        width: 240px; padding: 12px; color: #1f2937; background: #fff; border: 1px solid #d1d5db;
        border-left: 4px solid #1677ff; box-shadow: 0 6px 24px rgba(0,0,0,.14); font: 13px/1.45 sans-serif; }
      #boss-ai-worker-panel .boss-ai-title { font-weight: 700; margin-bottom: 5px; }
      #boss-ai-worker-panel .boss-ai-status { color: #4b5563; overflow-wrap: anywhere; }
      #boss-ai-worker-panel .boss-ai-config { margin-top: 8px; border: 0; padding: 5px 8px;
        color: #fff; background: #1677ff; cursor: pointer; }
      #boss-ai-worker-panel[data-state="error"] { border-left-color: #d92d20; }
      #boss-ai-worker-panel[data-state="running"] { border-left-color: #079455; }
    `;
    document.head.appendChild(style);
    document.body.appendChild(panel);
    panel.querySelector('.boss-ai-config').addEventListener('click', configureToken);
  }

  function setStatus(message, state = 'running') {
    if (!panel) return;
    panel.dataset.state = state;
    panel.querySelector('.boss-ai-status').textContent = message;
  }

  async function tick(force) {
    // 强制检查只负责立即触发，不能绕过互斥，否则可能并发领取多个详情项。
    if (running) return;
    const token = GM_getValue('collectorToken', '');
    if (!token) {
      setStatus('请先设置客户端显示的访问令牌', 'waiting');
      return;
    }
    if (!acquireLeadership()) {
      setStatus('由另一个 BOSS 标签页执行采集', 'waiting');
      return;
    }

    running = true;
    try {
      // Worker 心跳与任务无关，空闲时客户端也能检测到油猴在线。
      await api('POST', '/collector/heartbeat', { taskId: '', workerId, currentUrl: location.href, version: WORKER_VERSION });
      const active = await api('GET', '/collector/active-task');
      if (active.status === 204) {
        setStatus('本地服务在线，暂无采集任务', 'waiting');
        return;
      }
      const { task, startUrl } = active.body;
      await api('POST', '/collector/heartbeat', { taskId: task.id, workerId, currentUrl: location.href, version: WORKER_VERSION });

      const verification = detectVerificationPage();
      if (verification.detected) {
        verificationHits += 1;
        if (verificationHits < 3) {
          setStatus(`疑似平台验证，正在复检 ${verificationHits}/3`, 'waiting');
          window.setTimeout(() => tick(true), 1200);
          return;
        }
        await pauseTask(task.id, `检测到可见的平台验证：${verification.reason}`);
        return;
      }
      verificationHits = 0;

      if (task.status === 'pending') {
        setStatus(`正在进入“${task.plan.keyword}”搜索页`);
        navigate(startUrl, task.plan.intervalMs);
        return;
      }
      if (task.status === 'listing') {
        await collectListing(task);
        return;
      }
      if (task.status === 'detail') {
        await collectDetails(task);
      }
    } catch (error) {
      setStatus(`连接失败：${error.message}`, 'error');
    } finally {
      running = false;
    }
  }

  function detectVerificationPage() {
    const pathLooksBlocked = /\/web\/user|\/verify|\/captcha/i.test(location.pathname);
    const selectors = [
      '.login-register-content', '.verify-wrap', '.captcha-container',
      '[class*="slider-verify"]', '[class*="verify-dialog"]', '[class*="captcha-dialog"]',
    ];
    const visible = selectors.flatMap((selector) => [...document.querySelectorAll(selector)]).find(isVisibleElement);
    const visibleText = normalizeBossText(visible?.textContent || '');
    const blockedText = /登录后继续|安全验证|滑动验证|请完成验证|访问异常/.test(visibleText);
    if (visible && blockedText) return { detected: true, reason: visibleText.slice(0, 60) || '验证控件' };
    if (pathLooksBlocked) {
      const pageText = normalizeBossText(document.body?.innerText || '');
      if (/登录后继续|安全验证|滑动验证|请完成验证|访问异常/.test(pageText)) {
        return { detected: true, reason: `验证页面 ${location.pathname}` };
      }
    }
    return { detected: false, reason: '' };
  }

  function isVisibleElement(element) {
    if (!element) return false;
    const style = getComputedStyle(element);
    const rect = element.getBoundingClientRect();
    return style.display !== 'none' && style.visibility !== 'hidden' && Number(style.opacity || 1) > 0 && rect.width > 4 && rect.height > 4;
  }

  async function collectListing(task) {
    if (isDetailPage()) {
      setStatus('任务仍在列表阶段，正在返回搜索页');
      navigate(buildSearchURL(task.plan), task.plan.intervalMs);
      return;
    }
    const markerKey = `boss-ai-listing-${task.id}-${location.href}`;
    const previous = sessionStorage.getItem(markerKey);
    if (previous) {
      const result = JSON.parse(previous);
      if (result.nextUrl) navigate(result.nextUrl, task.plan.intervalMs);
      else await collectDetails({ ...task, status: 'detail' });
      return;
    }

    const rawJobs = await loadListingJobs(task);
    if (rawJobs.length === 0) {
      await pauseTask(task.id, '搜索结果页未识别到岗位卡片，页面结构可能已变化');
      return;
    }
    const jobs = rawJobs.filter((item) => matchesJobPlan(item, task.plan));
    const nextLink = findNextPageLink();
    const nextPage = task.currentPage + 1;
    const nextCandidate = nextPage >= task.plan.maxPages ? '' : (nextLink?.href || '');

    setStatus(`第 ${nextPage} 页扫描 ${rawJobs.length} 个，符合 ${jobs.length} 个`);
    const result = await api('POST', '/collector/listing', {
      taskId: task.id,
      page: nextPage,
      scanned: rawJobs.length,
      currentUrl: location.href,
      nextUrl: nextCandidate,
      jobs,
    });
    const nextUrl = result.body?.status === 'listing' ? nextCandidate : '';
    setStatus(`已扫描 ${result.body?.scannedJobs ?? task.scannedJobs + rawJobs.length}/${task.plan.maxScanJobs}，符合 ${result.body?.collectedJobs ?? task.collectedJobs + jobs.length}/${task.plan.maxJobs}`);
    sessionStorage.setItem(markerKey, JSON.stringify({ nextUrl }));
    if (nextUrl) navigate(nextUrl, task.plan.intervalMs);
    else window.setTimeout(() => tick(true), task.plan.intervalMs);
  }

  // 模拟用户逐步浏览列表，持续收集懒加载出来的岗位卡片。
  async function loadListingJobs(task) {
    const maxScanJobs = task.plan.maxScanJobs || 200;
    const remainingScan = Math.max(0, maxScanJobs - (task.scannedJobs || 0));
    const remainingTarget = Math.max(0, task.plan.maxJobs - task.collectedJobs);
    const seen = new Map();
    let stableRounds = 0;
    let previousCount = -1;

    for (let step = 0; step < 80 && seen.size < remainingScan; step += 1) {
      for (const card of findJobCards()) {
        const item = extractListJob(card);
        if (item.sourceUrl && item.title && !seen.has(item.sourceUrl)) seen.set(item.sourceUrl, item);
        if (seen.size >= remainingScan) break;
      }

      const values = [...seen.values()];
      const candidates = values.filter((item) => matchesJobPlan(item, task.plan));
      const hasUnknownSalary = candidates.some((item) => hasPrivateDigits(item.salaryText));
      setStatus(`模拟浏览中：已扫描 ${Math.min((task.scannedJobs || 0) + seen.size, maxScanJobs)}/${maxScanJobs}，候选 ${candidates.length}`);
      if ((!hasUnknownSalary && candidates.length >= remainingTarget) || seen.size >= remainingScan) break;

      const canMove = scrollListingStep();
      stableRounds = seen.size === previousCount && !canMove ? stableRounds + 1 : 0;
      if (stableRounds >= 3) break;
      previousCount = seen.size;
      await waitForListing(task.plan.intervalMs);
    }
    return [...seen.values()];
  }

  function matchesJobPlan(item, plan) {
    return (!plan.jobType || item.jobType === plan.jobType) && matchesEducation(item.educationText, plan.education) && matchesPayPlan(item.salaryText, plan);
  }

  function matchesEducation(actual, expected) {
    if (!expected) return true;
    const normalize = (value) => ({ '初中': '初中及以下', '中专': '中专/中技', '中技': '中专/中技' }[value] || value || '');
    return normalize(actual) === normalize(expected);
  }

  function scrollListingStep() {
    const root = document.scrollingElement || document.documentElement;
    const candidates = [root, ...document.querySelectorAll('.search-job-result, .job-list-box, [class*="job-list"], [class*="search-result"]')];
    const container = candidates.reduce((best, item) => scrollRange(item) > scrollRange(best) ? item : best, root);
    const viewport = container === root ? window.innerHeight : container.clientHeight;
    const distance = Math.max(320, Math.round(viewport * (0.58 + Math.random() * 0.24)));
    const before = container === root ? window.scrollY : container.scrollTop;
    const maximum = Math.max(0, container.scrollHeight - viewport);
    const target = Math.min(maximum, before + distance);
    if (container === root) window.scrollTo({ top: target, behavior: 'smooth' });
    else container.scrollTo({ top: target, behavior: 'smooth' });
    return target > before + 4;
  }

  function scrollRange(element) {
    return Math.max(0, (element?.scrollHeight || 0) - (element?.clientHeight || 0));
  }

  function waitForListing(intervalMs) {
    const base = Math.max(800, Number(intervalMs) || 1000);
    return new Promise((resolve) => window.setTimeout(resolve, base + Math.round(Math.random() * 350)));
  }

  async function collectDetails(task) {
    const currentItem = readCurrentDetail();
    if (currentItem && currentItem.taskId === task.id) {
      if (sameJobURL(location.href, currentItem.sourceUrl)) {
        setStatus(`正在补全岗位详情 ${task.completedDetails + 1}`);
        const job = extractDetailJob();
        await api('POST', `/collector/tasks/${task.id}/details/${currentItem.id}`, { job, error: '' });
        sessionStorage.removeItem(detailSessionKey);
        window.setTimeout(() => tick(true), task.plan.intervalMs);
        return;
      }
      navigate(currentItem.sourceUrl, task.plan.intervalMs);
      return;
    }

    const response = await api('GET', `/collector/tasks/${task.id}/next-detail`);
    if (response.status === 202) {
      setStatus('等待当前岗位详情回报');
      window.setTimeout(() => tick(true), task.plan.intervalMs);
      return;
    }
    if (response.status === 204) {
      setStatus(`采集完成，共 ${task.collectedJobs} 个岗位`, 'waiting');
      return;
    }
    sessionStorage.setItem(detailSessionKey, JSON.stringify(response.body));
    navigate(response.body.sourceUrl, task.plan.intervalMs);
  }

  function findJobCards() {
    const selectors = ['.job-card-wrapper', '.search-job-result li', '.job-list-box li', '[class*="job-card"]'];
    for (const selector of selectors) {
      const nodes = [...document.querySelectorAll(selector)].filter((node) => node.querySelector('a[href*="job_detail"]'));
      if (nodes.length) return nodes;
    }
    return [];
  }

  function extractListJob(card) {
    const link = card.querySelector('a[href*="job_detail"]');
    const sourceUrl = link ? new URL(link.getAttribute('href'), location.origin).href : '';
    const tags = extractTags(card);
    const title = textOf(card, ['.job-name', '[class*="job-name"]', 'a[href*="job_detail"]']);
    const salaryText = rawTextOf(card, ['.salary', '[class*="salary"]']);
    return {
      sourceJobId: jobIdFromURL(sourceUrl),
      sourceUrl,
      title,
      companyName: textOf(card, ['.company-name', '[class*="company-name"]']),
      salaryText,
      locationText: textOf(card, ['.job-area', '[class*="job-area"]']),
      jobType: inferJobType(title, tags),
      tags,
      experienceText: tags.find(isExperience) || '',
      educationText: tags.find(isEducation) || '',
      description: '',
    };
  }

  function extractDetailJob() {
    const sourceUrl = location.href;
    const title = textOf(document, ['.job-primary .name h1', '.name h1', 'h1']);
    const salaryText = rawTextOf(document, ['.job-primary .salary', '.job-banner .salary', '.salary']);
    const tags = extractTags(document.querySelector('.job-primary') || document);
    return {
      sourceJobId: jobIdFromURL(sourceUrl),
      sourceUrl,
      title,
      companyName: textOf(document, ['.sider-company .company-info a[ka="job-detail-company_custompage"]', '.sider-company .company-info a[title]', '[class*="company-name"]']),
      salaryText,
      locationText: textOf(document, ['.job-primary .text-city', '.job-primary a[href*="/guangzhou"]', '.location-address']),
      jobType: inferJobType(title, tags),
      tags,
      experienceText: textOf(document, ['.job-primary .text-experiece']) || tags.find(isExperience) || '',
      educationText: textOf(document, ['.job-primary .text-degree']) || tags.find(isEducation) || '',
      description: textOf(document, ['.job-sec-text', '.job-detail-section .job-sec-text', '[class*="job-detail"]']),
    };
  }

  function extractTags(root) {
    if (!root) return [];
    const selectors = [
      '.tag-list li', '.tag-list span', '.job-info li', '.job-card-info li',
      '.job-card-tags span', '.text-experiece', '.text-degree', '.text-pay',
    ];
    const values = selectors.flatMap((selector) => [...root.querySelectorAll(selector)])
      .map((node) => normalizeBossText(node.textContent || ''))
      .filter(Boolean);
    return [...new Set(values)];
  }

  function inferJobType(title, tags) {
    const content = `${title} ${tags.join(' ')}`;
    if (content.includes('兼职')) return 'part_time';
    if (content.includes('实习') || tags.some((tag) => /^\d+天\/周$|^\d+个月$/.test(tag))) return 'internship';
    return 'full_time';
  }

  function isExperience(value) {
    return /^(经验不限|应届生|在校\/?应届|\d+-\d+年|\d+年以内|\d+年以上)$/.test(value);
  }

  function isEducation(value) {
    return /^(学历不限|初中及以下|初中|中专|高中|大专|本科|硕士|博士)$/.test(value);
  }

  function findNextPageLink() {
    const candidates = [...document.querySelectorAll('a')].filter((link) => {
      const label = `${link.textContent || ''} ${link.getAttribute('aria-label') || ''}`.trim();
      return /下一页|next/i.test(label) || link.querySelector('[class*="arrow-right"]');
    });
    return candidates.find((link) => !link.matches('.disabled, [disabled], [aria-disabled="true"]')) || null;
  }

  function textOf(root, selectors) {
    for (const selector of selectors) {
      const node = root.querySelector(selector);
      const value = normalizeBossText(node?.textContent || '');
      if (value) return value;
    }
    return '';
  }

  function rawTextOf(root, selectors) {
    for (const selector of selectors) {
      const node = root.querySelector(selector);
      const value = (node?.textContent || '').replace(/\s+/g, ' ').trim();
      if (value) return value;
    }
    return '';
  }

  function normalizeBossText(value) {
    return value.replace(/[\uE030-\uE039]/g, (char) => String(char.codePointAt(0) - 0xE030))
      .replace(/\s+/g, ' ').trim();
  }

  function matchesPayPlan(salaryText, plan) {
    const minimum = Number(plan.minPay || plan.minSalaryK || 0);
    let unit = plan.payUnit || '';
    if (!unit && plan.jobType === 'internship') unit = 'day_cny';
    if (!unit && plan.jobType === 'full_time') unit = 'month_k';
    if (!unit && minimum <= 0) return true;

    // 私有字体映射会动态变化，列表页只能作为候选，最终由详情页真实薪资复核。
    if (hasPrivateDigits(salaryText)) return true;
    const compensation = parseCompensation(salaryText);
    if (!compensation || (unit && compensation.unit !== unit)) return false;
    if (minimum <= 0) return true;
    return plan.payStrategy === 'lower_bound'
      ? compensation.min >= minimum
      : compensation.max >= minimum;
  }

  function hasPrivateDigits(value) {
    return /[\uE030-\uE039]/.test(value || '');
  }

  function parseCompensation(salaryText) {
    const normalized = normalizeBossText(salaryText);
    const daily = normalized.match(/(\d+)\s*-\s*(\d+)\s*元\s*\/\s*天/);
    if (daily) return { min: Number(daily[1]), max: Number(daily[2]), unit: 'day_cny' };
    const monthly = normalized.match(/(\d+(?:\.\d+)?)\s*-\s*(\d+(?:\.\d+)?)\s*K/i);
    if (monthly) return { min: Math.round(Number(monthly[1])), max: Math.round(Number(monthly[2])), unit: 'month_k' };
    return null;
  }

  function jobIdFromURL(raw) {
    const match = raw.match(/job_detail\/([^/?#]+?)(?:\.html)?(?:[?#]|$)/);
    return match ? match[1].replace(/\.html$/, '') : '';
  }

  function isDetailPage() {
    return location.pathname.includes('/job_detail/') || Boolean(document.querySelector('.job-sec-text, .job-detail-section'));
  }

  function sameJobURL(left, right) {
    return jobIdFromURL(left) && jobIdFromURL(left) === jobIdFromURL(right);
  }

  function readCurrentDetail() {
    try {
      return JSON.parse(sessionStorage.getItem(detailSessionKey) || 'null');
    } catch {
      return null;
    }
  }

  function buildSearchURL(plan) {
    const target = new URL('/web/geek/jobs', location.origin);
    target.searchParams.set('query', plan.keyword);
    if (plan.cityCode) target.searchParams.set('city', plan.cityCode);
    const jobType = { full_time: '1901', internship: '1902', part_time: '1903' }[plan.jobType];
    const experience = { '应届生': '102', '1年以内': '103', '1-3年': '104', '3-5年': '105', '5-10年': '106', '10年以上': '107' }[plan.experience];
    const degree = { '大专': '202', '本科': '203', '硕士': '204', '博士': '205', '中专/中技': '206', '高中': '207', '初中及以下': '208' }[plan.education];
    if (jobType) target.searchParams.set('jobType', jobType);
    if (experience) target.searchParams.set('experience', experience);
    if (degree) target.searchParams.set('degree', degree);
    return target.href;
  }

  function navigate(url, delay) {
    if (!url || location.href === url) {
      window.setTimeout(() => tick(true), delay);
      return;
    }
    window.setTimeout(() => location.assign(url), Math.max(1000, delay || 1000));
  }

  async function pauseTask(taskId, reason) {
    const response = await api('POST', `/collector/tasks/${taskId}/pause`, { reason });
    setStatus(`${reason}，本地服务将在 ${response.body?.retryInSeconds || 3} 秒后重试`, 'waiting');
  }

  function api(method, path, data) {
    const token = GM_getValue('collectorToken', '');
    const candidates = [activeAPIBase, ...API_BASES.filter((value) => value !== activeAPIBase)];

    return tryCandidate(0);

    function tryCandidate(index) {
      return new Promise((resolve, reject) => {
        const base = candidates[index];
        const retryOrReject = (message) => {
          if (index + 1 < candidates.length) resolve(tryCandidate(index + 1));
          else reject(new Error(message));
        };
        GM_xmlhttpRequest({
          method,
          url: base + path,
          headers: { 'Content-Type': 'application/json', 'X-Boss-AI-Token': token },
          data: data === undefined ? undefined : JSON.stringify(data),
          timeout: 5000,
          onload(response) {
            let body = null;
            if (response.responseText) {
              try { body = JSON.parse(response.responseText); } catch { body = response.responseText; }
            }
            if (response.status >= 200 && response.status < 300) {
              activeAPIBase = base;
              GM_setValue('apiBase', base);
              resolve({ status: response.status, body });
            } else {
              reject(new Error(body?.error || `HTTP ${response.status}`));
            }
          },
          onerror: () => retryOrReject('无法连接本地 Boss AI 服务'),
          ontimeout: () => retryOrReject('本地服务请求超时'),
        });
      });
    }
  }
})();
