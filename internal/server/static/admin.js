const state = {
  token: localStorage.getItem("todo_token") || "",
  email: localStorage.getItem("todo_email") || "",
  role: localStorage.getItem("todo_role") || "",
  currentUserID: "",
};

const $ = (id) => document.getElementById(id);

function showError(message) {
  const el = $("admin-error");
  el.textContent = message;
  el.classList.remove("hidden");
}

function clearError() {
  const el = $("admin-error");
  el.textContent = "";
  el.classList.add("hidden");
}

function formatDate(value) {
  return new Date(value).toLocaleString("fr-FR");
}

async function logout() {
  try {
    await fetch("/auth/logout", { method: "POST", credentials: "same-origin" });
  } catch {
    /* ignore network errors on logout */
  }
  localStorage.removeItem("todo_token");
  localStorage.removeItem("todo_email");
  localStorage.removeItem("todo_role");
  window.location.href = "/";
}

let refreshPromise = null;

async function refreshAccessToken() {
  if (!refreshPromise) {
    refreshPromise = (async () => {
      try {
        const res = await fetch("/auth/refresh", {
          method: "POST",
          credentials: "same-origin",
        });
        if (!res.ok) return false;
        const data = await res.json();
        state.token = data.token;
        localStorage.setItem("todo_token", state.token);
        return true;
      } catch {
        return false;
      } finally {
        refreshPromise = null;
      }
    })();
  }
  return refreshPromise;
}

async function api(path, options = {}, retried = false) {
  const headers = { ...(options.headers || {}) };
  if (options.body) headers["Content-Type"] = "application/json";
  if (state.token) headers["Authorization"] = `Bearer ${state.token}`;

  const res = await fetch(path, { ...options, headers, credentials: "same-origin" });
  let data = null;
  if (res.status !== 204) {
    const text = await res.text();
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = text;
      }
    }
  }
  if (!res.ok) {
    if (res.status === 401 && !retried) {
      if (await refreshAccessToken()) {
        return api(path, options, true);
      }
    }
    const error = new Error((data && data.error) || `Erreur ${res.status}`);
    error.status = res.status;
    throw error;
  }
  return data;
}

function handleAuthError(err) {
  if (err.status === 401) {
    logout();
    return true;
  }
  if (err.status === 403) {
    window.location.href = "/";
    return true;
  }
  return false;
}

async function loadMe() {
  const user = await api("/me");
  state.email = user.email;
  state.role = user.role;
  state.currentUserID = user.id;
  localStorage.setItem("todo_email", state.email);
  localStorage.setItem("todo_role", state.role);
  $("user-email").textContent = `${state.email} (${state.role})`;
  if (state.role !== "admin") {
    window.location.href = "/";
  }
}

async function loadUsers() {
  const users = await api("/admin/users");
  const body = $("users-body");
  body.replaceChildren();
  $("users-empty").classList.toggle("hidden", users.length > 0);

  for (const user of users) {
    const row = document.createElement("tr");

    const email = document.createElement("td");
    email.textContent = user.email;

    const role = document.createElement("td");
    const roleSelect = document.createElement("select");
    roleSelect.className = "role-select";
    for (const value of ["user", "admin"]) {
      const option = document.createElement("option");
      option.value = value;
      option.textContent = value;
      option.selected = user.role === value;
      roleSelect.append(option);
    }
    roleSelect.disabled = user.id === state.currentUserID;
    roleSelect.addEventListener("change", async () => {
      clearError();
      try {
        await api(`/admin/users/${user.id}/role`, {
          method: "PUT",
          body: JSON.stringify({ role: roleSelect.value }),
        });
        await loadUsers();
      } catch (err) {
        if (handleAuthError(err)) return;
        showError(err.message);
        roleSelect.value = user.role;
      }
    });
    role.append(roleSelect);

    const todoCount = document.createElement("td");
    todoCount.textContent = String(user.todo_count);

    const created = document.createElement("td");
    created.textContent = formatDate(user.created_at);

    const actions = document.createElement("td");
    const deleteBtn = document.createElement("button");
    deleteBtn.type = "button";
    deleteBtn.className = "btn btn-danger";
    deleteBtn.textContent = "Supprimer";
    deleteBtn.disabled = user.id === state.currentUserID;
    deleteBtn.addEventListener("click", async () => {
      if (!window.confirm(`Supprimer le compte ${user.email} et ses tâches ?`)) return;
      clearError();
      try {
        await api(`/admin/users/${user.id}`, { method: "DELETE" });
        await Promise.all([loadUsers(), loadTodos()]);
      } catch (err) {
        if (handleAuthError(err)) return;
        showError(err.message);
      }
    });
    actions.append(deleteBtn);

    row.append(email, role, todoCount, created, actions);
    body.append(row);
  }
}

async function loadTodos() {
  const todos = await api("/admin/todos");
  const body = $("todos-body");
  body.replaceChildren();
  $("todos-empty").classList.toggle("hidden", todos.length > 0);

  for (const todo of todos) {
    const row = document.createElement("tr");

    const title = document.createElement("td");
    title.textContent = todo.title;

    const owner = document.createElement("td");
    owner.textContent = todo.user_email;

    const status = document.createElement("td");
    status.textContent = todo.completed ? "Terminée" : "En cours";

    const created = document.createElement("td");
    created.textContent = formatDate(todo.created_at);

    const actions = document.createElement("td");
    const deleteBtn = document.createElement("button");
    deleteBtn.type = "button";
    deleteBtn.className = "btn btn-danger";
    deleteBtn.textContent = "Supprimer";
    deleteBtn.addEventListener("click", async () => {
      if (!window.confirm(`Supprimer la tâche « ${todo.title} » ?`)) return;
      clearError();
      try {
        await api(`/admin/todos/${todo.id}`, { method: "DELETE" });
        await Promise.all([loadTodos(), loadUsers()]);
      } catch (err) {
        if (handleAuthError(err)) return;
        showError(err.message);
      }
    });
    actions.append(deleteBtn);

    row.append(title, owner, status, created, actions);
    body.append(row);
  }
}

$("logout-btn").addEventListener("click", logout);

async function init() {
  if (!state.token) {
    const refreshed = await refreshAccessToken();
    if (!refreshed) {
      window.location.href = "/";
      return;
    }
  }
  try {
    await loadMe();
    await Promise.all([loadUsers(), loadTodos()]);
  } catch (err) {
    if (handleAuthError(err)) return;
    showError(err.message);
  }
}

init();
