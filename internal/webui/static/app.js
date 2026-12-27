(() => {
  const PROTOCOL = 1;
  const MODULE = "mylingo-module";
  const HOST = "star-typing-host";
  const TOKEN_KEY = "st_token";
  const LANGS = [
    { code: "en", name: "English" },
    { code: "de", name: "Deutsch" },
    { code: "fr", name: "Français" },
    { code: "es", name: "Español" },
    { code: "it", name: "Italiano" },
  ];

  const state = {
    token: localStorage.getItem(TOKEN_KEY) || "",
    pilot: null,
    lang: localStorage.getItem("mylingo_lang") || "en",
    view: "home",
  };

  const $ = (id) => document.getElementById(id);

  function parentWindow() {
    try {
      if (window.parent === window) return null;
      return window.parent.location.origin === window.location.origin ? window.parent : null;
    } catch {
      return null;
    }
  }

  function webviewPort() {
    return window.chrome && window.chrome.webview ? window.chrome.webview : null;
  }

  function isEmbedded() {
    return webviewPort() !== null || parentWindow() !== null;
  }

  function postToHost(type, payload) {
    const message = Object.assign({ source: MODULE, v: PROTOCOL, type }, payload || {});
    const port = webviewPort();
    if (port) {
      port.postMessage(message);
      return;
    }
    const parent = parentWindow();
    if (parent) parent.postMessage(message, window.location.origin);
  }

  function parseHost(data) {
    if (!data || typeof data !== "object") return null;
    if (data.source !== HOST || data.v !== PROTOCOL || typeof data.type !== "string") return null;
    return data;
  }

  function onHostMessage(cb) {
    const port = webviewPort();
    if (port) {
      const listener = (ev) => {
        const m = parseHost(ev.data);
        if (m) cb(m);
      };
      port.addEventListener("message", listener);
      return;
    }
    const parent = parentWindow();
    if (!parent) return;
    window.addEventListener("message", (ev) => {
      if (ev.source !== parent || ev.origin !== window.location.origin) return;
      const m = parseHost(ev.data);
      if (m) cb(m);
    });
  }

  async function api(path, opts) {
    const headers = Object.assign({ "X-UI-Lang": "ru" }, (opts && opts.headers) || {});
    if (state.token) headers.Authorization = "Bearer " + state.token;
    if (opts && opts.body && !headers["Content-Type"]) headers["Content-Type"] = "application/json";
    const res = await fetch(path, Object.assign({}, opts, { headers }));
    const text = await res.text();
    let data = null;
    try { data = text ? JSON.parse(text) : null; } catch { data = { detail: text }; }
    if (!res.ok) {
      const err = new Error((data && (data.detail || data.message)) || res.statusText);
      err.status = res.status;
      throw err;
    }
    return data;
  }

  function setAccountButton() {
    $("btn-account").textContent = state.pilot ? state.pilot.callsign : "Вход";
  }

  function renderLangs(list) {
    const row = $("lang-row");
    row.innerHTML = "";
    (list && list.length ? list : LANGS).forEach((lang) => {
      const code = lang.code || lang;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "chip" + (code === state.lang ? " active" : "");
      btn.textContent = lang.native_name || lang.name || code.toUpperCase();
      btn.addEventListener("click", () => {
        state.lang = code;
        localStorage.setItem("mylingo_lang", code);
        renderLangs(list);
        loadHome();
      });
      row.appendChild(btn);
    });
  }

  function showView(name) {
    state.view = name;
    document.querySelectorAll(".view").forEach((el) => el.classList.add("hidden"));
    $("view-" + name).classList.remove("hidden");
    document.querySelectorAll(".tabs button").forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.view === name);
    });
    if (name === "path") loadPath();
    if (name === "english") loadEnglish();
    if (name === "books") loadBooks("");
    if (name === "teacher") loadTeacher();
  }

  function item(title, subtitle) {
    const el = document.createElement("article");
    el.className = "item";
    el.innerHTML = "<strong></strong><span></span>";
    el.querySelector("strong").textContent = title;
    el.querySelector("span").textContent = subtitle || "";
    return el;
  }

  async function loadHome() {
    try {
      const langs = await api("/api/languages");
      renderLangs(langs.languages || langs);
    } catch {
      renderLangs(LANGS);
    }
    if (!state.token) {
      $("today-line").textContent = "Войдите позывным и PIN того же аккаунта Star Typing.";
      $("path-line").textContent = "Путь " + state.lang.toUpperCase() + " откроется после входа.";
      return;
    }
    try {
      state.pilot = await api("/api/pilots/me");
      setAccountButton();
      $("today-line").textContent = "Пилот " + state.pilot.callsign + (state.pilot.xp != null ? " · " + state.pilot.xp + " XP" : "");
      postToHost("pilot", { pilotId: state.pilot.id, callsign: state.pilot.callsign });
    } catch {
      state.token = "";
      localStorage.removeItem(TOKEN_KEY);
      setAccountButton();
    }
    try {
      const path = await api("/api/languages/" + state.lang + "/path");
      const levels = path.levels || [];
      const lessons = path.lessons || [];
      if (Array.isArray(levels) && levels.length) {
        $("path-line").textContent = "Уровней на пути: " + levels.length;
      } else if (Array.isArray(lessons) && lessons.length) {
        $("path-line").textContent = "Уроков на пути: " + lessons.length;
      } else {
        $("path-line").textContent = "Путь " + state.lang.toUpperCase() + " доступен.";
      }
    } catch (err) {
      $("path-line").textContent = err.status === 401 ? "Нужен вход, чтобы открыть путь." : "Путь временно недоступен.";
    }
  }

  async function loadPath() {
    const body = $("path-body");
    body.innerHTML = "";
    if (!state.token) {
      body.appendChild(item("Нужен вход", "Путь обучения привязан к пилоту."));
      return;
    }
    try {
      const path = await api("/api/languages/" + state.lang + "/path");
      const lessons = path.lessons || [];
      if (!Array.isArray(lessons) || !lessons.length) {
        body.appendChild(item("Путь " + state.lang.toUpperCase(), "Уроки пока не собраны."));
        return;
      }
      lessons.slice(0, 24).forEach((ls) => {
        const topic = ls.topic && (ls.topic.ru || ls.topic.en);
        const title = topic || ls.id || "урок";
        const status = ls.info && ls.info.status ? ls.info.status : "";
        body.appendChild(item(String(title), [ls.id, status].filter(Boolean).join(" · ")));
      });
    } catch (err) {
      body.appendChild(item("Путь недоступен", err.message));
    }
  }

  async function loadEnglish() {
    const body = $("english-body");
    body.innerHTML = "";
    if (!state.token) {
      body.appendChild(item("Нужен вход", "Наборы английского курса открываются после входа."));
      return;
    }
    try {
      const data = await api("/api/english/sets");
      const sets = data.sets || data.items || data;
      if (Array.isArray(sets)) {
        sets.slice(0, 12).forEach((s) => body.appendChild(item(s.title || s.name || s.id || "набор", s.sub || s.level || s.cefr || "")));
      } else {
        body.appendChild(item("Наборы", "Ответ сервера получен."));
      }
    } catch (err) {
      body.appendChild(item("Курс недоступен", err.message));
    }
  }

  async function loadBooks(q) {
    const body = $("books-body");
    body.innerHTML = "";
    try {
      const path = q
        ? "/api/catalog/gutenberg/search?q=" + encodeURIComponent(q)
        : "/api/catalog/gutenberg/popular";
      const data = await api(path);
      const books = data.books || data.results || data.items || [];
      if (!books.length) {
        body.appendChild(item("Каталог", "Список пуст или сеть Gutenberg недоступна."));
        return;
      }
      books.slice(0, 16).forEach((b) => body.appendChild(item(b.title || b.name || "книга", b.authors || b.author || "")));
    } catch (err) {
      body.appendChild(item("Каталог недоступен", err.message));
    }
  }

  async function loadTeacher() {
    const body = $("teacher-body");
    body.innerHTML = "";
    if (!state.token) {
      body.appendChild(item("Нужен вход", "Кабинет открывается после входа."));
      return;
    }
    try {
      const mine = await api("/api/teacher/mine");
      const groups = mine.groups || [];
      body.appendChild(item("Мои группы", groups.length ? groups.length + " групп" : "Вы пока не состоите в группе"));
      groups.forEach((g) => body.appendChild(item(g.name || g.title || "группа", g.code || "")));
    } catch (err) {
      body.appendChild(item("Группы ученика", err.message));
    }
    if (state.pilot && state.pilot.is_teacher) {
      try {
        const cab = await api("/api/teacher/groups");
        const groups = cab.groups || cab || [];
        body.appendChild(item("Кабинет учителя", Array.isArray(groups) ? groups.length + " групп" : "доступ открыт"));
      } catch (err) {
        body.appendChild(item("Кабинет учителя", err.message));
      }
    } else {
      body.appendChild(item("Кабинет учителя", "Нужна роль учителя"));
    }
  }

  async function submitAuth(mode) {
    const callsign = $("callsign").value.trim();
    const pin = $("pin").value;
    const errEl = $("auth-error");
    errEl.hidden = true;
    try {
      const data = await api(mode === "register" ? "/api/pilots/register" : "/api/pilots/login", {
        method: "POST",
        body: JSON.stringify({ callsign, pin }),
      });
      state.token = data.token;
      localStorage.setItem(TOKEN_KEY, state.token);
      $("auth").close();
      await loadHome();
    } catch (err) {
      errEl.hidden = false;
      errEl.textContent = err.message || "Не удалось войти";
    }
  }

  $("btn-account").addEventListener("click", () => $("auth").showModal());
  $("btn-path").addEventListener("click", () => showView("path"));
  $("btn-english").addEventListener("click", () => showView("english"));
  $("gutenberg-form").addEventListener("submit", (ev) => {
    ev.preventDefault();
    loadBooks($("gutenberg-q").value.trim());
  });
  $("auth-form").addEventListener("submit", (ev) => {
    const mode = ev.submitter && ev.submitter.value;
    if (mode === "cancel") return;
    ev.preventDefault();
    submitAuth(mode === "register" ? "register" : "login");
  });
  document.querySelectorAll(".tabs button").forEach((btn) => {
    btn.addEventListener("click", () => showView(btn.dataset.view));
  });

  onHostMessage((m) => {
    if (m.type === "pilot" || m.type === "refresh") loadHome();
    if (m.type === "context" && m.studyLang) {
      state.lang = m.studyLang;
      loadHome();
    }
  });

  if ("serviceWorker" in navigator) {
    navigator.serviceWorker.register("sw.js").catch(() => undefined);
  }

  renderLangs(LANGS);
  setAccountButton();
  loadHome().finally(() => postToHost("ready"));
  if (isEmbedded()) document.body.dataset.embedded = "1";
})();
