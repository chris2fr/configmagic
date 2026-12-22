// A "Copy" button on every code listing.
(function () {
  var fr = (document.documentElement.lang || "").slice(0, 2) === "fr" || location.pathname.indexOf("/fr/") === 0;
  var label = fr ? "Copier" : "Copy", done = fr ? "Copié ✓" : "Copied ✓";

  function add() {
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
      b.textContent = label;
      b.setAttribute("aria-live", "polite");
      b.onclick = function () {
        var select = function () { getSelection().selectAllChildren(code); };
        if (!navigator.clipboard) return select(); // no clipboard outside https: select it instead
        navigator.clipboard.writeText(code.textContent.replace(/\n$/, "")).then(function () {
          b.textContent = done;
          setTimeout(function () { b.textContent = label; }, 2000);
        }, select);
      };
      box.appendChild(b);
    });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", add);
  else add();
})();
