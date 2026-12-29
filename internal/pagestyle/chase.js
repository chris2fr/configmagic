// Now and then, for a few seconds, the cat or the mouse goes after the pointer, then goes home.
// It never takes a click, and stays still for those who turn animations off.
(function () {
  if (window.cmChase || !window.matchMedia) return;
  window.cmChase = true;
  if (!matchMedia('(pointer: fine)').matches || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  var px = 0, py = 0, moved = 0;
  addEventListener('mousemove', function (e) { px = e.clientX; py = e.clientY; moved = Date.now(); }, { passive: true });
  // the one on screen: a drawing of the page's, or the app's on the view that is shown
  function quarry() {
    var img = document.querySelector('img.cm-animal[data-chases]');
    if (img) return { el: img, box: img.getBoundingClientRect(), move: function (x, y, s) { img.style.transform = x || y ? 'translate(' + x + 'px,' + y + 'px) scaleX(' + s + ')' : ''; img.style.pointerEvents = x || y ? 'none' : ''; } };
    // or a view of the app, or of Fossil's skin
    var view = document.querySelector('.page:not([hidden])') || document.querySelector('#view:not([hidden])') || document.querySelector('body:not(.setup):not(.admin) div.content');
    if (!view || view.id === 'page-signin') return null;
    var r = view.getBoundingClientRect(), rtl = document.documentElement.dir === 'rtl', root = document.documentElement.style;
    return { box: { left: rtl ? r.left : r.right - 40, top: r.bottom - 34, width: 40, height: 34 }, move: function (x, y) { root.setProperty('--cm-x', x + 'px'); root.setProperty('--cm-y', y + 'px'); } };
  }
  function chase() {
    var q = !document.hidden && Date.now() - moved < 10000 && quarry();
    if (!q || q.box.top > innerHeight || q.box.top + q.box.height < 0) return later();
    var homeX = q.box.left + q.box.width / 2, homeY = q.box.top + q.box.height / 2;
    var x = 0, y = 0, started = null, side = 1, lasts = 2500 + Math.random() * 3000;
    requestAnimationFrame(function step(now) {
      if (started === null) started = now;
      var done = now - started > lasts;
      // it keeps a little short of the pointer, and inside the window
      var tx = done ? 0 : Math.max(24, Math.min(innerWidth - 24, px - 30)) - homeX;
      var ty = done ? 0 : Math.max(24, Math.min(innerHeight - 24, py + 24)) - homeY;
      var dx = (tx - x) * 0.06;
      x += dx; y += (ty - y) * 0.06;
      if (Math.abs(dx) > 0.5) side = dx > 0 ? -1 : 1;
      // never further out than the page goes, or it would start to scroll
      if (!q.el) { if (document.documentElement.dir === 'rtl') x = Math.max(0, x); else x = Math.min(0, x); y = Math.min(0, y); }
      if (done && Math.abs(x) < 1 && Math.abs(y) < 1) { q.move(0, 0, 1); return later(); }
      q.move(Math.round(x), Math.round(y), side);
      requestAnimationFrame(step);
    });
  }
  function later() { setTimeout(chase, 100000 + Math.random() * 200000); }
  setTimeout(chase, 30000 + Math.random() * 60000);
})();
