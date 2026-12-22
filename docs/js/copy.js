// Copy buttons: one on every code listing, and the ones written in a page (.cm-copy).
// Each is an icon, which becomes a check mark for a moment once the text is copied.
(function () {
  var fr = (document.documentElement.lang || "").slice(0, 2) === "fr" || location.pathname.indexOf("/fr/") === 0;
  var label = fr ? "Copier" : "Copy", done = fr ? "Copié" : "Copied";

  function svg(shape) {
    return '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' + shape + "</svg>";
  }
  var copy = svg('<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>');
  var check = svg('<path d="M20 6 9 17l-5-5"/>');

  // the icon says nothing to a screen reader: the words are kept beside it, unseen
  function show(b, icon, words) {
    b.innerHTML = icon + '<span class="cm-sr" aria-live="polite">' + words + "</span>";
    b.title = words;
  }

  function wire(b, source) {
    var timer;
    show(b, copy, label);
    b.onclick = function () {
      var select = function () { getSelection().selectAllChildren(source); };
      if (!navigator.clipboard) return select(); // no clipboard outside https: select it instead
      navigator.clipboard.writeText(source.textContent.replace(/\n$/, "")).then(function () {
        clearTimeout(timer);
        show(b, check, done);
        b.classList.add("cm-done");
        timer = setTimeout(function () { show(b, copy, label); b.classList.remove("cm-done"); }, 1500);
      }, select);
    };
  }

  function add() {
    document.querySelectorAll("button.cm-copy").forEach(function (b) { wire(b, b.previousElementSibling); });
    document.querySelectorAll("pre > code").forEach(function (code) {
      var pre = code.parentNode;
      // a box around the listing, so the button stays put when a long line is scrolled
      var box = document.createElement("div");
      box.className = "cm-code";
      pre.parentNode.insertBefore(box, pre);
      box.appendChild(pre);
      var b = document.createElement("button");
      b.type = "button";
      b.className = "cm-code-copy";
      wire(b, code);
      box.appendChild(b);
    });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", add);
  else add();
})();
