const state = {
  token: localStorage.getItem("todo_token") || "",
  email: localStorage.getItem("todo_email") || "",
  role: localStorage.getItem("todo_role") || "",
  mode: "login",
};

const $ = (id) => document.getElementById(id);

function showError(el, message) {
  el.textContent = message;
  el.classList.remove("hidden");
}

function clearError(el) {
  el.textContent = "";
  el.classList.add("hidden");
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
    if (res.status === 401 && !retried && path !== "/login" && path !== "/signup") {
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

function render() {
  const loggedIn = Boolean(state.token);
  $("auth-section").classList.toggle("hidden", loggedIn);
  $("todo-section").classList.toggle("hidden", !loggedIn);
  $("user-bar").classList.toggle("hidden", !loggedIn);
  $("user-email").textContent = state.email;
  $("user-role").textContent = state.role;
  $("user-role").classList.toggle("hidden", !state.role);
  $("admin-link").classList.toggle("hidden", state.role !== "admin");
}

function setMode(mode) {
  state.mode = mode;
  $("tab-login").classList.toggle("active", mode === "login");
  $("tab-signup").classList.toggle("active", mode === "signup");
  $("auth-submit").textContent = mode === "login" ? "Se connecter" : "Créer un compte";
  $("auth-password").autocomplete = mode === "login" ? "current-password" : "new-password";
  clearError($("auth-error"));
}

async function logout() {
  try {
    await fetch("/auth/logout", { method: "POST", credentials: "same-origin" });
  } catch {
    /* ignore network errors on logout */
  }
  state.token = "";
  state.email = "";
  state.role = "";
  localStorage.removeItem("todo_token");
  localStorage.removeItem("todo_email");
  localStorage.removeItem("todo_role");
  $("todo-list").replaceChildren();
  $("empty-state").classList.add("hidden");
  clearError($("todo-error"));
  render();
}

function renderTodos(todos) {
  const list = $("todo-list");
  list.replaceChildren();
  $("empty-state").classList.toggle("hidden", todos.length > 0);

  for (const todo of todos) {
    const item = document.createElement("li");
    item.className = "todo-item" + (todo.completed ? " completed" : "");

    const checkbox = document.createElement("input");
    checkbox.type = "checkbox";
    checkbox.checked = todo.completed;
    checkbox.title = "Marquer comme terminée";
    checkbox.addEventListener("change", async () => {
      clearError($("todo-error"));
      try {
        await api(`/todos/${todo.id}`, {
          method: "PUT",
          body: JSON.stringify({ completed: checkbox.checked }),
        });
        await loadTodos();
      } catch (err) {
        checkbox.checked = !checkbox.checked;
        showError($("todo-error"), err.message);
      }
    });

    const content = document.createElement("div");
    content.className = "todo-content";

    const title = document.createElement("strong");
    title.textContent = todo.title;

    const description = document.createElement("p");
    description.textContent = todo.description || "";

    content.append(title, description);

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "btn btn-secondary";
    editBtn.textContent = "Modifier";
    editBtn.addEventListener("click", () => {
      clearError($("todo-error"));

      const editForm = document.createElement("form");
      editForm.className = "todo-edit-form";

      const titleLabel = document.createElement("label");
      titleLabel.textContent = "Titre";
      const titleInput = document.createElement("input");
      titleInput.type = "text";
      titleInput.value = todo.title;
      titleInput.required = true;
      titleLabel.append(titleInput);

      const descriptionLabel = document.createElement("label");
      descriptionLabel.textContent = "Description";
      const descriptionInput = document.createElement("input");
      descriptionInput.type = "text";
      descriptionInput.value = todo.description || "";
      descriptionLabel.append(descriptionInput);

      const editActions = document.createElement("div");
      editActions.className = "todo-edit-actions";

      const cancelBtn = document.createElement("button");
      cancelBtn.type = "button";
      cancelBtn.className = "btn btn-secondary";
      cancelBtn.textContent = "Annuler";
      cancelBtn.addEventListener("click", () => {
        clearError($("todo-error"));
        renderTodos(todos);
      });

      const saveBtn = document.createElement("button");
      saveBtn.type = "submit";
      saveBtn.className = "btn";
      saveBtn.textContent = "Enregistrer";

      editActions.append(cancelBtn, saveBtn);
      editForm.append(titleLabel, descriptionLabel, editActions);
      editForm.addEventListener("submit", async (event) => {
        event.preventDefault();
        const trimmedTitle = titleInput.value.trim();
        if (!trimmedTitle) {
          showError($("todo-error"), "Le titre est requis");
          titleInput.focus();
          return;
        }

        clearError($("todo-error"));
        saveBtn.disabled = true;
        try {
          await api(`/todos/${todo.id}`, {
            method: "PUT",
            body: JSON.stringify({
              title: trimmedTitle,
              description: descriptionInput.value.trim(),
            }),
          });
          saveBtn.disabled = false;
          await loadTodos();
        } catch (err) {
          showError($("todo-error"), err.message);
          saveBtn.disabled = false;
        }
      });

      item.classList.add("editing");
      checkbox.hidden = true;
      actions.hidden = true;
      content.replaceChildren(editForm);
      titleInput.focus();
    });

    const deleteBtn = document.createElement("button");
    deleteBtn.type = "button";
    deleteBtn.className = "btn btn-danger";
    deleteBtn.textContent = "Supprimer";
    deleteBtn.addEventListener("click", async () => {
      if (!window.confirm(`Êtes-vous sûr de vouloir supprimer la tâche « ${todo.title} » ?`)) return;
      clearError($("todo-error"));
      try {
        await api(`/todos/${todo.id}`, { method: "DELETE" });
        await loadTodos();
      } catch (err) {
        showError($("todo-error"), err.message);
      }
    });

    const actions = document.createElement("div");
    actions.className = "todo-actions";
    actions.append(editBtn, deleteBtn);

    item.append(checkbox, content, actions);
    list.append(item);
  }
}

async function loadTodos() {
  try {
    const todos = await api("/todos");
    renderTodos(todos);
  } catch (err) {
    if (err.status === 401) {
      logout();
      return;
    }
    showError($("todo-error"), err.message);
  }
}

$("tab-login").addEventListener("click", () => setMode("login"));
$("tab-signup").addEventListener("click", () => setMode("signup"));

$("auth-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  clearError($("auth-error"));

  const email = $("auth-email").value.trim();
  const password = $("auth-password").value;
  const path = state.mode === "login" ? "/login" : "/signup";

  try {
    const data = await api(path, {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
    state.token = data.token;
    state.email = data.user.email;
    state.role = data.user.role;
    localStorage.setItem("todo_token", state.token);
    localStorage.setItem("todo_email", state.email);
    localStorage.setItem("todo_role", state.role);
    $("auth-form").reset();
    render();
    await loadTodos();
  } catch (err) {
    showError($("auth-error"), err.message);
  }
});

$("logout-btn").addEventListener("click", logout);

$("todo-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  clearError($("todo-error"));

  const title = $("todo-title").value.trim();
  const description = $("todo-description").value.trim();
  if (!title) {
    showError($("todo-error"), "Le titre est requis");
    return;
  }

  try {
    await api("/todos", {
      method: "POST",
      body: JSON.stringify({ title, description }),
    });
    $("todo-form").reset();
    await loadTodos();
  } catch (err) {
    if (err.status === 401) {
      logout();
      return;
    }
    showError($("todo-error"), err.message);
  }
});

async function refreshMe() {
  try {
    const user = await api("/me");
    state.email = user.email;
    state.role = user.role;
    localStorage.setItem("todo_email", state.email);
    localStorage.setItem("todo_role", state.role);
    render();
  } catch (err) {
    if (err.status === 401) {
      logout();
    }
  }
}

async function init() {
  render();
  if (!state.token) {
    const refreshed = await refreshAccessToken();
    if (!refreshed) return;
  }
  await refreshMe();
  if (state.token) {
    await loadTodos();
  }
}

init();
