// Each animal opens the short page on what it stands by; so do F1 and the "?" in the top
// bar, beside the language and the account. The desktop application sets window.cmHelpOpen to
// show the page in a window of its own.
(function () {
  if (window.cmHelp || !window.cmHelpPages) return;
  window.cmHelp = true;
  var words = { en: ['Help', 'Close'], fr: ['Aide', 'Fermer'], es: ['Ayuda', 'Cerrar'], ru: ['Помощь', 'Закрыть'], ar: ['مساعدة', 'إغلاق'] };
  function lang() { var l = (document.documentElement.lang || 'en').slice(0, 2); return words[l] ? l : 'en'; }
  // the animal of what is on screen
  function who() {
    var img = document.querySelector('img.cm-animal[data-who]');
    if (img) return img.getAttribute('data-who');
    if (document.body.matches('.setup, .admin, .setup_ucap')) return 'dog';
    var page = document.querySelector('.page:not([hidden])');
    if (page) return { 'page-requests': 'mouse', 'page-signin': 'dog' }[page.id] || 'cat';
    var side = document.getElementById('side');
    return side && !side.hidden ? 'ladybug' : 'cat';
  }
  function open(name) {
    if (document.querySelector('dialog.cm-help-d[open]')) return;
    var l = lang();
    if (window.cmHelpOpen) return window.cmHelpOpen(name, l);
    var texts = window.cmHelpPages[l] || window.cmHelpPages.en;
    var d = document.createElement('dialog'), x = document.createElement('button'), body = document.createElement('div'), pic = document.createElement('img');
    d.className = 'cm-help-d';
    d.setAttribute('dir', l === 'ar' ? 'rtl' : 'ltr');
    x.type = 'button'; x.className = 'cm-help-x'; x.textContent = '×'; x.setAttribute('aria-label', words[l][1]);
    x.onclick = function () { d.close(); };
    pic.src = window.cmAnimals[name]; pic.alt = '';
    body.innerHTML = texts[name]; // Configmagic's own pages, built into the program
    if (!window.cmHelpPages[l]) body.lang = 'en';
    d.append(x, pic, body);
    d.addEventListener('click', function (e) { if (e.target === d) d.close(); });
    d.addEventListener('close', function () { d.remove(); });
    document.body.appendChild(d);
    d.showModal();
  }
  var style = document.createElement('style');
  style.textContent = 'img.cm-animal[data-who]{pointer-events:auto;cursor:help}.page::after,#view::after,div.content::after{cursor:help}' +
    '.cm-help-b{display:block;margin:12px;width:36px;height:36px;min-height:0;padding:0;border-radius:50%;border:1px solid #8884;background:#5b3fd1;color:#fff;font:bold 17px system-ui;cursor:help;opacity:.85}' +
    'body:has(#apptools:not([hidden])) #projtools .cm-help-b{display:none}.cm-help-b.in{margin:0;align-self:center;width:40px;height:40px;min-width:40px;border-radius:8px;border:1px solid var(--line,#ffffff55);background:none;color:inherit}' +
    '.cm-help-d{max-width:min(32rem,92vw);max-height:85vh;overflow:auto;border:1px solid #8886;border-radius:12px;padding:18px 20px;text-align:start}.cm-help-d::backdrop{background:#0008}' +
    '.cm-help-d h2{text-transform:none;letter-spacing:0;font-size:1.3rem;color:inherit;margin:.6rem 0}.cm-help-d>img{height:56px;width:auto}.cm-help-x{float:inline-end;min-height:0;border:0;background:none;color:inherit;font-size:24px;cursor:pointer}@media print{.cm-help-b,.cm-help-d{display:none}}';
  document.head.appendChild(style);
  function start() {
    var b = document.createElement('button');
    b.type = 'button'; b.className = 'cm-help-b'; b.textContent = '?';
    b.setAttribute('aria-label', words[lang()][0]); b.title = words[lang()][0];
    b.onclick = function () { open(who()); };
    // with the page's own tools; a page without any has it at its end
    // (the app has two rows of icons, one for its start screen and one for a project, and
    // only one of them shows)
    var app = document.querySelectorAll('#apptools, #projtools');
    var bar = app.length ? app[0] : document.querySelector('.cm-tools, .cm-head .tools');
    if (!bar) { document.body.appendChild(b); return; }
    b.className = 'cm-help-b in';
    bar.insertBefore(b, bar.firstChild);
    for (var i = 1; i < app.length; i++) {
      var again = b.cloneNode(true);
      again.onclick = b.onclick;
      app[i].insertBefore(again, app[i].firstChild);
    }
  }
  if (document.body) start(); else addEventListener('DOMContentLoaded', start);
  // F1 is help, here rather than the browser's own
  document.addEventListener('keydown', function (e) {
    if (e.key !== 'F1' || e.ctrlKey || e.altKey || e.metaKey || e.shiftKey) return;
    e.preventDefault();
    open(who());
  });
  document.addEventListener('click', function (e) {
    var t = e.target;
    if (t.matches && t.matches('img.cm-animal[data-who]')) return open(t.getAttribute('data-who'));
    // the app draws its animal after the view's content, at the far end of its last line
    if (t.matches && (t.matches('.page, div.content') || t.id === 'view')) {
      var r = t.getBoundingClientRect(), rtl = document.documentElement.dir === 'rtl';
      if (e.clientY > r.bottom - 42 && (rtl ? e.clientX < r.left + 80 : e.clientX > r.right - 80)) open(who());
    }
    // and the four of the opening screen
    else if (t.closest && t.closest('.scene')) open('ladybug');
  });
})();
