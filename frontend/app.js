/* =====================================================================
   Реддит-платформа — клиентская логика.
   Все запросы идут на относительные URL /api/... (проксируются Nginx
   в API Gateway без CORS). Никаких внешних библиотек.
   ===================================================================== */
"use strict";

const API = "/api";
const TOKEN_KEY = "reddit_token";

/* ------------------------- Состояние ------------------------- */
const state = {
  token: localStorage.getItem(TOKEN_KEY) || "",
  user: null,
  communities: [],
  currentCommunityId: null,
  posts: [],
  scores: {},        // key: "post:<id>" -> {score, upvotes, downvotes}
  myVotes: {},       // key: "post:<id>" -> последнее отправленное направление
  currentPost: null,
  comments: [],
  replyTo: null,
  logFilter: "",
  logTimer: null,
  joinedSubreddits: {}, // key: id -> true
};

/* ------------------------- Утилиты ------------------------- */
const $ = (id) => document.getElementById(id);

function escapeHtml(value) {
  return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[ch]));
}

function formatDate(iso) {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleString("ru-RU", {
    day: "2-digit", month: "2-digit", year: "numeric",
    hour: "2-digit", minute: "2-digit",
  });
}

function formatLogTime(iso) {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleTimeString("ru-RU", { hour12: false }) + "." +
    String(d.getMilliseconds()).padStart(3, "0");
}

let toastTimer = null;
function toast(message, isError = false) {
  const el = $("toast");
  el.textContent = message;
  el.classList.toggle("error", isError);
  el.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.classList.remove("show"), 3500);
}

function setError(id, message) {
  const el = $(id);
  if (!el) return;
  if (message) {
    el.textContent = message;
    el.classList.remove("hidden");
  } else {
    el.textContent = "";
    el.classList.add("hidden");
  }
}

function show(elementId, visible) {
  $(elementId).classList.toggle("hidden", !visible);
}

/* ------------------------- HTTP ------------------------- */
class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

function describeFailure(status, serverMessage) {
  const base = serverMessage ? `: ${serverMessage}` : "";
  switch (status) {
    case 400: return `Некорректный запрос${base}`;
    case 401: return `Требуется вход${base}`;
    case 403: return `Доступ запрещён${base}`;
    case 404: return `Не найдено${base}`;
    case 409: return `Конфликт${base}`;
    case 422: return `Проверьте данные${base}`;
    default:
      if (status >= 500) return `Ошибка сервера${base}`;
      return `Ошибка ${status}${base}`;
  }
}

async function api(path, { method = "GET", body, auth = false } = {}) {
  const headers = {};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (auth || state.token) headers["Authorization"] = `Bearer ${state.token}`;

  let response;
  try {
    response = await fetch(`${API}${path}`, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError(0, "Сервер недоступен. Проверьте, что запущен docker compose up");
  }

  let data = null;
  const text = await response.text();
  if (text) {
    try { data = JSON.parse(text); } catch { data = null; }
  }

  if (!response.ok) {
    const serverMessage = data && typeof data.error === "string" ? data.error : "";
    throw new ApiError(response.status, describeFailure(response.status, serverMessage));
  }
  return data;
}

/* ------------------------- Сессия ------------------------- */
function saveToken(token) {
  state.token = token || "";
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

async function loadProfile() {
  state.user = null;
  if (!state.token) return;
  try {
    state.user = await api("/me", { auth: true });
  } catch (err) {
    if (err instanceof ApiError && (err.status === 401 || err.status === 404)) {
      saveToken("");
    } else {
      console.warn("Не удалось загрузить профиль:", err);
    }
  }
}

function requireAuth() {
  if (state.user) return true;
  toast("Войдите, чтобы выполнить это действие", true);
  openAuthModal("login");
  return false;
}

/* ------------------------- Вход / регистрация ------------------------- */
function openAuthModal(mode) {
  const overlay = $("auth-overlay");
  show("login-form", mode === "login");
  show("register-form", mode === "register");
  setError("login-error", "");
  setError("register-error", "");
  overlay.classList.remove("hidden");
  (mode === "login" ? $("login-identifier") : $("register-username")).focus();
}

function closeAuthModal() {
  $("auth-overlay").classList.add("hidden");
}

async function handleLogin(event) {
  event.preventDefault();
  setError("login-error", "");
  const identifier = $("login-identifier").value.trim();
  const password = $("login-password").value;
  if (!identifier || !password) {
    setError("login-error", "Введите имя пользователя (или email) и пароль");
    return;
  }
  const button = $("login-submit");
  button.disabled = true;
  try {
    const body = { password };
    if (identifier.includes("@")) body.email = identifier;
    else body.username = identifier;
    const data = await api("/login", { method: "POST", body });
    saveToken(data.token);
    state.user = data.user || null;
    closeAuthModal();
    renderAuthZone();
    await renderCommunityComposer();
    toast(`Вы вошли как ${(data.user && data.user.username) || "пользователь"}`);
  } catch (err) {
    setError("login-error", err.message || "Не удалось войти");
  } finally {
    button.disabled = false;
  }
}

async function handleRegister(event) {
  event.preventDefault();
  setError("register-error", "");
  const username = $("register-username").value.trim();
  const email = $("register-email").value.trim();
  const password = $("register-password").value;
  if (!username || !email || !password) {
    setError("register-error", "Заполните все поля");
    return;
  }
  if (password.length < 6) {
    setError("register-error", "Пароль должен быть не короче 6 символов");
    return;
  }
  const button = $("register-submit");
  button.disabled = true;
  try {
    await api("/register", { method: "POST", body: { username, email, password } });
    // После успешной регистрации сразу входим по тем же данным.
    const body = { username, password };
    const data = await api("/login", { method: "POST", body });
    saveToken(data.token);
    state.user = data.user || null;
    closeAuthModal();
    renderAuthZone();
    await renderCommunityComposer();
    toast("Регистрация выполнена, вы вошли в систему");
  } catch (err) {
    setError("register-error", err.message || "Не удалось зарегистрироваться");
  } finally {
    button.disabled = false;
  }
}

function handleLogout() {
  saveToken("");
  state.user = null;
  renderAuthZone();
  renderCommunityComposer();
  toast("Вы вышли из системы");
}

/* ------------------------- Сообщества ------------------------- */
async function loadCommunities() {
  const list = $("community-list");
  list.innerHTML = '<div class="loader"><span class="spinner"></span>Загрузка сообществ…</div>';
  try {
    const data = await api("/subreddits");
    state.communities = Array.isArray(data) ? data : [];
    renderCommunityList();
  } catch (err) {
    list.innerHTML = `<div class="empty-state"><div class="empty-icon">!</div>
      <h3>Не удалось загрузить сообщества</h3>
      <p>${escapeHtml(err.message || "Попробуйте обновить страницу")}</p></div>`;
  }
}

function renderCommunityList() {
  const list = $("community-list");
  if (!state.communities.length) {
    list.innerHTML = `<div class="empty-state" style="padding:24px 10px">
      <h3>Сообществ пока нет</h3>
      <p>Создайте первое сообщество кнопкой «Создать».</p></div>`;
    return;
  }
  list.innerHTML = state.communities.map((c) => `
    <div class="item community-item${c.id === state.currentCommunityId ? " is-active" : ""}" data-id="${escapeHtml(c.id)}">
      <div class="community-avatar">${escapeHtml((c.name || "?").slice(0, 2))}</div>
      <div class="community-meta">
        <div class="community-name">${escapeHtml(c.name)}</div>
        <div class="community-desc">${escapeHtml(c.description || "без описания")}</div>
      </div>
      <div class="community-count">👥 ${Number(c.member_count ?? 0)}</div>
    </div>`).join("");

  list.querySelectorAll(".community-item").forEach((el) => {
    el.addEventListener("click", () => selectCommunity(el.dataset.id));
  });
}

function renderCommunityComposer() {
  const guest = !state.user;
  $("open-community-form").disabled = guest;
  show("post-login-hint", guest);
  show("post-form", !guest);
  $("comment-login-hint").hidden = !guest;
  $("comment-form").classList.toggle("hidden", guest);
}

async function handleCreateCommunity(event) {
  event.preventDefault();
  setError("community-error", "");
  const name = $("community-name").value.trim();
  const description = $("community-desc").value.trim();
  if (name.length < 3) {
    setError("community-error", "Название должно быть не короче 3 символов");
    return;
  }
  const button = event.target.querySelector('button[type="submit"]');
  button.disabled = true;
  try {
    const created = await api("/subreddits", { method: "POST", body: { name, description } });
    $("community-form").classList.add("hidden");
    $("community-name").value = "";
    $("community-desc").value = "";
    await loadCommunities();
    if (created && created.id) await selectCommunity(created.id);
    toast(`Сообщество «${(created && created.name) || name}» создано`);
  } catch (err) {
    setError("community-error", err.message || "Не удалось создать сообщество");
  } finally {
    button.disabled = false;
  }
}

async function updateJoinButton(id) {
  const btn = $("join-btn");
  if (!btn) return;
  // Simple local state tracker for joined subreddits
  const isJoined = !!state.joinedSubreddits[id];
  btn.textContent = isJoined ? "Отписаться" : "Подписаться";
  btn.onclick = () => (isJoined ? leaveCommunity(id) : joinCommunity(id));
}

async function joinCommunity(id) {
  if (!requireAuth()) return;
  try {
    await api(`/subreddits/${encodeURIComponent(id)}/join`, { method: "POST", body: {} });
    state.joinedSubreddits[id] = true;
    toast("Вы подписались на сообщество");
    updateJoinButton(id);
    await loadCommunities();
  } catch (err) {
    toast(err.message || "Не удалось подписаться", true);
  }
}

async function leaveCommunity(id) {
  try {
    await api(`/subreddits/${encodeURIComponent(id)}/join`, { method: "DELETE", auth: true });
    delete state.joinedSubreddits[id];
    toast("Вы отписались от сообщества");
    updateJoinButton(id);
    await loadCommunities();
  } catch (err) {
    toast(err.message || "Не удалось отписаться", true);
  }
}

async function selectCommunity(id) {
  state.currentCommunityId = id;
  state.posts = [];
  state.scores = {};
  state.myVotes = {};
  show("no-community", false);
  show("community-view", true);
  show("post-detail", false);
  renderCommunityList();
  renderCommunityBanner();
  await loadPosts();
}

function currentCommunity() {
  return state.communities.find((c) => c.id === state.currentCommunityId) || null;
}

function renderCommunityBanner() {
  const c = currentCommunity();
  if (!c) return;
  $("community-banner").innerHTML = `
    <div class="community-avatar">${escapeHtml((c.name || "?").slice(0, 2))}</div>
    <div class="banner-meta">
      <div class="banner-title">${escapeHtml(c.name)}</div>
      <div class="banner-sub">${escapeHtml(c.description || "без описания")} · участников: ${Number(c.member_count ?? 0)}</div>
    </div>
    <div class="banner-actions">
      <button class="btn btn-ghost btn-sm" id="join-btn">Подписаться</button>
    </div>`;
  updateJoinButton(c.id);
}

/* ------------------------- Публикации ------------------------- */
async function loadPosts() {
  const list = $("post-list");
  list.innerHTML = '<div class="loader"><span class="spinner"></span>Загрузка публикаций…</div>';
  try {
    const data = await api(`/subreddits/${encodeURIComponent(state.currentCommunityId)}/posts`);
    state.posts = Array.isArray(data) ? data : [];
    await refreshAllScores();
    renderPostList();
  } catch (err) {
    list.innerHTML = `<div class="empty-state"><div class="empty-icon">!</div>
      <h3>Не удалось загрузить публикации</h3>
      <p>${escapeHtml(err.message || "Попробуйте ещё раз")}</p></div>`;
  }
}

async function refreshAllScores() {
  await Promise.all(state.posts.map(async (p) => {
    try {
      state.scores[`post:${p.id}`] = await api(`/votes/post/${encodeURIComponent(p.id)}`);
    } catch {
      state.scores[`post:${p.id}`] = { score: 0, upvotes: 0, downvotes: 0 };
    }
  }));
}

function scoreBadge(score) {
  const cls = score > 0 ? " pos" : score < 0 ? " neg" : "";
  return `<span class="vote-score${cls}">${Number(score)}</span>`;
}

function renderPostList() {
  const list = $("post-list");
  if (!state.posts.length) {
    list.innerHTML = `<div class="empty-state"><div class="empty-icon">◌</div>
      <h3>Публикаций пока нет</h3>
      <p>Станьте первым: создайте публикацию через форму выше.</p></div>`;
    return;
  }
  list.innerHTML = state.posts.map((p) => {
    const score = state.scores[`post:${p.id}`] || { score: 0 };
    return `
    <article class="item post-item" data-id="${escapeHtml(p.id)}">
      <div class="post-top">
        <span class="post-title" data-action="open">${escapeHtml(p.title)}</span>
        <span class="post-meta">${formatDate(p.created_at)}</span>
      </div>
      ${p.content ? `<div class="post-body">${escapeHtml(p.content)}</div>` : ""}
      ${p.url ? `<a class="post-link" href="${escapeHtml(p.url)}" target="_blank" rel="noopener noreferrer">${escapeHtml(p.url)}</a>` : ""}
      <div class="post-foot">
        <div class="vote-box">
          <button class="vote-btn" data-action="up" title="Голосовать за">▲</button>
          ${scoreBadge(score.score)}
          <button class="vote-btn" data-action="down" title="Голосовать против">▼</button>
        </div>
        <button class="comments-link" data-action="open">💬 Комментарии</button>
      </div>
    </article>`;
  }).join("");

  list.querySelectorAll(".post-item").forEach((el) => {
    const id = el.dataset.id;
    el.querySelectorAll("[data-action]").forEach((btn) => {
      btn.addEventListener("click", (ev) => {
        ev.stopPropagation();
        const action = btn.dataset.action;
        if (action === "open") openPost(id);
        else votePost(id, action === "up" ? 1 : -1);
      });
    });
  });
}

async function votePost(postId, direction) {
  if (!requireAuth()) return;
  const key = `post:${postId}`;
  const next = state.myVotes[key] === direction ? 0 : direction; // повторный клик отменяет голос
  try {
    await api("/votes", {
      method: "POST",
      auth: true,
      body: { target_type: "post", target_id: postId, direction: next },
    });
    state.myVotes[key] = next;
    state.scores[key] = await api(`/votes/post/${encodeURIComponent(postId)}`);
    renderPostList();
  } catch (err) {
    toast(err.message || "Не удалось проголосовать", true);
  }
}

async function handleCreatePost(event) {
  event.preventDefault();
  setError("post-error", "");
  const title = $("post-title").value.trim();
  const content = $("post-content").value.trim();
  const url = $("post-url").value.trim();
  if (title.length < 3) {
    setError("post-error", "Заголовок должен быть не короче 3 символов");
    return;
  }
  if (!content && !url) {
    setError("post-error", "Добавьте текст или ссылку");
    return;
  }
  const button = event.target.querySelector('button[type="submit"]');
  button.disabled = true;
  try {
    await api("/posts", {
      method: "POST",
      auth: true,
      body: {
        subreddit_id: state.currentCommunityId,
        title,
        content,
        url,
      },
    });
    $("post-form").reset();
    await loadPosts();
    toast("Публикация создана");
  } catch (err) {
    setError("post-error", err.message || "Не удалось создать публикацию");
  } finally {
    button.disabled = false;
  }
}

/* ------------------------- Пост + комментарии ------------------------- */
async function openPost(postId) {
  show("community-view", false);
  show("post-detail", true);
  $("post-detail-body").innerHTML = '<div class="loader"><span class="spinner"></span>Загрузка публикации…</div>';
  $("comment-list").innerHTML = "";

  try {
    const [post, comments] = await Promise.all([
      api(`/posts/${encodeURIComponent(postId)}`),
      api(`/posts/${encodeURIComponent(postId)}/comments`),
    ]);
    state.currentPost = post;
    state.comments = Array.isArray(comments) ? comments : [];
    state.replyTo = null;
    renderPostDetail();
    renderComments();
  } catch (err) {
    $("post-detail-body").innerHTML = `<div class="empty-state"><div class="empty-icon">!</div>
      <h3>Не удалось открыть публикацию</h3>
      <p>${escapeHtml(err.message || "")}</p></div>`;
  }
}

function renderPostDetail() {
  const p = state.currentPost;
  if (!p) return;
  const communityName = currentCommunity() ? currentCommunity().name : "";
  $("post-detail-body").innerHTML = `
    <article class="item post-item">
      <div class="post-top">
        <span class="post-meta">${escapeHtml(communityName)} · ${formatDate(p.created_at)}</span>
      </div>
      <h3 style="margin-top:6px">${escapeHtml(p.title)}</h3>
      ${p.content ? `<div class="post-body">${escapeHtml(p.content)}</div>` : ""}
      ${p.url ? `<a class="post-link" href="${escapeHtml(p.url)}" target="_blank" rel="noopener noreferrer">${escapeHtml(p.url)}</a>` : ""}
    </article>`;
}

function renderComments() {
  const list = $("comment-list");
  if (!state.comments.length) {
    list.innerHTML = `<div class="empty-state" style="padding:24px 10px">
      <h3>Комментариев пока нет</h3>
      <p>Напишите первый комментарий.</p></div>`;
    return;
  }

  const byParent = {};
  for (const c of state.comments) {
    const key = c.parent_id || "";
    (byParent[key] = byParent[key] || []).push(c);
  }

  const renderBranch = (parentId, depth) => {
    const children = byParent[parentId] || [];
    return children.map((c) => `
      <div class="item comment-item${depth > 0 ? " nested" : ""}">
        <div class="comment-author">${escapeHtml(shortId(c.author_id))} · ${formatDate(c.created_at)}</div>
        <div class="comment-text">${escapeHtml(c.content)}</div>
        <div style="margin-top:6px; display:flex; gap:10px;">
          <button class="comments-link" data-reply="${escapeHtml(c.id)}">Ответить</button>
          ${(state.user && state.user.id === c.author_id) ? `<button class="comments-link" data-delete="${escapeHtml(c.id)}" style="color:var(--err)">Удалить</button>` : ""}
        </div>
        ${renderBranch(c.id, depth + 1)}
      </div>`).join("");
  };

  list.innerHTML = renderBranch("", 0);
  list.querySelectorAll("[data-reply]").forEach((btn) => {
    btn.addEventListener("click", () => {
      if (!requireAuth()) return;
      state.replyTo = btn.dataset.reply;
      $("reply-target").textContent = `Ответ на комментарий ${shortId(state.replyTo)}`;
      show("reply-target-row", true);
      $("comment-content").focus();
    });
  });
  list.querySelectorAll("[data-delete]").forEach((btn) => {
    btn.addEventListener("click", () => deleteComment(btn.dataset.delete));
  });
}

async function deleteComment(id) {
  if (!confirm("Удалить этот комментарий?")) return;
  try {
    await api(`/comments/${encodeURIComponent(id)}`, { method: "DELETE", auth: true });
    toast("Комментарий удалён");
    await openPost(state.currentPost.id);
  } catch (err) {
    toast(err.message || "Не удалось удалить комментарий", true);
  }
}

function shortId(id) {
  return id ? `пользователь ${String(id).slice(0, 8)}` : "пользователь";
}

async function handleCreateComment(event) {
  event.preventDefault();
  setError("comment-error", "");
  const content = $("comment-content").value.trim();
  if (!content) {
    setError("comment-error", "Комментарий не может быть пустым");
    return;
  }
  const button = event.target.querySelector('button[type="submit"]');
  button.disabled = true;
  try {
    const body = { content };
    if (state.replyTo) body.parent_id = state.replyTo;
    await api(`/posts/${encodeURIComponent(state.currentPost.id)}/comments`, {
      method: "POST",
      auth: true,
      body,
    });
    $("comment-content").value = "";
    state.replyTo = null;
    show("reply-target-row", false);
    const comments = await api(`/posts/${encodeURIComponent(state.currentPost.id)}/comments`);
    state.comments = Array.isArray(comments) ? comments : [];
    renderComments();
    toast("Комментарий добавлен");
  } catch (err) {
    setError("comment-error", err.message || "Не удалось добавить комментарий");
  } finally {
    button.disabled = false;
  }
}

/* ------------------------- Шапка: профиль ------------------------- */
function renderAuthZone() {
  const zone = $("auth-zone");
  if (state.user) {
    zone.innerHTML = `
      <div class="auth-card">
        <div class="auth-user">
          <div class="auth-avatar">${escapeHtml((state.user.username || "?").slice(0, 1))}</div>
          <div>
            <div class="auth-name">${escapeHtml(state.user.username)}</div>
            <div class="hint" style="font-size:11.5px">${escapeHtml(state.user.email || "")}</div>
          </div>
        </div>
        <button class="btn btn-ghost btn-sm" id="logout-btn">Выйти</button>
      </div>`;
    $("logout-btn").addEventListener("click", handleLogout);
  } else {
    zone.innerHTML = `
      <div class="auth-prompt">
        <button class="btn btn-ghost btn-sm" id="login-btn">Войти</button>
        <button class="btn btn-primary btn-sm" id="register-btn">Регистрация</button>
      </div>`;
    $("login-btn").addEventListener("click", () => openAuthModal("login"));
    $("register-btn").addEventListener("click", () => openAuthModal("register"));
  }
}

/* ------------------------- Вкладки ------------------------- */
function switchTab(tab) {
  const isLogs = tab === "logs";
  $("tab-app").classList.toggle("is-active", !isLogs);
  $("tab-logs").classList.toggle("is-active", isLogs);
  $("tab-app").setAttribute("aria-selected", String(!isLogs));
  $("tab-logs").setAttribute("aria-selected", String(isLogs));
  show("view-app", !isLogs);
  show("view-logs", isLogs);
  if (isLogs) {
    fetchLog();
    startLogTimer();
  } else {
    stopLogTimer();
  }
}

/* ------------------------- API LOG ------------------------- */
function startLogTimer() {
  stopLogTimer();
  state.logTimer = setInterval(() => {
    if ($("log-autorefresh").checked) fetchLog();
  }, 2500);
}

function stopLogTimer() {
  if (state.logTimer) {
    clearInterval(state.logTimer);
    state.logTimer = null;
  }
}

function statusClass(status) {
  if (status >= 500) return "status-err";
  if (status >= 400) return "status-err";
  if (status >= 300) return "status-redirect";
  return "status-ok";
}

async function fetchLog() {
  const statusEl = $("log-status");
  statusEl.textContent = "обновление…";
  try {
    const data = await api("/dev/api-logs");
    const records = Array.isArray(data.records) ? data.records : [];
    renderLog(records);
    statusEl.textContent = `записей: ${records.length}`;
    show("log-error-state", false);
  } catch (err) {
    statusEl.textContent = "ошибка обновления";
    $("log-error-text").textContent = err.message || "Проверьте, что API Gateway запущен";
    show("log-error-state", true);
    show("log-empty", false);
  }
}

function renderLog(records) {
  const filter = state.logFilter.trim().toLowerCase();
  const visible = filter ? records.filter((r) => (r.path || "").toLowerCase().includes(filter)) : records;

  show("log-error-state", false);
  show("log-empty", visible.length === 0);

  const tbody = $("log-tbody");
  tbody.innerHTML = visible.map((r) => `
    <tr class="${r.status >= 400 ? "is-error" : ""}">
      <td class="col-time">${escapeHtml(formatLogTime(r.time))}</td>
      <td><span class="method-badge">${escapeHtml(r.method)}</span></td>
      <td class="col-path">${escapeHtml(r.path)}</td>
      <td><span class="status-badge ${statusClass(r.status)}">${Number(r.status)}</span></td>
      <td class="latency">${Number(r.duration_ms ?? 0).toFixed(1)} мс</td>
      <td class="col-reqid" title="${escapeHtml(r.request_id || "")}">${escapeHtml(r.request_id || "—")}</td>
    </tr>`).join("");
}

async function clearLog() {
  try {
    await api("/dev/api-logs", { method: "DELETE" });
    await fetchLog();
    toast("Журнал очищен");
  } catch (err) {
    toast(err.message || "Не удалось очистить журнал", true);
  }
}

/* ------------------------- Инициализация ------------------------- */
function bindEvents() {
  $("tab-app").addEventListener("click", () => switchTab("app"));
  $("tab-logs").addEventListener("click", () => switchTab("logs"));

  $("login-form").addEventListener("submit", handleLogin);
  $("register-form").addEventListener("submit", handleRegister);
  $("auth-close").addEventListener("click", closeAuthModal);
  $("auth-overlay").addEventListener("click", (e) => {
    if (e.target === $("auth-overlay")) closeAuthModal();
  });
  $("switch-to-register").addEventListener("click", (e) => {
    e.preventDefault();
    openAuthModal("register");
  });
  $("switch-to-login").addEventListener("click", (e) => {
    e.preventDefault();
    openAuthModal("login");
  });

  $("open-community-form").addEventListener("click", () => {
    $("community-form").classList.toggle("hidden");
  });
  $("cancel-community-form").addEventListener("click", () => {
    $("community-form").classList.add("hidden");
    setError("community-error", "");
  });
  $("community-form").addEventListener("submit", handleCreateCommunity);
  $("post-form").addEventListener("submit", handleCreatePost);
  $("comment-form").addEventListener("submit", handleCreateComment);
  $("cancel-reply").addEventListener("click", () => {
    state.replyTo = null;
    show("reply-target-row", false);
  });
  $("back-to-community").addEventListener("click", () => {
    show("post-detail", false);
    show("community-view", true);
    loadPosts();
  });

  $("log-refresh").addEventListener("click", fetchLog);
  $("log-clear").addEventListener("click", clearLog);
  $("log-filter").addEventListener("input", (e) => {
    state.logFilter = e.target.value;
    fetchLog();
  });
}

async function init() {
  bindEvents();
  renderAuthZone();
  renderCommunityComposer();
  await loadProfile();
  renderAuthZone();
  renderCommunityComposer();
  await loadCommunities();
}

init();
