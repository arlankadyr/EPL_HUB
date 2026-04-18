const API_BASE = "";

let authToken = null;
let currentUser = null;

function setAuth(token, user) {
  authToken = token;
  currentUser = user;
  if (token) {
    localStorage.setItem("eplhub_token", token);
    localStorage.setItem("eplhub_user", JSON.stringify(user));
  } else {
    localStorage.removeItem("eplhub_token");
    localStorage.removeItem("eplhub_user");
  }
  updateAuthUI();
  updateRoleUI();
}

function restoreAuth() {
  const token = localStorage.getItem("eplhub_token");
  const userJson = localStorage.getItem("eplhub_user");
  if (token && userJson) {
    try {
      authToken = token;
      currentUser = JSON.parse(userJson);
    } catch {
      authToken = null;
      currentUser = null;
    }
  }
  updateAuthUI();
  updateRoleUI();
}

async function apiFetch(path, options = {}) {
  const headers = options.headers || {};
  headers["Content-Type"] = "application/json";
  if (authToken) {
    headers["Authorization"] = "Bearer " + authToken;
  }
  const res = await fetch(API_BASE + path, { ...options, headers });
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      const text = await res.text();
      try {
        const data = JSON.parse(text);
        if (data && data.error) msg = data.error;
      } catch {
        if (text) msg = text;
      }
    } catch { }
    throw new Error(msg);
  }
  if (res.status === 204) return [];
  const data = await res.json();
  return data;
}

async function apiUpload(path, formData, method = "POST") {
  const options = {
    method: method,
    body: formData,
    headers: {}
  };
  if (authToken) {
    options.headers["Authorization"] = "Bearer " + authToken;
  }
  const res = await fetch(API_BASE + path, options);
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      const text = await res.text();
      try {
        const data = JSON.parse(text);
        if (data && data.error) msg = data.error;
      } catch {
        if (text) msg = text;
      }
    } catch { }
    throw new Error(msg);
  }
  return res.json();
}

function switchView(viewId) {
  document.querySelectorAll(".view").forEach((v) => {
    v.classList.toggle("active", v.id === "view-" + viewId);
  });
  document.querySelectorAll(".nav-btn").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.view === viewId);
  });
}

function updateAuthUI() {
  const info = document.getElementById("auth-user-info");
  const toggleBtn = document.getElementById("auth-login-toggle");
  const commentForm = document.getElementById("live-comment-form");
  const commentHint = document.getElementById("live-comment-login-hint");

  const nCommentForm = document.getElementById("news-comment-form");
  const nCommentHint = document.getElementById("news-comment-login-hint");

  if (currentUser) {
    info.classList.remove("hidden");
    info.textContent = `${currentUser.display_name || currentUser.displayName || currentUser.email} (${currentUser.role})`;
    toggleBtn.textContent = t("auth_logout");
    if (commentForm) commentForm.classList.remove("hidden");
    if (commentHint) commentHint.classList.add("hidden");
    if (nCommentForm) nCommentForm.classList.remove("hidden");
    if (nCommentHint) nCommentHint.classList.add("hidden");
  } else {
    info.classList.add("hidden");
    toggleBtn.textContent = t("auth_login_toggle");
    if (commentForm) commentForm.classList.add("hidden");
    if (commentHint) commentHint.classList.remove("hidden");
    if (nCommentForm) nCommentForm.classList.add("hidden");
    if (nCommentHint) nCommentHint.classList.remove("hidden");
  }
}

function updateRoleUI() {
  const btnNewNews = document.getElementById("btn-new-news");
  const textTools = document.getElementById("live-text-tools");
  const goalTools = document.getElementById("live-goal-tools");

  const role = currentUser?.role;
  console.log("Current user role for UI update:", role);

  if (btnNewNews) {
    btnNewNews.classList.toggle(
      "hidden",
      !(role === "editor" || role === "admin")
    );
  }
  if (textTools) {
    const shouldShowText = role === "commentator" || role === "admin";
    console.log("Showing text tools?", shouldShowText);
    textTools.classList.toggle("hidden", !shouldShowText);
  }
  if (goalTools) {
    const shouldShowGoal = role === "commentator" || role === "admin";
    console.log("Showing goal tools?", shouldShowGoal);
    goalTools.classList.toggle("hidden", !shouldShowGoal);
  }
  const navAdmin = document.getElementById("nav-admin");
  if (navAdmin) {
    navAdmin.classList.toggle("hidden", !(role === "admin" || role === "moderator"));
  }
}

function canManageEntities() {
  const role = currentUser?.role;
  return role === "admin" || role === "editor";
}

async function deleteComment(id, matchId, newsId) {
  if (!confirm("Удалить этот комментарий?")) return;
  try {
    await apiFetch(`/api/comments/${id}`, { method: "DELETE" });
    if (matchId) loadMatchComments(matchId);
    if (newsId) loadNewsComments(newsId);
  } catch (e) {
    alert("Ошибка удаления: " + e.message);
  }
}

async function deleteNews(id) {
  if (!confirm("Удалить эту новость?")) return;
  try {
    await apiFetch(`/api/news/${id}`, { method: "DELETE" });
    loadNews();
    if (document.getElementById("news-detail-id")?.value == id) {
      switchView("news");
    }
  } catch (e) {
    alert("Ошибка удаления новости: " + e.message);
  }
}

let allPlayersCache = [];
let allTeamsCache = [];
function editStanding(id) { alert("Таблица обновляется автоматически"); }

async function editComment(id, currentContent, matchId, newsId) {
  const newContent = prompt("Редактировать комментарий:", currentContent);
  if (newContent === null || newContent.trim() === "" || newContent === currentContent) return;

  try {
    await apiFetch(`/api/comments/${id}`, {
      method: "PUT",
      body: JSON.stringify({ content: newContent.trim() })
    });
    if (matchId) loadMatchComments(matchId);
    if (newsId) loadNewsComments(newsId);
  } catch (e) {
    alert("Ошибка обновления: " + e.message);
  }
}


async function loadStandings() {
  try {
    const data = await apiFetch("/api/standings");
    const container = document.getElementById("standings-table");
    if (!Array.isArray(data) || data.length === 0) {
      container.innerHTML = `<p>${t("no_standings")}</p>`;
      return;
    }
    let html = "<table><thead><tr>";
    html += `<th>${t("th_pos")}</th><th>${t("th_team")}</th><th>${t("th_mp")}</th><th>${t("th_w")}</th><th>${t("th_d")}</th><th>${t("th_l")}</th><th>${t("th_goals")}</th><th>${t("th_gd")}</th><th>${t("th_pts")}</th>`;
    html += "</tr></thead><tbody>";
    data.forEach((row, idx) => {
      html += `<tr>
        <td>${idx + 1}</td>
        <td>${row.team_name}</td>
        <td>${row.matches_played}</td>
        <td>${row.wins}</td>
        <td>${row.draws}</td>
        <td>${row.losses}</td>
        <td>${row.goals_for}:${row.goals_against}</td>
        <td>${row.goal_difference}</td>
        <td>${row.points}</td>
      </tr>`;
    });
    html += "</tbody></table>";
    container.innerHTML = html;
  } catch (e) {
    document.getElementById("standings-table").innerHTML = `<p>${t("error_loading")}: ${e.message}</p>`;
  }
}

async function loadTeams() {
  try {
    const data = await apiFetch("/api/teams");
    allTeamsCache = data || [];
    renderTeams(allTeamsCache);
  } catch (e) {
    document.getElementById("teams-list").innerHTML = `<p>Ошибка загрузки: ${e.message}</p>`;
  }
}

function renderTeams(data) {
  const container = document.getElementById("teams-list");
  if (!Array.isArray(data) || data.length === 0) {
    container.innerHTML = `<p>${t("no_teams")}</p>`;
    return;
  }
  container.innerHTML = data.map(tm => `
    <div class="card team-card" onclick="showRoster(${tm.id}, '${tm.name}')">
      <div class="entity-icon">${tm.icon || "⚽"}</div>
      <h3>${tm.name}</h3>
      <p>${tm.city}, ${t("team_stadium")}: ${tm.stadium}</p>
      <p class="hint">${t("team_coach")}: ${tm.coach}</p>
    </div>
  `).join("");
}

async function loadPlayers() {
  try {
    const data = await apiFetch("/api/players");
    allPlayersCache = data || [];
    renderPlayers(allPlayersCache);
  } catch (e) {
    document.getElementById("players-list").innerHTML = `<p>Ошибка загрузки: ${e.message}</p>`;
  }
}

function renderPlayers(data) {
  const container = document.getElementById("players-list");
  if (!Array.isArray(data) || data.length === 0) {
    container.innerHTML = `<p>${t("no_players")}</p>`;
    return;
  }
  container.innerHTML = data.map(p => `
    <div class="card player-card">
      <div class="entity-icon">${p.icon || "👤"}</div>
      <h3>${p.name}</h3>
      <p>${t("player_pos")}: ${p.position}</p>
      <p class="hint">${t("player_goals")}: ${p.goals}, ${t("player_assists")}: ${p.assists}, ${t("player_matches")}: ${p.matches_played}</p>
    </div>
  `).join("");
}

async function loadNews() {
  try {
    const data = await apiFetch("/api/news");
    const container = document.getElementById("news-list");
    if (!Array.isArray(data) || data.length === 0) {
      container.innerHTML = `<p>${t("no_news")}</p>`;
      return;
    }
    const role = currentUser?.role;
    const canDelete = role === "admin" || role === "editor";

    container.innerHTML = (data || [])
      .map(
        (n) => `
      <div class="card news-card" onclick="showNewsDetail(${n.id})">
        ${canDelete ? `
          <div class="news-admin-actions">
            <button class="edit-btn" onclick="event.stopPropagation(); editNews(${n.id})">✎</button>
            <button class="delete-btn-static" onclick="event.stopPropagation(); deleteNews(${n.id})">×</button>
          </div>
        ` : ""}
        ${n.image_url ? `<img src="${n.image_url}" class="news-img" alt="news" />` : ""}
        <h3>${n.title}</h3>
        <p>${n.content.substring(0, 100)}${n.content.length > 100 ? "..." : ""}</p>
        <p class="hint small">${t("news_author")}: ${n.author_id}</p>
      </div>
    `
      )
      .join("");
  } catch (e) {
    document.getElementById("news-list").innerHTML = `<p>${t("error_loading")}: ${e.message}</p>`;
  }
}

async function deleteNews(id) {
  if (!confirm(t("confirm_delete_news"))) return;
  try {
    await apiFetch(`/api/news/${id}`, { method: "DELETE" });
    loadNews();
  } catch (e) {
    alert(t("error_delete") + ": " + e.message);
  }
}

async function loadMatchesIntoSelect() {
  try {
    const [matches, teams] = await Promise.all([
      apiFetch("/api/matches"),
      apiFetch("/api/teams")
    ]);
    const select = document.getElementById("live-match-select");
    if (!Array.isArray(matches) || matches.length === 0) {
      select.innerHTML = `<option value=''>${t("no_matches_select")}</option>`;
      return;
    }

    const teamMap = {};
    (teams || []).forEach(tm => { teamMap[tm.id] = tm.name; });

    select.innerHTML = (matches || [])
      .map(
        (m) =>
          `<option value="${m.id}">${t("match_prefix")} #${m.id}: ${teamMap[m.home_team_id] || m.home_team_id} vs ${teamMap[m.away_team_id] || m.away_team_id}</option>`
      )
      .join("");
  } catch (e) {
    const select = document.getElementById("live-match-select");
    select.innerHTML = `<option value="">${t("error_prefix")}: ${e.message}</option>`;
  }
}

async function loadLiveData() {
  const matchId = document.getElementById("live-match-select").value;
  if (!matchId) return;
  await Promise.all([
    loadMatchEvents(matchId),
    loadMatchComments(matchId),
    loadRosterForGoalSelect(matchId),
  ]);
}

async function loadRosterForGoalSelect(matchId) {
  try {
    const select = document.getElementById("live-goal-player-select");
    if (!select) return;
    const match = await apiFetch(`/api/matches/${matchId}`);
    const [team1Players, team2Players] = await Promise.all([
      apiFetch(`/api/teams/${match.home_team_id}/players`),
      apiFetch(`/api/teams/${match.away_team_id}/players`),
    ]);
    const allPlayers = [...(team1Players || []), ...(team2Players || [])];
    select.innerHTML = `<option value="">${t("select_player")}</option>` +
      allPlayers.map(p => `<option value="${p.name}">${p.name} (${p.position})</option>`).join("");
  } catch (e) {
    console.error("Error loading roster for select:", e);
  }
}

async function showRoster(teamId, teamName) {
  const modal = document.getElementById("roster-modal");
  const container = document.getElementById("roster-container");
  const title = document.getElementById("roster-title");

  title.textContent = `${t("roster_prefix")}: ${teamName}`;
  container.innerHTML = `<p class='hint'>${t("roster_loading")}</p>`;
  modal.classList.remove("hidden");

  try {
    const players = await apiFetch(`/api/teams/${teamId}/players`);
    if (!players || players.length === 0) {
      container.innerHTML = `<p class='hint'>${t("no_roster")}</p>`;
      return;
    }
    container.innerHTML = (players || []).map(p => `
      <div class="roster-item">
        <div class="item-icon">${p.icon || "👤"}</div>
        <div class="item-info">
          <h4>${p.name}</h4>
          <p>${p.position} • ${t("player_goals")}: ${p.goals}</p>
        </div>
      </div>
    `).join("");
  } catch (e) {
    container.innerHTML = `<p class='hint'>${t("error_prefix")}: ${e.message}</p>`;
  }
}

async function loadMatchEvents(matchId) {
  try {
    const events = await apiFetch(`/api/matches/${matchId}/events`);
    const list = document.getElementById("live-events-list");
    if (!Array.isArray(events) || events.length === 0) {
      list.innerHTML = `<li class='hint'>${t("no_events")}</li>`;
      return;
    }
    const role = currentUser?.role;
    list.innerHTML = (events || [])
      .map((e) => {
        const minute = e.minute != null && e.minute > 0 ? `${e.minute}'` : "";
        const authorName = e.user_display_name || `${t("editor_prefix")} #${e.user_id}`;
        const authorRole = e.user_role ? `(${e.user_role})` : "";
        const meta = `${minute} ${authorName} ${authorRole} • ${e.type}`;
        const cls = e.type === "goal" ? "event-item goal" : "event-item";
        const canManage = role === "admin" || role === "commentator";
        return `<li class="${cls}">
          <div class="event-meta">
            ${meta}
            ${canManage ? `
              <div class="news-admin-actions" style="position: static; display: inline-flex; margin-left: 10px;">
                <button class="edit-btn" style="width: 20px; height: 20px; font-size: 14px;" onclick="editMatchEvent(${e.id}, '${e.content}', ${e.minute}, ${matchId})">✎</button>
                <button class="delete-btn-static" style="width: 20px; height: 20px; font-size: 14px;" onclick="deleteMatchEvent(${e.id}, ${matchId})">×</button>
              </div>
            ` : ""}
          </div>
          <div class="event-body">
            <span id="event-text-${e.id}">${e.content || (e.type === "goal" ? t("goal_text") : "")}</span>
          </div>
        </li>`;
      })
      .join("");
  } catch (e) {
    document.getElementById("live-events-list").innerHTML = `<li class="hint">${t("error_prefix")}: ${e.message}</li>`;
  }
}

async function editMatchEvent(id, oldContent, oldMinute, matchId) {
  const modal = document.getElementById('edit-event-modal');
  const contentInput = document.getElementById('edit-event-content');
  const minuteInput = document.getElementById('edit-event-minute');
  contentInput.value = oldContent;
  minuteInput.value = oldMinute;
  modal.classList.remove('hidden');
  modal.dataset.eventId = id;
  modal.dataset.matchId = matchId;
}

async function deleteMatchEvent(id, matchId) {
  if (!confirm(t("confirm_delete_event"))) return;
  try {
    await apiFetch(`/api/events/${id}`, { method: "DELETE" });
    loadMatchEvents(matchId);
  } catch (e) {
    alert(t("error_delete") + ": " + e.message);
  }
}

async function loadAdminStats() {
  try {
    const stats = await apiFetch("/api/admin/stats");
    const role = currentUser?.role;

    if (role === "admin") {
      document.getElementById("stat-matches").parentElement.classList.remove("hidden");
      document.getElementById("stat-players").parentElement.classList.remove("hidden");
      document.getElementById("stat-news").parentElement.classList.remove("hidden");

      document.getElementById("stat-users").textContent = stats.users_count;
      document.getElementById("stat-matches").textContent = stats.matches_count;
      document.getElementById("stat-players").textContent = stats.players_count;
      document.getElementById("stat-news").textContent = stats.news_count;

      loadAdminPlayers();
    } else {
      // Moderator or others: hide non-user stats
      document.getElementById("stat-matches").parentElement.classList.add("hidden");
      document.getElementById("stat-players").parentElement.classList.add("hidden");
      document.getElementById("stat-news").parentElement.classList.add("hidden");
      document.getElementById("stat-users").textContent = stats.users_count;

      // Hide players table for moderator
      const playersTable = document.getElementById("admin-players-tbody");
      if (playersTable) playersTable.closest(".card").classList.add("hidden");
    }

    const setRole = (id, val) => { const el = document.getElementById(id); if (el) el.textContent = val || 0; };
    setRole("stat-role-admin", stats.role_admin_count);
    setRole("stat-role-editor", stats.role_editor_count);
    setRole("stat-role-moderator", stats.role_moderator_count);
    setRole("stat-role-commentator", stats.role_commentator_count);
    setRole("stat-role-user", stats.role_user_count);

    loadUsersList();
  } catch (e) {
    console.error("Failed to load admin stats:", e);
  }
}

async function loadAdminPlayers() {
  const tbody = document.getElementById("admin-players-tbody");
  if (!tbody) return;
  tbody.closest(".card").classList.remove("hidden");
  try {
    const players = await apiFetch("/api/players");
    tbody.innerHTML = (players || []).map(p => `
      <tr>
        <td>${p.id}</td>
        <td>${p.name}</td>
        <td>${p.position}</td>
        <td>${p.number}</td>
        <td>
          <button class="edit-btn-inline" onclick="editPlayer(${p.id})">Ред.</button>
        </td>
      </tr>
    `).join("");
  } catch (e) {
    console.error("Failed to load admin players:", e);
  }
}

async function loadUsersList() {
  const tbody = document.getElementById("admin-users-tbody");
  if (!tbody) return;
  try {
    const users = await apiFetch("/api/users");
    console.log("Loaded users for admin:", users);
    tbody.innerHTML = (users || []).map(u => {
      const name = u.display_name || u.displayName || u.DisplayName || t("no_name");
      const verified = u.email_verified || u.EmailVerified;
      return `
        <tr>
          <td>${u.id || u.ID}</td>
          <td>${name}</td>
          <td>${u.email || u.Email}</td>
          <td><span class="role-badge ${u.role}">${u.role}</span></td>
          <td>${verified ? t("verified") : t("pending")}</td>
          <td>
            <button class="edit-btn-inline" onclick="editUser(${u.id})">${t("btn_edit")}</button>
            <button class="delete-btn-inline" onclick="deleteUser(${u.id})">${t("btn_delete")}</button>
          </td>
        </tr>
      `;
    }).join("");
  } catch (e) {
    console.error("Failed to load users:", e);
    tbody.innerHTML = `<tr><td colspan="5">${t("error_load_users")}: ${e.message}</td></tr>`;
  }
}

async function loadMatchComments(matchId) {
  try {
    const comments = await apiFetch(`/api/matches/${matchId}/comments`);
    const list = document.getElementById("live-comments-list");
    const role = currentUser?.role;
    const canManageAll = role === "admin" || role === "moderator" || role === "commentator";

    list.innerHTML = (comments || [])
      .map(
        (c) => {
          const isOwner = currentUser && c.user_id === currentUser.id;
          const canEdit = canManageAll || isOwner;
          const canDel = canManageAll || isOwner;

          return `
      <li class="comment-item">
        <div class="comment-header">
          <div class="event-meta">${t("user_prefix")} #${c.user_id}</div>
          <div class="comment-actions">
            ${canEdit ? `<button class="edit-btn-inline" onclick="editComment(${c.id}, \`${c.content}\`, ${matchId}, null)">${t("btn_edit")}</button>` : ""}
            ${canDel ? `<button class="delete-btn-inline" onclick="deleteComment(${c.id}, ${matchId}, null)">${t("btn_delete")}</button>` : ""}
          </div>
        </div>
        <div class="comment-body">
          <span id="comment-content-${c.id}">${c.content}</span>
        </div>
      </li>
    `;
        }
      )
      .join("");
  } catch (e) {
    document.getElementById("live-comments-list").innerHTML = `<li class="hint">${t("error_prefix")}: ${e.message}</li>`;
  }
}


function triggerConfetti() {
  const container = document.getElementById("confetti-container");
  const colors = ["#f97316", "#22c55e", "#3b82f6", "#eab308", "#ec4899"];
  const pieces = 120;
  for (let i = 0; i < pieces; i++) {
    const el = document.createElement("div");
    el.className = "confetti-piece";
    el.style.left = Math.random() * 100 + "vw";
    el.style.background = colors[Math.floor(Math.random() * colors.length)];
    el.style.animationDelay = Math.random() * 0.6 + "s";
    el.style.transform = `translate3d(0, -10%, 0) rotateZ(${Math.random() * 360}deg)`;
    container.appendChild(el);
    setTimeout(() => {
      el.remove();
    }, 3000);
  }
}

function showGoalMessage() {
  const container = document.getElementById("confetti-container");
  const msg = document.createElement("div");
  msg.className = "goal-notification";
  msg.textContent = t("goal_msg");
  container.appendChild(msg);
  setTimeout(() => {
    msg.classList.add("fade-out");
    setTimeout(() => msg.remove(), 1000);
  }, 3000);
}

function setupNavigation() {
  document.querySelectorAll(".nav-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      switchView(btn.dataset.view);
      if (btn.dataset.view === "standings") loadStandings();
      if (btn.dataset.view === "teams") loadTeams();
      if (btn.dataset.view === "players") loadPlayers();
      if (btn.dataset.view === "news") loadNews();
      if (btn.dataset.view === "admin") loadAdminStats();
      if (btn.dataset.view === "live") {
        loadMatchesIntoSelect().then(loadLiveData);
      }
    });
  });
}

function setupAuthModal() {
  const modal = document.getElementById("auth-modal");
  const toggleBtn = document.getElementById("auth-login-toggle");
  const closeBtn = document.getElementById("auth-close");
  const tabLogin = document.getElementById("tab-login");
  const tabRegister = document.getElementById("tab-register");
  const formLogin = document.getElementById("form-login");
  const formRegister = document.getElementById("form-register");

  toggleBtn.addEventListener("click", () => {
    if (currentUser) {
      setAuth(null, null);
    } else {
      modal.classList.remove("hidden");
    }
  });

  closeBtn.addEventListener("click", () => {
    modal.classList.add("hidden");
  });

  tabLogin.addEventListener("click", () => {
    tabLogin.classList.add("active");
    tabRegister.classList.remove("active");
    formLogin.classList.add("active");
    formRegister.classList.remove("active");
  });

  tabRegister.addEventListener("click", () => {
    tabRegister.classList.add("active");
    tabLogin.classList.remove("active");
    formRegister.classList.add("active");
    formLogin.classList.remove("active");
  });

  document.getElementById("login-submit").addEventListener("click", async () => {
    const email = document.getElementById("login-email").value;
    const password = document.getElementById("login-password").value;
    try {
      const res = await apiFetch("/api/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      setAuth(res.token, res.user);
      modal.classList.add("hidden");
    } catch (e) {
      alert(t("error_login") + ": " + e.message);
    }
  });

  document
    .getElementById("register-submit")
    .addEventListener("click", async () => {
      const email = document.getElementById("register-email").value;
      const display_name = document.getElementById("register-name").value;
      const password = document.getElementById("register-password").value;
      try {
        await apiFetch("/api/auth/register", {
          method: "POST",
          body: JSON.stringify({ email, display_name, password }),
        });
        alert(t("register_success"));
      } catch (e) {
        alert(t("error_register") + ": " + e.message);
      }
    });

  document
    .getElementById("register-verify")
    .addEventListener("click", async () => {
      const email = document.getElementById("register-email").value;
      const code = document.getElementById("register-code").value;
      try {
        await apiFetch("/api/auth/verify", {
          method: "POST",
          body: JSON.stringify({ email, code }),
        });
        alert(t("email_verified"));
      } catch (e) {
        alert(t("error_verify") + ": " + e.message);
      }
    });
}

function setupNewsEditor() {
  const btnNewNews = document.getElementById("btn-new-news");
  const editor = document.getElementById("news-editor");
  const saveBtn = document.getElementById("news-save");
  const cancelBtn = document.getElementById("news-cancel");

  btnNewNews.addEventListener("click", () => {
    if (!currentUser) {
      alert(t("need_login_editor"));
      return;
    }
    editor.classList.remove("hidden");
  });

  cancelBtn.addEventListener("click", () => {
    editor.classList.add("hidden");
  });

  saveBtn.addEventListener("click", async () => {
    const title = document.getElementById("news-title").value;
    const content = document.getElementById("news-content").value;
    const imageFile = document.getElementById("news-image").files[0];
    const newsId = editor.dataset.newsId;

    const formData = new FormData();
    formData.append("title", title);
    formData.append("content", content);
    if (imageFile) {
      formData.append("image", imageFile);
    }

    try {
      if (newsId) {
        await apiUpload(`/api/news/${newsId}`, formData, "PUT");
      } else {
        await apiUpload("/api/news", formData);
      }
      editor.classList.add("hidden");
      clearNewsEditor();
      loadNews();
    } catch (e) {
      alert(t("error_save_news") + ": " + e.message);
    }
  });
}

function clearNewsEditor() {
  const editor = document.getElementById("news-editor");
  editor.dataset.newsId = "";
  document.getElementById("news-title").value = "";
  document.getElementById("news-content").value = "";
  document.getElementById("news-image").value = "";
  document.querySelector("#news-editor h3").textContent = t("news_create");
}

async function editNews(id) {
  try {
    const news = await apiFetch(`/api/news/${id}`);
    const editor = document.getElementById("news-editor");
    editor.dataset.newsId = id;
    document.getElementById("news-title").value = news.title;
    document.getElementById("news-content").value = news.content;
    document.querySelector("#news-editor h3").textContent = t("news_edit_title");
    editor.classList.remove("hidden");
    window.scrollTo(0, editor.offsetTop - 100);
  } catch (e) {
    alert(t("error_load_edit") + ": " + e.message);
  }
}

async function showNewsDetail(id) {
  try {
    const news = await apiFetch(`/api/news/${id}`);
    switchView("news-detail");

    document.getElementById("news-detail-title").textContent = news.title;
    document.getElementById("news-detail-body").textContent = news.content;
    document.getElementById("news-detail-meta").textContent = `${t("news_author")}: ${news.author_id} • ${t("news_date_label")}: ${new Date(news.created_at).toLocaleString()}`;

    const img = document.getElementById("news-detail-image");
    if (news.image_url) {
      img.src = news.image_url;
      img.classList.remove("hidden");
    } else {
      img.classList.add("hidden");
    }

    const role = currentUser?.role;
    const adminActions = document.getElementById("news-detail-admin-actions");
    if (adminActions) {
      if (role === "editor" || role === "admin") {
        adminActions.classList.remove("hidden");
        document.getElementById("news-detail-edit-btn").onclick = () => {
          editNews(id);
          switchView("news");
        };
        document.getElementById("news-detail-delete-btn").onclick = async () => {
          if (!confirm(t("confirm_delete_news2"))) return;
          try {
            await apiFetch(`/api/news/${id}`, { method: "DELETE" });
            switchView("news");
            loadNews();
          } catch (err) {
            alert(t("error_delete") + ": " + err.message);
          }
        };
      } else {
        adminActions.classList.add("hidden");
      }
    }

    loadNewsComments(id);

    document.getElementById("news-comment-send").onclick = () => submitNewsComment(id);
  } catch (e) {
    alert(t("error_detail") + ": " + e.message);
  }
}

async function loadNewsComments(newsId) {
  try {
    const comments = await apiFetch(`/api/news/${newsId}/comments`);
    const list = document.getElementById("news-comments-list");
    const role = currentUser?.role;
    const canManageAll = role === "admin" || role === "moderator";

    list.innerHTML = (comments || [])
      .map(
        (c) => {
          const isOwner = currentUser && c.user_id === currentUser.id;
          const canEdit = canManageAll || isOwner;
          const canDel = canManageAll || isOwner;

          return `
      <li class="comment-item">
        <div class="comment-header">
          <div class="event-meta">${t("user_prefix")} #${c.user_id}</div>
          <div class="comment-actions">
            ${canEdit ? `<button class="edit-btn-inline" onclick="editComment(${c.id}, \`${c.content}\`, null, ${newsId})">${t("btn_edit")}</button>` : ""}
            ${canDel ? `<button class="delete-btn-inline" onclick="deleteComment(${c.id}, null, ${newsId})">${t("btn_delete")}</button>` : ""}
          </div>
        </div>
        <div class="comment-body">
          <span id="news-comment-content-${c.id}">${c.content}</span>
        </div>
      </li>
    `;
        }
      )
      .join("");
  } catch (e) {
    document.getElementById("news-comments-list").innerHTML = `<li class="hint">${t("error_prefix")}: ${e.message}</li>`;
  }
}

async function submitNewsComment(newsId) {
  const textInput = document.getElementById("news-comment-text");
  const content = textInput.value.trim();
  if (!content) return;

  try {
    await apiFetch(`/api/news/${newsId}/comments`, {
      method: "POST",
      body: JSON.stringify({ content })
    });
    textInput.value = "";
    loadNewsComments(newsId);
  } catch (e) {
    alert(t("error_send") + ": " + e.message);
  }
}

function setupLive() {
  const select = document.getElementById("live-match-select");
  const btnRefresh = document.getElementById("live-refresh");
  const btnAddText = document.getElementById("live-add-text");
  const btnAddGoal = document.getElementById("live-add-goal");
  const btnSendComment = document.getElementById("live-comment-send");

  select.addEventListener("change", loadLiveData);
  btnRefresh.addEventListener("click", loadLiveData);

  btnAddText.addEventListener("click", async () => {
    const matchId = select.value;
    if (!matchId) return;
    const text = document.getElementById("live-text-content").value;
    if (!text.trim()) return;

    try {
      await apiFetch(`/api/matches/${matchId}/events`, {
        method: "POST",
        body: JSON.stringify({ type: "text", minute: 0, content: text }),
      });
      document.getElementById("live-text-content").value = "";
      loadMatchEvents(matchId);
    } catch (e) {
      alert(t("error_add_comment") + ": " + e.message);
    }
  });

  if (btnAddGoal) {
    btnAddGoal.addEventListener("click", async () => {
      const matchId = select.value;
      if (!matchId) return;
      const minute = parseInt(
        document.getElementById("live-goal-minute")?.value || "0",
        10
      );
      const scorer = document.getElementById("live-goal-player-select")?.value;
      const goalText = scorer ? `${t("goal_text")} (${scorer}) ⚽` : `${t("goal_text")} ⚽`;
      try {
        await apiFetch(`/api/matches/${matchId}/events`, {
          method: "POST",
          body: JSON.stringify({ type: "goal", minute, content: goalText }),
        });
        triggerConfetti();
        showGoalMessage();
        loadMatchEvents(matchId);
      } catch (e) {
        alert(t("error_add_goal") + ": " + e.message);
      }
    });
  }

  btnSendComment.addEventListener("click", async () => {
    const matchId = select.value;
    if (!matchId) return;
    const content = document.getElementById("live-comment-text").value;
    try {
      await apiFetch(`/api/matches/${matchId}/comments`, {
        method: "POST",
        body: JSON.stringify({ content }),
      });
      document.getElementById("live-comment-text").value = "";
      loadMatchComments(matchId);
    } catch (e) {
      alert(t("error_send_comment") + ": " + e.message);
    }
  });
}

function setupStaticServer() {

}

document.addEventListener("DOMContentLoaded", () => {
  restoreAuth();
  setupNavigation();
  setupAuthModal();
  setupNewsEditor();
  setupLive();
  setupEditEventModal();
  setupSearchFilters();
  setupLanguageSwitcher();
  setupCompare();
  setupUserEditModal();

  /* apply saved language */
  setLanguage(currentLang);

  document.getElementById("roster-close").addEventListener("click", () => {
    document.getElementById("roster-modal").classList.add("hidden");
  });
});

function setupSearchFilters() {
  const teamSearch = document.getElementById("team-search");
  if (teamSearch) {
    teamSearch.addEventListener("input", (e) => {
      const q = e.target.value.toLowerCase().trim();
      const filtered = allTeamsCache.filter(t =>
        t.name.toLowerCase().includes(q) ||
        t.city.toLowerCase().includes(q)
      );
      renderTeams(filtered);
    });
  }

  const playerSearch = document.getElementById("player-search");
  if (playerSearch) {
    playerSearch.addEventListener("input", (e) => {
      const q = e.target.value.toLowerCase().trim();
      const filtered = allPlayersCache.filter(p =>
        p.name.toLowerCase().includes(q) ||
        p.position.toLowerCase().includes(q)
      );
      renderPlayers(filtered);
    });
  }
}

function setupEditEventModal() {
  const modal = document.getElementById('edit-event-modal');
  if (!modal) return;
  document.getElementById('edit-event-cancel').addEventListener('click', () => {
    modal.classList.add('hidden');
  });
  document.getElementById('edit-event-save').addEventListener('click', async () => {
    const id = modal.dataset.eventId;
    const matchId = modal.dataset.matchId;
    const content = document.getElementById('edit-event-content').value;
    const minute = parseInt(document.getElementById('edit-event-minute').value) || 0;
    try {
      await apiFetch(`/api/events/${id}`, {
        method: "PUT",
        body: JSON.stringify({ content, minute })
      });
      modal.classList.add('hidden');
      loadMatchEvents(matchId);
    } catch (e) {
      alert("Ошибка обновления: " + e.message);
    }
  });
}

async function editUser(id) {
  try {
    const user = await apiFetch(`/api/users/${id}`);
    const modal = document.getElementById("user-edit-modal");
    document.getElementById("user-edit-id").value = user.id;
    document.getElementById("user-edit-email").value = user.email;
    document.getElementById("user-edit-name").value = user.display_name;

    const roleSelect = document.getElementById("user-edit-role");
    const roleContainer = document.getElementById("user-edit-role-container");

    roleSelect.value = user.role;

    // Moderators cannot change role
    if (currentUser.role === "moderator") {
      roleSelect.disabled = true;
      roleContainer.classList.add("disabled");
    } else {
      roleSelect.disabled = false;
      roleContainer.classList.remove("disabled");
    }

    modal.classList.remove("hidden");
  } catch (e) {
    alert(t("error_load_edit") + ": " + e.message);
  }
}

function setupUserEditModal() {
  const modal = document.getElementById("user-edit-modal");
  if (!modal) return;

  document.getElementById("user-edit-cancel").addEventListener("click", () => {
    modal.classList.add("hidden");
  });

  document.getElementById("user-edit-save").addEventListener("click", async () => {
    const id = document.getElementById("user-edit-id").value;
    const email = document.getElementById("user-edit-email").value;
    const display_name = document.getElementById("user-edit-name").value;
    const role = document.getElementById("user-edit-role").value;

    const payload = { email, display_name };
    if (currentUser.role === "admin") {
      payload.role = role;
    }

    try {
      await apiFetch(`/api/users/${id}`, {
        method: "PUT",
        body: JSON.stringify(payload)
      });
      modal.classList.add("hidden");
      loadUsersList();
      // Update admin stats because counts might change
      loadAdminStats();
    } catch (e) {
      alert(t("error_save_user") + ": " + e.message);
    }
  });
}

async function deleteUser(id) {
  if (!confirm(t("confirm_delete_user"))) return;
  try {
    await apiFetch(`/api/users/${id}`, { method: "DELETE" });
    loadUsersList();
    loadAdminStats();
  } catch (e) {
    alert(t("error_delete") + ": " + e.message);
  }
}

function setupCompare() {
  const input1 = document.getElementById("compare-search-1");
  const input2 = document.getElementById("compare-search-2");
  const dd1 = document.getElementById("compare-dropdown-1");
  const dd2 = document.getElementById("compare-dropdown-2");
  const hidden1 = document.getElementById("compare-team-1");
  const hidden2 = document.getElementById("compare-team-2");
  const btn = document.getElementById("compare-btn");

  function wireSearch(input, dropdown, hiddenInput) {
    input.addEventListener("input", () => {
      const q = input.value.toLowerCase().trim();
      if (q.length === 0) { dropdown.classList.add("hidden"); return; }
      const matches = allTeamsCache.filter(t => t.name.toLowerCase().includes(q));
      if (matches.length === 0) { dropdown.classList.add("hidden"); return; }
      dropdown.innerHTML = matches.map(t => `<div class="compare-dd-item" data-id="${t.id}">${t.icon || "⚽"} ${t.name}</div>`).join("");
      dropdown.classList.remove("hidden");
      dropdown.querySelectorAll(".compare-dd-item").forEach(item => {
        item.addEventListener("click", () => {
          hiddenInput.value = item.dataset.id;
          input.value = item.textContent.trim();
          dropdown.classList.add("hidden");
        });
      });
    });
    input.addEventListener("focus", () => { if (input.value.trim()) input.dispatchEvent(new Event("input")); });
    document.addEventListener("click", (e) => { if (!input.contains(e.target) && !dropdown.contains(e.target)) dropdown.classList.add("hidden"); });
  }

  wireSearch(input1, dd1, hidden1);
  wireSearch(input2, dd2, hidden2);

  btn.addEventListener("click", compareTeams);

  /* preload teams for compare search */
  if (allTeamsCache.length === 0) {
    apiFetch("/api/teams").then(data => { allTeamsCache = data || []; }).catch(() => { });
  }
}

async function compareTeams() {
  const id1 = document.getElementById("compare-team-1").value;
  const id2 = document.getElementById("compare-team-2").value;
  const container = document.getElementById("compare-result");

  if (!id1 || !id2) {
    container.innerHTML = `<p class="hint">${t("compare_select_both")}</p>`;
    return;
  }

  container.innerHTML = `<p class="hint">⏳ ...</p>`;

  try {
    const data = await apiFetch(`/api/teams/compare?team1=${id1}&team2=${id2}`);
    renderComparison(data, container);
  } catch (e) {
    container.innerHTML = `<p class="hint">${t("error_loading")}: ${e.message}</p>`;
  }
}

function renderComparison(d, container) {
  const s1 = d.team_1_stats;
  const s2 = d.team_2_stats;
  const totalGoals1 = s1.goals_for + s1.goals_against;
  const totalGoals2 = s2.goals_for + s2.goals_against;
  const pct1 = totalGoals1 > 0 ? ((s1.goals_for / totalGoals1) * 100).toFixed(1) : "0.0";
  const pct2 = totalGoals2 > 0 ? ((s2.goals_for / totalGoals2) * 100).toFixed(1) : "0.0";

  const stats = [
    { label: t("stat_mp"), v1: s1.matches_played, v2: s2.matches_played },
    { label: t("stat_wins"), v1: s1.wins, v2: s2.wins },
    { label: t("stat_draws"), v1: s1.draws, v2: s2.draws },
    { label: t("stat_losses"), v1: s1.losses, v2: s2.losses },
    { label: t("stat_goals_for"), v1: s1.goals_for, v2: s2.goals_for },
    { label: t("stat_goals_against"), v1: s1.goals_against, v2: s2.goals_against },
    { label: t("stat_gd"), v1: s1.goal_difference, v2: s2.goal_difference },
    { label: t("stat_points"), v1: s1.points, v2: s2.points },
    { label: t("stat_goal_pct"), v1: pct1 + "%", v2: pct2 + "%", noBars: true },
  ];

  let statsHtml = stats.map(s => {
    const n1 = parseFloat(s.v1) || 0;
    const n2 = parseFloat(s.v2) || 0;
    const cls1 = !s.noBars && n1 > n2 ? "stat-better" : !s.noBars && n1 < n2 ? "stat-worse" : "";
    const cls2 = !s.noBars && n2 > n1 ? "stat-better" : !s.noBars && n2 < n1 ? "stat-worse" : "";
    /* for goals_against, lower is better */
    const isGA = s.label === t("stat_goals_against");
    const c1 = isGA ? (n1 < n2 ? "stat-better" : n1 > n2 ? "stat-worse" : "") : cls1;
    const c2 = isGA ? (n2 < n1 ? "stat-better" : n2 > n1 ? "stat-worse" : "") : cls2;
    return `<div class="cmp-row">
      <span class="cmp-val ${c1}">${s.v1}</span>
      <span class="cmp-label">${s.label}</span>
      <span class="cmp-val ${c2}">${s.v2}</span>
    </div>`;
  }).join("");

  /* Top players */
  function playerList(players) {
    if (!players || players.length === 0) return `<p class="hint">—</p>`;
    return players.slice(0, 5).map(p => `<div class="cmp-player">
      <span class="cmp-player-icon">${p.icon || "👤"}</span>
      <span class="cmp-player-name">${p.name}</span>
      <span class="cmp-player-stat">${p.goals} ${t("goals_lbl")}, ${p.assists} ${t("assists_lbl")}</span>
    </div>`).join("");
  }

  /* Head-to-head */
  let h2hHtml = "";
  if (d.head_to_head && d.head_to_head.length > 0) {
    h2hHtml = d.head_to_head.slice(0, 5).map(m => {
      const home = m.home_team_id === d.team_1.id ? d.team_1.name : d.team_2.name;
      const away = m.away_team_id === d.team_1.id ? d.team_1.name : d.team_2.name;
      const date = m.match_date ? new Date(m.match_date).toLocaleDateString() : "";
      return `<div class="h2h-match">
        <span>${home}</span>
        <span class="h2h-score">${m.home_score} : ${m.away_score}</span>
        <span>${away}</span>
        <span class="h2h-date">${date}</span>
      </div>`;
    }).join("");
  } else {
    h2hHtml = `<p class="hint">${t("h2h_no_matches")}</p>`;
  }

  container.innerHTML = `
    <div class="cmp-header">
      <div class="cmp-team">
        <span class="cmp-team-icon">${d.team_1.icon || "⚽"}</span>
        <span class="cmp-team-name">${d.team_1.name}</span>
      </div>
      <div class="cmp-team">
        <span class="cmp-team-icon">${d.team_2.icon || "⚽"}</span>
        <span class="cmp-team-name">${d.team_2.name}</span>
      </div>
    </div>
    <div class="cmp-stats">${statsHtml}</div>
    <div class="cmp-sections">
      <div class="cmp-section">
        <h4>${t("top_players")} — ${d.team_1.name}</h4>
        ${playerList(d.team_1_players)}
      </div>
      <div class="cmp-section">
        <h4>${t("top_players")} — ${d.team_2.name}</h4>
        ${playerList(d.team_2_players)}
      </div>
    </div>
    <div class="cmp-h2h">
      <h4>${t("head_to_head")}</h4>
      ${h2hHtml}
    </div>
  `;
}
