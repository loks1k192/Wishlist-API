// Minimal SPA for the wishlist API. No build step, no framework.

const API = "/api/v1";
const state = {
  get token() { return localStorage.getItem("wl.token"); },
  set token(v) { v ? localStorage.setItem("wl.token", v) : localStorage.removeItem("wl.token"); },
  get email() { return localStorage.getItem("wl.email"); },
  set email(v) { v ? localStorage.setItem("wl.email", v) : localStorage.removeItem("wl.email"); },
};

async function api(path, { method = "GET", body, auth = false } = {}) {
  const headers = { "Content-Type": "application/json" };
  if (auth && state.token) headers.Authorization = "Bearer " + state.token;
  const res = await fetch(API + path, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  if (res.status === 204) return null;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const msg = data.error || ("HTTP " + res.status);
    throw new Error(msg);
  }
  return data;
}

function $(sel, root = document) { return root.querySelector(sel); }
function $$(sel, root = document) { return Array.from(root.querySelectorAll(sel)); }
function h(tag, attrs = {}, ...children) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") el.className = v;
    else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else if (v != null) el.setAttribute(k, v);
  }
  for (const c of children) {
    if (c == null) continue;
    el.append(c.nodeType ? c : document.createTextNode(String(c)));
  }
  return el;
}

function showError(msg) {
  const existing = $(".error");
  if (existing) existing.remove();
  const el = h("p", { class: "error" }, msg);
  $("#app").prepend(el);
  setTimeout(() => el.remove(), 5000);
}

function render(templateId) {
  const tpl = document.getElementById(templateId);
  const app = $("#app");
  app.innerHTML = "";
  app.append(tpl.content.cloneNode(true));
}

function renderNav() {
  const nav = $("#nav");
  nav.innerHTML = "";
  if (state.token) {
    nav.append(h("span", { class: "badge" }, state.email || ""));
    nav.append(h("button", { onclick: logout }, "Log out"));
  }
}

function logout() {
  state.token = null;
  state.email = null;
  location.hash = "#/login";
  route();
}

// --- Routes ---
async function renderLogin() {
  render("tpl-auth");
  $("#login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    try {
      const r = await api("/auth/login", { method: "POST", body: { email: fd.get("email"), password: fd.get("password") } });
      state.token = r.token;
      state.email = r.user.email;
      location.hash = "#/";
      route();
    } catch (err) { showError(err.message); }
  });
  $("#register-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    try {
      const r = await api("/auth/register", { method: "POST", body: { email: fd.get("email"), password: fd.get("password") } });
      state.token = r.token;
      state.email = r.user.email;
      location.hash = "#/";
      route();
    } catch (err) { showError(err.message); }
  });
}

async function renderDashboard() {
  if (!state.token) { location.hash = "#/login"; return route(); }
  render("tpl-dashboard");
  $("#create-wishlist").addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const body = { title: fd.get("title"), description: fd.get("description") || "" };
    const d = fd.get("event_date");
    if (d) body.event_date = d;
    try {
      await api("/wishlists", { method: "POST", body, auth: true });
      e.target.reset();
      loadList();
    } catch (err) { showError(err.message); }
  });
  loadList();
}

async function loadList() {
  try {
    const items = await api("/wishlists", { auth: true });
    const ul = $("#wishlists");
    ul.innerHTML = "";
    if (!items || items.length === 0) {
      ul.append(h("li", {}, "No wishlists yet."));
      return;
    }
    for (const w of items) {
      const li = h("li", {},
        h("div", { class: "meta" },
          h("h4", {}, w.title),
          h("p", {}, (w.description || "") + (w.event_date ? " · " + w.event_date : "")),
        ),
        h("div", { class: "actions" },
          h("button", { onclick: () => { location.hash = "#/w/" + w.id; route(); } }, "Open"),
        ),
      );
      ul.append(li);
    }
  } catch (err) {
    if (err.message === "unauthorized") { logout(); return; }
    showError(err.message);
  }
}

async function renderWishlist(id) {
  if (!state.token) { location.hash = "#/login"; return route(); }
  render("tpl-wishlist");
  try {
    const w = await api("/wishlists/" + id, { auth: true });
    $("#w-title").textContent = w.title;
    $("#w-desc").textContent = w.description || "";
    $("#w-date").textContent = w.event_date ? "Event: " + w.event_date : "";
    const link = $("#w-link");
    link.href = w.public_url;
    link.textContent = w.public_url;

    const ul = $("#items");
    ul.innerHTML = "";
    for (const it of w.items) {
      ul.append(h("li", {},
        h("div", { class: "meta" },
          h("h4", {}, it.title, " ", h("span", { class: "badge" }, "★" + it.priority)),
          h("p", {}, it.description || ""),
          it.product_url ? h("p", {}, h("a", { href: it.product_url, target: "_blank" }, it.product_url)) : null,
        ),
        h("div", { class: "actions" },
          h("button", { class: "danger", onclick: async () => {
            if (!confirm("Delete this item?")) return;
            try { await api(`/wishlists/${id}/items/${it.id}`, { method: "DELETE", auth: true }); renderWishlist(id); }
            catch (err) { showError(err.message); }
          } }, "Delete"),
        ),
      ));
    }

    $("#create-item").addEventListener("submit", async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      const body = {
        title: fd.get("title"),
        description: fd.get("description") || "",
        product_url: fd.get("product_url") || "",
        priority: Number(fd.get("priority")),
      };
      try {
        await api(`/wishlists/${id}/items`, { method: "POST", body, auth: true });
        e.target.reset();
        renderWishlist(id);
      } catch (err) { showError(err.message); }
    });

    $("#delete-wishlist").addEventListener("click", async () => {
      if (!confirm("Delete this wishlist and all items?")) return;
      try {
        await api("/wishlists/" + id, { method: "DELETE", auth: true });
        location.hash = "#/";
        route();
      } catch (err) { showError(err.message); }
    });
  } catch (err) {
    if (err.message === "unauthorized") { logout(); return; }
    showError(err.message);
  }
}

async function renderPublic(token) {
  render("tpl-public");
  try {
    const w = await api("/public/wishlists/" + encodeURIComponent(token));
    $("#p-title").textContent = w.title;
    $("#p-desc").textContent = w.description || "";
    $("#p-date").textContent = w.event_date ? "Event: " + w.event_date : "";
    const ul = $("#p-items");
    ul.innerHTML = "";
    const sorted = [...w.items].sort((a, b) => b.priority - a.priority);
    for (const it of sorted) {
      const badge = it.is_reserved
        ? h("span", { class: "badge reserved" }, "Reserved")
        : h("span", { class: "badge" }, "★" + it.priority);
      const actions = h("div", { class: "actions" });
      if (!it.is_reserved) {
        actions.append(h("button", { onclick: async () => {
          if (!confirm(`Reserve "${it.title}"?`)) return;
          try {
            await api(`/public/wishlists/${encodeURIComponent(token)}/items/${it.id}/reserve`, { method: "POST" });
            renderPublic(token);
          } catch (err) { showError(err.message); }
        } }, "Reserve"));
      }
      ul.append(h("li", { class: it.is_reserved ? "reserved" : "" },
        h("div", { class: "meta" },
          h("h4", {}, it.title, " ", badge),
          h("p", {}, it.description || ""),
          it.product_url ? h("p", {}, h("a", { href: it.product_url, target: "_blank" }, it.product_url)) : null,
        ),
        actions,
      ));
    }
  } catch (err) { showError(err.message); }
}

function route() {
  renderNav();
  const hash = location.hash || "#/";
  if (hash.startsWith("#/login")) return renderLogin();
  if (hash.startsWith("#/p/")) return renderPublic(decodeURIComponent(hash.slice(4)));
  if (hash.startsWith("#/w/")) return renderWishlist(hash.slice(4));
  if (hash === "#/" || hash === "") {
    if (!state.token) { location.hash = "#/login"; return renderLogin(); }
    return renderDashboard();
  }
  return renderDashboard();
}

// /p/<token> (no hash) → friendly redirect to SPA public view
(function bootstrapDeepLink() {
  const m = location.pathname.match(/^\/p\/([^/]+)$/);
  if (m) {
    history.replaceState(null, "", "/#/p/" + m[1]);
  }
})();

window.addEventListener("hashchange", route);
window.addEventListener("load", route);
