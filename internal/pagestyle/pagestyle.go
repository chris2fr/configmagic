// Package pagestyle is the look of the small pages the server writes itself (the project list,
// "no access", the sign-in form): the same violet and greys as the administration site and the
// website, light and dark, so the sites feel like one. Keep it in step with web/admin.html.
package pagestyle

import (
	"html"
	"net/http"
	"strings"
)

// CSS is the style sheet (no scripts, nothing fetched).
const CSS = `:root{--bg:#f6f7f9;--fg:#1b1f24;--muted:#667085;--card:#fff;--line:#dde1e7;--accent:#5b3fd1;--bad:#b42318;color-scheme:light dark;font:16px/1.45 system-ui,sans-serif}
@media (prefers-color-scheme:dark){:root{--bg:#14161a;--fg:#e8eaed;--muted:#9aa3b2;--card:#1e2127;--line:#2f343c;--accent:#7357e4;--bad:#f97066}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg)}
main{max-width:72rem;margin:0 auto;padding:1rem max(1rem,env(safe-area-inset-right)) max(1rem,env(safe-area-inset-bottom)) max(1rem,env(safe-area-inset-left))}main>*{max-width:40rem}
h1{font-size:1.25rem;margin:.5rem 0}
a{color:var(--accent)}@media (prefers-color-scheme:dark){a{color:#b9aef7}}
:focus-visible{outline:3px solid #f5b400;outline-offset:2px}
.muted{color:var(--muted)}.err{color:var(--bad)}
ul.list{list-style:none;padding:0;margin:1rem 0;display:flex;flex-direction:column;gap:8px}
ul.list li{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 12px}
ul.list small{color:var(--muted)}
label{display:block;margin:1rem 0 .25rem;color:var(--muted);font-size:.9rem}
input,button{font:inherit;min-height:44px;padding:8px 12px;border:1px solid var(--line);border-radius:8px;background:var(--card);color:var(--fg)}
input{width:100%}
button{cursor:pointer;margin-top:1.5rem}button.primary,button[type=submit]{background:var(--accent);border-color:var(--accent);color:#fff}
@media (prefers-reduced-motion:reduce){*{transition:none!important;animation:none!important}}`

// Bar is the style of the violet bars of every ConfigMagic site (.cm-bar: the name at the top,
// the links between the sites at the foot) and of the title band (.cm-head). The very same text is in each page
// that cannot read this package (the website, the Fossil skin, web/*.html, services/*.py);
// TestOneLook says which copy differs.
const Bar = `:root{--bar:#2e1f7a;--head:#4a32b0;--green:#2ea043}@media (prefers-color-scheme:dark){:root{--bar:#1d1350;--head:#2e1f7a}}.cm-bar,.cm-head{color:#fff;padding:.4rem max(1rem,calc(50% - 35rem));display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.2rem 1rem;line-height:1.4}.cm-bar{background:var(--bar);font-size:.9rem;padding-top:max(.4rem,env(safe-area-inset-top))}.cm-bar a,.cm-bar b,.cm-bar a:visited{color:#e0d9ff;text-decoration:none;font-weight:400}.cm-bar a:hover{color:#fff;text-decoration:underline}.cm-bar a.cm-brand,.cm-bar a.cm-brand:visited{display:flex;align-items:center;gap:.5rem;color:#fff;font-size:1.05rem;font-weight:700}.cm-brand img{display:block;width:38px;height:30px;filter:none}.cm-bar nav{display:flex;flex-wrap:wrap;margin:0 -.6rem;min-height:0;overflow:hidden}.cm-bar nav>*{padding:.3rem .6rem;margin-inline-start:-1px}.cm-bar nav a:focus-visible{outline-offset:-3px}.cm-bar nav>*+*{border-inline-start:1px solid #6a5bb5}.cm-bar nav b,.cm-bar nav b a,.cm-bar nav b a:visited{color:#fff;font-weight:700}.cm-head{background:var(--head);padding-top:.8rem;padding-bottom:.8rem}.cm-head,.cm-line{border-bottom:3px solid var(--green)}.cm-head h1{margin:0;font-size:1.4rem;font-weight:600;line-height:1.3;color:#fff}.cm-head button{background:transparent;color:#fff;border-color:#9d8fe6}.cm-head button.on{background:#fff;color:#2e1f7a;border-color:#fff}.cm-bar.cm-foot{justify-content:center;margin-top:1.5rem;padding-bottom:max(.4rem,env(safe-area-inset-bottom))}`

// icon is the ConfigMagic favicon (branding/icon.svg), inlined so every page is self-contained.
const icon = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA2NCA2NCIgcm9sZT0iaW1nIiBhcmlhLWxhYmVsbGVkYnk9InQiPgogIDx0aXRsZSBpZD0idCI+Q29uZmlnTWFnaWM8L3RpdGxlPgogIDxkZWZzPjxyYWRpYWxHcmFkaWVudCBpZD0ic3YiIGN4PSIwLjM1IiBjeT0iMC4zIiByPSIwLjkiPjxzdG9wIG9mZnNldD0iMCIgc3RvcC1jb2xvcj0iI2VlZjBmMCIvPjxzdG9wIG9mZnNldD0iMC42IiBzdG9wLWNvbG9yPSIjYmNjMGMwIi8+PHN0b3Agb2Zmc2V0PSIxIiBzdG9wLWNvbG9yPSIjOGY5MzkzIi8+PC9yYWRpYWxHcmFkaWVudD48L2RlZnM+CiAgPHJlY3Qgd2lkdGg9IjY0IiBoZWlnaHQ9IjY0IiByeD0iMTQiIGZpbGw9InVybCgjc3YpIi8+PHJlY3QgeD0iMiIgeT0iMiIgd2lkdGg9IjYwIiBoZWlnaHQ9IjYwIiByeD0iMTIiIGZpbGw9Im5vbmUiIHN0cm9rZT0iI2I1ZTNiMCIgc3Ryb2tlLXdpZHRoPSIzIi8+PGcgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjMuNCIgc3Ryb2tlLWxpbmVqb2luPSJyb3VuZCIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48cGF0aCBkPSJNMTEgMzggTDEzIDI0IEwyMyAzMnogTTUzIDM4IEw1MSAyNCBMNDEgMzJ6IiBmaWxsPSIjYWViNWM2Ii8+PGVsbGlwc2UgY3g9IjMyIiBjeT0iNDMiIHJ4PSIyMSIgcnk9IjE1IiBmaWxsPSIjYWViNWM2Ii8+PHBhdGggZD0iTTIyIDMyIEwyNCA2IEg0MCBMNDIgMzJ6IiBmaWxsPSIjZmZmZGY2Ii8+PC9nPjxwYXRoIGQ9Ik0yMy40IDE0IEg0MC42IEw0MS4yIDIxIEgyMi44eiBNMjIuNiAyNiBINDEuNCBMNDEuOCAzMiBIMjIuMnoiIGZpbGw9IiNkNjNiM2IiLz48cGF0aCBkPSJNMjIgMzIgTDI0IDYgSDQwIEw0MiAzMnoiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSIzLjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiLz48ZWxsaXBzZSBjeD0iMzIiIGN5PSIzMiIgcng9IjI1IiByeT0iNC41IiBmaWxsPSIjZDYzYjNiIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMy40Ii8+PGNpcmNsZSBjeD0iMjQiIGN5PSI0MyIgcj0iNC42IiBmaWxsPSIjZThmZjdhIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi40Ii8+PGNpcmNsZSBjeD0iNDAiIGN5PSI0MyIgcj0iNC42IiBmaWxsPSIjZThmZjdhIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi40Ii8+PGVsbGlwc2UgY3g9IjI0IiBjeT0iNDMiIHJ4PSIxLjUiIHJ5PSIzLjYiIGZpbGw9IiMxYjEwMzAiLz48ZWxsaXBzZSBjeD0iNDAiIGN5PSI0MyIgcng9IjEuNSIgcnk9IjMuNiIgZmlsbD0iIzFiMTAzMCIvPjxwYXRoIGQ9Ik0yOS41IDQ5IGg1IGwtMi41IDN6IiBmaWxsPSIjZmY3YWEyIi8+Cjwvc3ZnPgo="

// logo is the whole cat (docs/img/cat.svg), shown in the page; icon, its head, is for the tab.
const logo = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9Ii0xOCAxNTQgMzQxIDI3MCIgcm9sZT0iaW1nIiBhcmlhLWxhYmVsbGVkYnk9InQiPjx0aXRsZSBpZD0idCI+VGhlIGNhdDwvdGl0bGU+PGRlZnM+CiAgICA8bGluZWFyR3JhZGllbnQgaWQ9InNreSIgeDE9IjAiIHkxPSIwIiB4Mj0iMCIgeTI9IjEiPgogICAgICA8c3RvcCBvZmZzZXQ9IjAiIHN0b3AtY29sb3I9IiM4ZmQzZmYiPjwvc3RvcD48c3RvcCBvZmZzZXQ9IjAuNyIgc3RvcC1jb2xvcj0iI2Q2ZjBmZiI+PC9zdG9wPjxzdG9wIG9mZnNldD0iMSIgc3RvcC1jb2xvcj0iI2ZmZjRjZiI+PC9zdG9wPgogICAgPC9saW5lYXJHcmFkaWVudD4KICAgIDxyYWRpYWxHcmFkaWVudCBpZD0iZ2xvdyIgY3g9IjAuNSIgY3k9IjAuNSIgcj0iMC41Ij4KICAgICAgPHN0b3Agb2Zmc2V0PSIwIiBzdG9wLWNvbG9yPSIjZmZmNmMyIiBzdG9wLW9wYWNpdHk9Ii45NSI+PC9zdG9wPjxzdG9wIG9mZnNldD0iMSIgc3RvcC1jb2xvcj0iI2ZmZDU0YSIgc3RvcC1vcGFjaXR5PSIwIj48L3N0b3A+CiAgICA8L3JhZGlhbEdyYWRpZW50PgogICAgPGNsaXBQYXRoIGlkPSJjYXJkIj48cmVjdCB3aWR0aD0iNTEyIiBoZWlnaHQ9IjUxMiIgcng9IjEwNCI+PC9yZWN0PjwvY2xpcFBhdGg+CiAgPC9kZWZzPjxnIHRyYW5zZm9ybT0idHJhbnNsYXRlKDEyMCAzMzApIj4KICAgICAgPCEtLSBmbG93aW5nIGdyZXkgY2xvYWsgLS0+CiAgICAgIDxwYXRoIGQ9Ik0tMzQgLTMwIFEtOTYgLTM2IC0xMjggLTQgUS0xMDAgMCAtMTEyIDI2IFEtNzggMTQgLTY0IDM0IFEtNDAgMjQgLTIyIDM2IFEtNiAtMiAtMzQgLTMweiIgZmlsbD0iIzZkNzU5MCIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgPCEtLSB0YWlsIC0tPgogICAgICA8cGF0aCBkPSJNLTcwIDIwIFEtMTEyIDEwIC0xMDQgLTM4IFEtMTAwIC02MiAtNzYgLTY0IiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMTYiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICA8cGF0aCBkPSJNLTcwIDIwIFEtMTEyIDEwIC0xMDQgLTM4IFEtMTAwIC02MiAtNzYgLTY0IiBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iMTAiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICA8cGF0aCBkPSJNLTcwIC03NiBsNCAxMiAxMiA0IC0xMiA0IC00IDEyIC00IC0xMiAtMTIgLTQgMTIgLTR6IiBmaWxsPSIjZmZlMjdhIj48L3BhdGg+CiAgICAgIDwhLS0gYmFjayBsZWdzIC0tPgogICAgICA8ZyBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMTUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIgZmlsbD0ibm9uZSI+PHBhdGggZD0iTS00NCAyOCBsLTM0IDMwIj48L3BhdGg+PHBhdGggZD0iTS0yMCAzNCBsLTIwIDM2Ij48L3BhdGg+PC9nPgogICAgICA8ZyBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iOSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBmaWxsPSJub25lIj48cGF0aCBkPSJNLTQ0IDI4IGwtMzQgMzAiPjwvcGF0aD48cGF0aCBkPSJNLTIwIDM0IGwtMjAgMzYiPjwvcGF0aD48L2c+CiAgICAgIDwhLS0gYm9keSAtLT4KICAgICAgPHBhdGggZD0iTS03NiA4IFEtNzAgLTM0IC0xMCAtMzQgUTUwIC0zNiA2MiA0IFE2NiA0MCAyMCA0NiBRLTQwIDU0IC03NiA4eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvcGF0aD4KICAgICAgPHBhdGggZD0iTS0zMCAtMzAgcTYgMTAgMCAyMiBNLTggLTM0IHE2IDEwIDAgMjIgTTE0IC0zNCBxNiAxMCAwIDIyIiBzdHJva2U9IiM4YTkyYTgiIHN0cm9rZS13aWR0aD0iNSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgIDxwYXRoIGQ9Ik0tOCAzMCBRMzAgMzggNTYgMTQgUTUwIDQ0IDE0IDQ2IFEtMTQgNDYgLTggMzB6IiBmaWxsPSIjZWVmMGY3Ij48L3BhdGg+CiAgICAgIDwhLS0gZnJvbnQgbGVncyAtLT4KICAgICAgPGcgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjE2IiBzdHJva2UtbGluZWNhcD0icm91bmQiIGZpbGw9Im5vbmUiPjxwYXRoIGQ9Ik00MCAyOCBsMzQgMjIiPjwvcGF0aD48cGF0aCBkPSJNMjYgMzQgbDE0IDQwIj48L3BhdGg+PC9nPgogICAgICA8ZyBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iOSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBmaWxsPSJub25lIj48cGF0aCBkPSJNNDAgMjggbDM0IDIyIj48L3BhdGg+PHBhdGggZD0iTTI2IDM0IGwxNCA0MCI+PC9wYXRoPjwvZz4KICAgICAgPGNpcmNsZSBjeD0iNzYiIGN5PSI1MiIgcj0iOCIgZmlsbD0iI2VlZjBmNyIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjMiPjwvY2lyY2xlPgogICAgICA8Y2lyY2xlIGN4PSI0MCIgY3k9Ijc2IiByPSI4IiBmaWxsPSIjZWVmMGY3IiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMyI+PC9jaXJjbGU+CiAgICAgIDxnIHRyYW5zZm9ybT0idHJhbnNsYXRlKDQ4IC00NCkiPgogICAgICAgIDwhLS0gZWFycyAtLT4KICAgICAgICA8cGF0aCBkPSJNLTQyIC0yIEwtNDAgLTQ2IEwtMTQgLTI0eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNNDIgLTIgTDQwIC00NiBMMTQgLTI0eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNLTM3IC0xMiBMLTM2IC0zNiBMLTIyIC0yNHogTTM3IC0xMiBMMzYgLTM2IEwyMiAtMjR6IiBmaWxsPSIjZjJhNmJkIj48L3BhdGg+CiAgICAgICAgPGVsbGlwc2UgY3g9IjAiIGN5PSI4IiByeD0iNDAiIHJ5PSIzNCIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvZWxsaXBzZT4KICAgICAgICA8cGF0aCBkPSJNLTEyIC0yMCBxNCA4IDAgMTQgTTAgLTIyIHE0IDggMCAxNCBNMTIgLTIwIHE0IDggMCAxNCIgc3Ryb2tlPSIjOGE5MmE4IiBzdHJva2Utd2lkdGg9IjQiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICAgIDxlbGxpcHNlIGN4PSIwIiBjeT0iMjAiIHJ4PSIyMiIgcnk9IjE1IiBmaWxsPSIjZWVmMGY3Ij48L2VsbGlwc2U+CiAgICAgICAgPCEtLSBleWVzIC0tPgogICAgICAgIDxlbGxpcHNlIGN4PSItMTYiIGN5PSI2IiByeD0iOSIgcnk9IjEwIiBmaWxsPSIjZThmZjdhIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi42Ij48L2VsbGlwc2U+CiAgICAgICAgPGVsbGlwc2UgY3g9IjE2IiBjeT0iNiIgcng9IjkiIHJ5PSIxMCIgZmlsbD0iI2U4ZmY3YSIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjIuNiI+PC9lbGxpcHNlPgogICAgICAgIDxlbGxpcHNlIGN4PSItMTMiIGN5PSI2IiByeD0iMyIgcnk9IjgiIGZpbGw9IiMxYjEwMzAiPjwvZWxsaXBzZT48ZWxsaXBzZSBjeD0iMTkiIGN5PSI2IiByeD0iMyIgcnk9IjgiIGZpbGw9IiMxYjEwMzAiPjwvZWxsaXBzZT4KICAgICAgICA8IS0tIGJ1c2h5IHdoaXRlIGV5ZWJyb3dzIC0tPgogICAgICAgIDxwYXRoIGQ9Ik0tMzIgLTYgUS0yMiAtMjIgLTQgLTggUS0xNiAtMTIgLTMyIC02eiBNMzIgLTYgUTIyIC0yMiA0IC04IFExNiAtMTIgMzIgLTZ6IiBmaWxsPSIjZmZmIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi42IiBzdHJva2UtbGluZWpvaW49InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTS00IDE2IGg4IGwtNCA1eiIgZmlsbD0iI2ZmN2FhMiI+PC9wYXRoPgogICAgICAgIDwhLS0gbG9uZyB3aGl0ZSB3aGlza2VycyB0aGF0IEFSRSB0aGUgYmVhcmQgLS0+CiAgICAgICAgPGcgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiB0cmFuc2Zvcm09InRyYW5zbGF0ZSgwIDE4KSBzY2FsZSguODYgLjY2KSB0cmFuc2xhdGUoMCAtMTgpIj4KICAgICAgICAgIDxnIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSI3LjUiPjxwYXRoIGQ9Ik0tMjQgMTggQy01MiAzMCAtNDYgNjIgLTM0IDc4IEMtMzAgODQgLTI2IDg4IC0yOCA5NCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMTggMjAgQy00MCA0MCAtMzAgNzAgLTIwIDg0IEMtMTYgOTIgLTE4IDk4IC0xNCAxMDQiPjwvcGF0aD48cGF0aCBkPSJNMTggMjAgQzM4IDQwIDMwIDcwIDIyIDg0IEMxOCA5MiAyMiA5OCAxOCAxMDQiPjwvcGF0aD48cGF0aCBkPSJNMjQgMTggQzUyIDMwIDQ2IDYyIDM0IDc4IEMzMCA4NCAzNCA4OCAzMCA5NCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMjIgMTQgQy01MCAxMiAtNjAgMjIgLTY2IDQwIj48L3BhdGg+PHBhdGggZD0iTTIyIDE0IEM1MCAxMiA2MCAyMiA2NiA0MCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMjIgMTkgQy01MiAyNCAtNjIgMzggLTY2IDU2Ij48L3BhdGg+PHBhdGggZD0iTTIyIDE5IEM1MiAyNCA2MiAzOCA2NiA1NiI+PC9wYXRoPjwvZz4KICAgICAgICAgIDxnIHN0cm9rZT0iI2ZiZmNmZiIgc3Ryb2tlLXdpZHRoPSI0Ij48cGF0aCBkPSJNLTI0IDE4IEMtNTIgMzAgLTQ2IDYyIC0zNCA3OCBDLTMwIDg0IC0yNiA4OCAtMjggOTQiPjwvcGF0aD48cGF0aCBkPSJNLTE4IDIwIEMtNDAgNDAgLTMwIDcwIC0yMCA4NCBDLTE2IDkyIC0xOCA5OCAtMTQgMTA0Ij48L3BhdGg+PHBhdGggZD0iTTE4IDIwIEMzOCA0MCAzMCA3MCAyMiA4NCBDMTggOTIgMjIgOTggMTggMTA0Ij48L3BhdGg+PHBhdGggZD0iTTI0IDE4IEM1MiAzMCA0NiA2MiAzNCA3OCBDMzAgODQgMzQgODggMzAgOTQiPjwvcGF0aD48cGF0aCBkPSJNLTIyIDE0IEMtNTAgMTIgLTYwIDIyIC02NiA0MCI+PC9wYXRoPjxwYXRoIGQ9Ik0yMiAxNCBDNTAgMTIgNjAgMjIgNjYgNDAiPjwvcGF0aD48cGF0aCBkPSJNLTIyIDE5IEMtNTIgMjQgLTYyIDM4IC02NiA1NiI+PC9wYXRoPjxwYXRoIGQ9Ik0yMiAxOSBDNTIgMjQgNjIgMzggNjYgNTYiPjwvcGF0aD48L2c+CiAgICAgICAgICAgICAgICAgIDwvZz4KICAgICAgICA8cGF0aCBkPSJNLTEyIDI4IHE2IDYgMTIgMCBxNiA2IDEyIDAiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSIzIiBmaWxsPSJub25lIiBzdHJva2UtbGluZWNhcD0icm91bmQiPjwvcGF0aD4KICAgICAgICA8IS0tIHRhbGwgcmVkLWFuZC13aGl0ZSBzdHJpcGVkIGhhdCwgd2l0aCBhIGJyaW0gLS0+CiAgICAgICAgPGNsaXBQYXRoIGlkPSJoYXRib2R5Ij48cGF0aCBkPSJNLTMxIC0yMCBDLTM3IC01MCAtMzAgLTg4IC0yNSAtMTIwIEwyNSAtMTIwIEMzMSAtODggMzcgLTUwIDMxIC0yMHoiPjwvcGF0aD48L2NsaXBQYXRoPgogICAgICAgIDxnIGNsaXAtcGF0aD0idXJsKCNoYXRib2R5KSI+PHJlY3QgeD0iLTQ0IiB5PSItMTI0IiB3aWR0aD0iODgiIGhlaWdodD0iMTA2IiBmaWxsPSIjZmZmZGY2Ij48L3JlY3Q+CiAgICAgICAgICA8cmVjdCB4PSItNDQiIHk9Ii00MCIgd2lkdGg9Ijg4IiBoZWlnaHQ9IjE3IiBmaWxsPSIjZDYzYjNiIj48L3JlY3Q+PHJlY3QgeD0iLTQ0IiB5PSItNzQiIHdpZHRoPSI4OCIgaGVpZ2h0PSIxNyIgZmlsbD0iI2Q2M2IzYiI+PC9yZWN0PjxyZWN0IHg9Ii00NCIgeT0iLTEwOCIgd2lkdGg9Ijg4IiBoZWlnaHQ9IjE3IiBmaWxsPSIjZDYzYjNiIj48L3JlY3Q+PC9nPgogICAgICAgIDxwYXRoIGQ9Ik0tMzEgLTIwIEMtMzcgLTUwIC0zMCAtODggLTI1IC0xMjAgTDI1IC0xMjAgQzMxIC04OCAzNyAtNTAgMzEgLTIwIiBmaWxsPSJub25lIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iNCIgc3Ryb2tlLWxpbmVqb2luPSJyb3VuZCI+PC9wYXRoPgogICAgICAgIDxlbGxpcHNlIGN4PSIwIiBjeT0iLTEyMCIgcng9IjI1IiByeT0iNiIgZmlsbD0iI2IzMmQyZCIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvZWxsaXBzZT4KICAgICAgICA8ZWxsaXBzZSBjeD0iMCIgY3k9Ii0xNyIgcng9IjU1IiByeT0iMTAiIGZpbGw9IiNkNjNiM2IiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSI0Ij48L2VsbGlwc2U+CiAgICAgICAgPHBhdGggZD0iTS00MCAtMTUgUTAgLTggNDAgLTE1IiBzdHJva2U9IiM5YzI2MjYiIHN0cm9rZS13aWR0aD0iMyIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgIDwvZz4KICAgICAgPCEtLSBzdGFmZiB3aXRoIGEgZ2xvd2luZyBzdG9uZSAtLT4KICAgICAgPGc+CiAgICAgICAgPHBhdGggZD0iTTgwIDU2IFExMDQgMTAgMTMwIC0zNCBRMTQyIC01MiAxNTAgLTcwIiBzdHJva2U9IiMyYTE2MGEiIHN0cm9rZS13aWR0aD0iOSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTTgwIDU2IFExMDQgMTAgMTMwIC0zNCBRMTQyIC01MiAxNTAgLTcwIiBzdHJva2U9IiM4YTVhMmIiIHN0cm9rZS13aWR0aD0iNSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTTE0MiAtNTYgcS0xNCAtMTAgLTggLTI0IHE4IC0xNCAyMiAtOCBxOCA2IDIgMTQiIHN0cm9rZT0iIzJhMTYwYSIgc3Ryb2tlLXdpZHRoPSI3IiBmaWxsPSJub25lIiBzdHJva2UtbGluZWNhcD0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNMTQyIC01NiBxLTE0IC0xMCAtOCAtMjQgcTggLTE0IDIyIC04IHE4IDYgMiAxNCIgc3Ryb2tlPSIjOGE1YTJiIiBzdHJva2Utd2lkdGg9IjMuNCIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPGNpcmNsZSBjeD0iMTUwIiBjeT0iLTg4IiByPSIzNCIgZmlsbD0idXJsKCNnbG93KSI+PC9jaXJjbGU+CiAgICAgICAgPHBhdGggZD0iTTE1MCAtMTA2IGw3IDEyIC03IDE4IC03IC0xOHoiIGZpbGw9IiNmZmY2YzIiIHN0cm9rZT0iI2ZmZDU0YSIgc3Ryb2tlLXdpZHRoPSIyLjIiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8ZyBmaWxsPSIjZmZlMjdhIj48Y2lyY2xlIGN4PSIxODIiIGN5PSItMTAwIiByPSIzLjQiPjwvY2lyY2xlPjxjaXJjbGUgY3g9IjE5MCIgY3k9Ii03NiIgcj0iMi42Ij48L2NpcmNsZT48Y2lyY2xlIGN4PSIxNzQiIGN5PSItMTIyIiByPSIyLjQiPjwvY2lyY2xlPjxjaXJjbGUgY3g9IjExOCIgY3k9Ii0xMTAiIHI9IjIuNiI+PC9jaXJjbGU+PC9nPgogICAgICA8L2c+CiAgICA8L2c+PC9zdmc+Cg=="

// Sites is the row of links between the ConfigMagic sites, in the order every page keeps.
// The one the reader is on (host, path) is bold, and a link only away from its home page.
func Sites(lang, host, path string) string {
	www := "https://www.configmagic.com/en/"
	console := "Console"
	switch lang {
	case "fr":
		www = "https://www.configmagic.com/fr/"
	case "es":
		www, console = "https://www.configmagic.com/es/", "Consola"
	case "ru":
		console = "Консоль"
	case "ar":
		console = "وحدة التحكم"
	}
	host, _, _ = strings.Cut(host, ":")
	base, wwwAt := "https://configmagic.com", www
	if OnHub {
		// a Hub's links stay on that Hub, whatever its address
		base, wwwAt, host = "", "/www/", "configmagic.com"
		if strings.HasPrefix(path, "/www/") {
			host = "www.configmagic.com"
		}
	}
	home := path == "" || path == "/" || path == "/hub/"
	// on the hub the section is part of where we are
	if host == "configmagic.com" {
		if after, ok := strings.CutPrefix(path, "/hub/admin"); ok { // Hub Admin
			path = "/admin" + after
		}
		if sec, rest, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/"); sec == "admin" || sec == "console" {
			host, home = host+"/"+sec, rest == "" || rest == "permissions"
		}
	}
	var b strings.Builder
	for _, s := range [][3]string{
		{"www", wwwAt, "www.configmagic.com"},
		{"Hub", base + "/hub/", "configmagic.com"},
		{"Hub Admin", base + "/hub/admin/", "configmagic.com/admin"},
		{console, base + "/console/", "configmagic.com/console"},
		{"resdigita.com", "https://resdigita.com/", ""},
	} {
		link := `<a href="` + s[1] + `">` + s[0] + `</a>`
		switch {
		case s[2] == "" || s[2] != host:
			b.WriteString(link)
		case home:
			b.WriteString(`<b aria-current="page">` + s[0] + `</b>`)
		default:
			b.WriteString(`<b>` + link + `</b>`)
		}
	}
	return b.String()
}

// OnHub says the pages are served by a Hub: the links between the sites then stay on it.
var OnHub bool

// Version is the program's version, shown at the foot of every page; "" shows none.
var Version string

// LangFor is the language of a page for this request: the one just asked for (?lang=, which
// is then remembered), the remembered one, or else the browser's. The cookie is the one the
// Fossil skin keeps, so a choice made on one page holds on the others.
func LangFor(w http.ResponseWriter, r *http.Request) string {
	if l := r.URL.Query().Get("lang"); chosen[l] {
		http.SetCookie(w, &http.Cookie{Name: "lang", Value: l, Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
		return Lang(l)
	}
	if c, err := r.Cookie("lang"); err == nil && chosen[c.Value] {
		return Lang(c.Value)
	}
	return Lang(r.Header.Get("Accept-Language"))
}

// chosen are the languages some part of ConfigMagic can be read in.
var chosen = map[string]bool{"en": true, "fr": true, "es": true, "ru": true, "ar": true}

// Lang picks the page's language from the browser's Accept-Language header.
func Lang(accept string) string {
	accept = strings.ToLower(accept)
	for _, l := range []string{"fr", "ru", "es", "ar"} {
		if strings.HasPrefix(accept, l) {
			return l
		}
	}
	return "en"
}

// Page wraps body (already safe HTML) in a complete page. lang is "en", "fr", "ru" or "es"; the title,
// shown in the band at the top, is escaped.
func Page(host, path, lang, title, body string) string {
	dir := ""
	switch lang {
	case "fr", "ru", "es":
	case "ar":
		dir = ` dir="rtl"`
	default:
		lang = "en"
	}
	title = html.EscapeString(title)
	return `<!doctype html><html lang="` + lang + `"` + dir + `><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>` + title + `</title><link rel="icon" href="` + icon + `"><style>` + CSS + "\n" + Bar + `</style></head>
<body><div class="cm-bar"><a class="cm-brand" href="https://www.configmagic.com/"><img src="` + logo + `" alt="" width="38" height="30">ConfigMagic</a></div>
<header class="cm-head"><h1>` + title + `</h1></header><main>` + body + versionLine() + `</main><footer class="cm-bar cm-foot"><nav aria-label="ConfigMagic">` + Sites(lang, host, path) + `</nav></footer></body></html>`
}

func versionLine() string {
	if Version == "" {
		return ""
	}
	return `<p class="muted"><small>configmagic-hub ` + html.EscapeString(Version) + `</small></p>`
}
