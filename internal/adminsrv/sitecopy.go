package adminsrv

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// A copy button at the right of every listing of a website page. The pages allow no script but
// this one, named by its hash: nothing written in a page can run.
const copyScript = `(function(){
var w={en:["Copy","Copied"],fr:["Copier","Copié"],es:["Copiar","Copiado"],ru:["Копировать","Скопировано"],ar:["نسخ","تم النسخ"]}[(document.documentElement.lang||"").slice(0,2)]||["Copy","Copied"];
function svg(s){return '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'+s+'</svg>'}
var copy=svg('<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>'),check=svg('<path d="M20 6 9 17l-5-5"/>');
document.querySelectorAll(".site-page pre").forEach(function(pre){
var box=document.createElement("div"),b=document.createElement("button"),t;
box.className="cm-code";b.type="button";b.className="cm-code-copy";
function show(i,words){b.innerHTML=i;b.title=words;b.setAttribute("aria-label",words)}
show(copy,w[0]);
b.onclick=function(){var select=function(){getSelection().selectAllChildren(pre)};
if(!navigator.clipboard)return select();
navigator.clipboard.writeText(pre.textContent.replace(/\n$/,"")).then(function(){clearTimeout(t);show(check,w[1]);t=setTimeout(function(){show(copy,w[0])},1500)},select)};
pre.tabIndex=0;pre.parentNode.insertBefore(box,pre);box.appendChild(pre);box.appendChild(b)})})();`

const copyStyle = `<style>.cm-code{position:relative;margin:1em 0}.cm-code>pre{margin:0;padding-inline-end:3.2rem!important;min-height:2.6rem;direction:ltr}.cm-code .cm-code-copy{position:absolute;top:50%;transform:translateY(-50%);right:.5rem;display:inline-flex;align-items:center;justify-content:center;width:2rem;height:2rem;min-height:0;margin:0;padding:0;line-height:1;border:1px solid var(--line);border-radius:6px;background:var(--card);color:inherit;cursor:pointer}.cm-code-copy:focus-visible{outline:3px solid #f5b400;outline-offset:2px}@media print{.cm-code-copy{display:none}}</style>`

var copyHash = func() string {
	sum := sha256.Sum256([]byte(copyScript))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}()

// copyButtons is what a page with this body needs for its listings to be copied, or nothing.
func copyButtons(body string) string {
	if !strings.Contains(body, "<pre") {
		return ""
	}
	return copyStyle + "<script>" + copyScript + "</script>"
}
