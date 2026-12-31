// Who is signed in to the hub, and their projects, as a button in the bar at the top of the website.
// The hub answers only the websites it was told about (--website-origin).
(function () {
  // a language chosen here holds on the hub's pages served from the same address
  document.addEventListener("click", function (e) {
    var a = e.target.closest && e.target.closest("a[hreflang]");
    if (a) document.cookie = "lang=" + a.getAttribute("hreflang") + ";path=/;max-age=31536000;samesite=lax";
  });

  var host = location.hostname;
  // the public website asks the hub; the copy the hub serves at /www/ asks where it is
  var hub = host === "www.configmagic.com" ? "https://configmagic.com"
    : location.pathname.indexOf("/www/") === 0 ? "" : null;
  if (hub === null) return;
  // the menu's Hub leads to the hub this page belongs to
  [].forEach.call(document.querySelectorAll('a[href="https://configmagic.com/hub/"]'), function (a) { a.href = hub + "/hub/"; });

  var lang = (document.documentElement.lang || location.pathname.split("/")[1] || "en").slice(0, 2);
  var words = {
    en: { in: "Sign in", out: "Sign out", none: "No projects yet", all: "All projects" },
    fr: { in: "Se connecter", out: "Se déconnecter", none: "Aucun projet pour l’instant", all: "Tous les projets" },
    es: { in: "Iniciar sesión", out: "Cerrar sesión", none: "Todavía no hay proyectos", all: "Todos los proyectos" }
  }[lang] || null;
  words = words || { in: "Sign in", out: "Sign out", none: "No projects yet", all: "All projects" };

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text) e.textContent = text;
    return e;
  }
  function link(text, href, cls) {
    var a = el("a", cls, text);
    a.href = href;
    return a;
  }

  // at the end of the logo's bar: it does not fold away into the menu on a phone
  function place(node) {
    var bar = document.querySelector("div.cm-bar");
    if (!bar) return;
    var slot = el("div", "cm-slot");
    slot.appendChild(node);
    bar.appendChild(slot);
  }

  function show(me) {
    if (!me.signed_in) {
      place(link(words.in, hub + "/site/login?back=" + encodeURIComponent(location.href), "cm-signin"));
      return;
    }
    // names come from the hub as text: they are never read as HTML
    var box = el("details", "cm-account");
    var who = el("summary", "cm-signin", me.name.split("@")[0]);
    who.title = me.name;
    box.appendChild(who);
    var menu = el("div", "cm-account-menu");
    var icons = { public: "🌐", protected: "👥", private: "🔒" };
    me.projects.forEach(function (p) {
      var a = link("", hub + p.path);
      var mark = el("span", "cm-mark", icons[p.visibility] || "");
      mark.title = p.visibility;
      a.appendChild(mark);
      a.appendChild(document.createTextNode(p.name));
      menu.appendChild(a);
    });
    if (!me.projects.length) menu.appendChild(el("span", "cm-none", words.none));
    menu.appendChild(link(words.all, hub + "/hub/", "cm-more"));
    menu.appendChild(link(words.out, hub + "/logout", "cm-more"));
    box.appendChild(menu);
    place(box);
    document.addEventListener("click", function (e) { if (!box.contains(e.target)) box.open = false; });
    document.addEventListener("keydown", function (e) { if (e.key === "Escape") box.open = false; });
  }

  function start() {
    // a hub that is away, or does not know this website, leaves the page as it was
    fetch(hub + "/api/site", { credentials: "include", headers: { Accept: "application/json" } })
      .then(function (r) { return r.ok ? r.json() : null; })
      .then(function (me) { if (me) show(me); })
      .catch(function () {});
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
