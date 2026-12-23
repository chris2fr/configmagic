#!/usr/bin/env python3
"""Choisit les dépôts PUBLICS pour public.configmagic.com (nix/public.nix).

Public = dans le dépôt Fossil, l'utilisateur `nobody` a EXACTEMENT « gjhorz » (lecture seule) et `anonymous` n'a aucun droit
(définition convenue). Tout autre cas (privé, protégé, droits particuliers) n'est PAS publié.
Ce script ne fait que (1) copier les dépôts publics dans le dossier servi par la seconde instance Fossil (qui ne voit jamais les vrais dépôts) et (2) écrire la page d'accueil
statique avec, pour chaque dépôt, le lien de lecture ici et le lien vers la source (écriture, avec connexion).
Une copie de dépôt devenu privé disparaît au passage suivant (et Fossil, qui relit les droits de la copie, la sert encore jusque-là).
Environnement: PUBLIC_SRC (dossier des dépôts, lecture seule), PUBLIC_DEST (dossier servi), PUBLIC_WWW (page d'accueil), PUBLIC_ECRITURE (https://fossil.configmagic.com)."""
import html, os, re, sqlite3, sys, tempfile
from urllib.parse import quote

SRC, DEST, WWW = os.environ["PUBLIC_SRC"], os.environ["PUBLIC_DEST"], os.environ["PUBLIC_WWW"]
ECRITURE = os.environ.get("PUBLIC_ECRITURE", "").rstrip("/")
NOM = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]*$")
CSS = (":root{--bg:#f6f7f9;--fg:#1b1f24;--muted:#667085;--card:#fff;--line:#dde1e7;--accent:#5b3fd1;color-scheme:light dark;font:16px/1.45 system-ui,sans-serif}"
       "@media (prefers-color-scheme:dark){:root{--bg:#14161a;--fg:#e8eaed;--muted:#9aa3b2;--card:#1e2127;--line:#2f343c;--accent:#7357e4}}"
       "*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg)}main{max-width:72rem;margin:0 auto;padding:1rem}main>*{max-width:40rem}"
       "h1{font-size:1.25rem;margin:.5rem 0}a{color:#5b3fd1}@media (prefers-color-scheme:dark){a,a:visited{color:#b9aef7}}"
       ":focus-visible{outline:3px solid #f5b400;outline-offset:2px}.muted{color:var(--muted)}"
       "ul{list-style:none;padding:0;margin:1rem 0;display:flex;flex-direction:column;gap:8px}"
       "li{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 12px}li a+a{margin-left:.8rem}")

# Haut de page commun à tous les sites (barre violette et titre): le MÊME texte que `Bar` dans internal/pagestyle/pagestyle.go (un test le vérifie).
BARRE_CSS = ":root{--bar:#2e1f7a;--head:#4a32b0;--green:#2ea043}@media (prefers-color-scheme:dark){:root{--bar:#1d1350;--head:#2e1f7a}}.cm-bar,.cm-head{color:#fff;padding:.4rem max(1rem,calc(50% - 35rem));display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.2rem 1rem;line-height:1.4}.cm-bar{background:var(--bar);font-size:.9rem;padding-top:max(.4rem,env(safe-area-inset-top))}.cm-bar a,.cm-bar b,.cm-bar a:visited{color:#e0d9ff;text-decoration:none;font-weight:400}.cm-bar a:hover{color:#fff;text-decoration:underline}.cm-bar a.cm-brand,.cm-bar a.cm-brand:visited{display:flex;align-items:center;gap:.5rem;color:#fff;font-size:1.05rem;font-weight:700}.cm-brand img{display:block;width:38px;height:30px;filter:none}.cm-bar nav{display:flex;flex-wrap:wrap;margin:0 -.6rem;min-height:0;overflow:hidden}.cm-bar nav>*{padding:.3rem .6rem;margin-inline-start:-1px}.cm-bar nav a:focus-visible{outline-offset:-3px}.cm-bar nav>*+*{border-inline-start:1px solid #6a5bb5}.cm-bar nav b,.cm-bar nav b a,.cm-bar nav b a:visited{color:#fff;font-weight:700}.cm-head{background:var(--head);padding-top:.8rem;padding-bottom:.8rem}.cm-head,.cm-line{border-bottom:3px solid var(--green)}.cm-head h1{margin:0;font-size:1.4rem;font-weight:600;line-height:1.3;color:#fff}.cm-head button{background:transparent;color:#fff;border-color:#9d8fe6}.cm-head button.on{background:#fff;color:#2e1f7a;border-color:#fff}"
CSS += BARRE_CSS
LOGO = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9Ii0xOCAxNTQgMzQxIDI3MCIgcm9sZT0iaW1nIiBhcmlhLWxhYmVsbGVkYnk9InQiPjx0aXRsZSBpZD0idCI+VGhlIGNhdDwvdGl0bGU+PGRlZnM+CiAgICA8bGluZWFyR3JhZGllbnQgaWQ9InNreSIgeDE9IjAiIHkxPSIwIiB4Mj0iMCIgeTI9IjEiPgogICAgICA8c3RvcCBvZmZzZXQ9IjAiIHN0b3AtY29sb3I9IiM4ZmQzZmYiPjwvc3RvcD48c3RvcCBvZmZzZXQ9IjAuNyIgc3RvcC1jb2xvcj0iI2Q2ZjBmZiI+PC9zdG9wPjxzdG9wIG9mZnNldD0iMSIgc3RvcC1jb2xvcj0iI2ZmZjRjZiI+PC9zdG9wPgogICAgPC9saW5lYXJHcmFkaWVudD4KICAgIDxyYWRpYWxHcmFkaWVudCBpZD0iZ2xvdyIgY3g9IjAuNSIgY3k9IjAuNSIgcj0iMC41Ij4KICAgICAgPHN0b3Agb2Zmc2V0PSIwIiBzdG9wLWNvbG9yPSIjZmZmNmMyIiBzdG9wLW9wYWNpdHk9Ii45NSI+PC9zdG9wPjxzdG9wIG9mZnNldD0iMSIgc3RvcC1jb2xvcj0iI2ZmZDU0YSIgc3RvcC1vcGFjaXR5PSIwIj48L3N0b3A+CiAgICA8L3JhZGlhbEdyYWRpZW50PgogICAgPGNsaXBQYXRoIGlkPSJjYXJkIj48cmVjdCB3aWR0aD0iNTEyIiBoZWlnaHQ9IjUxMiIgcng9IjEwNCI+PC9yZWN0PjwvY2xpcFBhdGg+CiAgPC9kZWZzPjxnIHRyYW5zZm9ybT0idHJhbnNsYXRlKDEyMCAzMzApIj4KICAgICAgPCEtLSBmbG93aW5nIGdyZXkgY2xvYWsgLS0+CiAgICAgIDxwYXRoIGQ9Ik0tMzQgLTMwIFEtOTYgLTM2IC0xMjggLTQgUS0xMDAgMCAtMTEyIDI2IFEtNzggMTQgLTY0IDM0IFEtNDAgMjQgLTIyIDM2IFEtNiAtMiAtMzQgLTMweiIgZmlsbD0iIzZkNzU5MCIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgPCEtLSB0YWlsIC0tPgogICAgICA8cGF0aCBkPSJNLTcwIDIwIFEtMTEyIDEwIC0xMDQgLTM4IFEtMTAwIC02MiAtNzYgLTY0IiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMTYiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICA8cGF0aCBkPSJNLTcwIDIwIFEtMTEyIDEwIC0xMDQgLTM4IFEtMTAwIC02MiAtNzYgLTY0IiBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iMTAiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICA8cGF0aCBkPSJNLTcwIC03NiBsNCAxMiAxMiA0IC0xMiA0IC00IDEyIC00IC0xMiAtMTIgLTQgMTIgLTR6IiBmaWxsPSIjZmZlMjdhIj48L3BhdGg+CiAgICAgIDwhLS0gYmFjayBsZWdzIC0tPgogICAgICA8ZyBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMTUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIgZmlsbD0ibm9uZSI+PHBhdGggZD0iTS00NCAyOCBsLTM0IDMwIj48L3BhdGg+PHBhdGggZD0iTS0yMCAzNCBsLTIwIDM2Ij48L3BhdGg+PC9nPgogICAgICA8ZyBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iOSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBmaWxsPSJub25lIj48cGF0aCBkPSJNLTQ0IDI4IGwtMzQgMzAiPjwvcGF0aD48cGF0aCBkPSJNLTIwIDM0IGwtMjAgMzYiPjwvcGF0aD48L2c+CiAgICAgIDwhLS0gYm9keSAtLT4KICAgICAgPHBhdGggZD0iTS03NiA4IFEtNzAgLTM0IC0xMCAtMzQgUTUwIC0zNiA2MiA0IFE2NiA0MCAyMCA0NiBRLTQwIDU0IC03NiA4eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvcGF0aD4KICAgICAgPHBhdGggZD0iTS0zMCAtMzAgcTYgMTAgMCAyMiBNLTggLTM0IHE2IDEwIDAgMjIgTTE0IC0zNCBxNiAxMCAwIDIyIiBzdHJva2U9IiM4YTkyYTgiIHN0cm9rZS13aWR0aD0iNSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgIDxwYXRoIGQ9Ik0tOCAzMCBRMzAgMzggNTYgMTQgUTUwIDQ0IDE0IDQ2IFEtMTQgNDYgLTggMzB6IiBmaWxsPSIjZWVmMGY3Ij48L3BhdGg+CiAgICAgIDwhLS0gZnJvbnQgbGVncyAtLT4KICAgICAgPGcgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjE2IiBzdHJva2UtbGluZWNhcD0icm91bmQiIGZpbGw9Im5vbmUiPjxwYXRoIGQ9Ik00MCAyOCBsMzQgMjIiPjwvcGF0aD48cGF0aCBkPSJNMjYgMzQgbDE0IDQwIj48L3BhdGg+PC9nPgogICAgICA8ZyBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iOSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBmaWxsPSJub25lIj48cGF0aCBkPSJNNDAgMjggbDM0IDIyIj48L3BhdGg+PHBhdGggZD0iTTI2IDM0IGwxNCA0MCI+PC9wYXRoPjwvZz4KICAgICAgPGNpcmNsZSBjeD0iNzYiIGN5PSI1MiIgcj0iOCIgZmlsbD0iI2VlZjBmNyIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjMiPjwvY2lyY2xlPgogICAgICA8Y2lyY2xlIGN4PSI0MCIgY3k9Ijc2IiByPSI4IiBmaWxsPSIjZWVmMGY3IiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMyI+PC9jaXJjbGU+CiAgICAgIDxnIHRyYW5zZm9ybT0idHJhbnNsYXRlKDQ4IC00NCkiPgogICAgICAgIDwhLS0gZWFycyAtLT4KICAgICAgICA8cGF0aCBkPSJNLTQyIC0yIEwtNDAgLTQ2IEwtMTQgLTI0eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNNDIgLTIgTDQwIC00NiBMMTQgLTI0eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNLTM3IC0xMiBMLTM2IC0zNiBMLTIyIC0yNHogTTM3IC0xMiBMMzYgLTM2IEwyMiAtMjR6IiBmaWxsPSIjZjJhNmJkIj48L3BhdGg+CiAgICAgICAgPGVsbGlwc2UgY3g9IjAiIGN5PSI4IiByeD0iNDAiIHJ5PSIzNCIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvZWxsaXBzZT4KICAgICAgICA8cGF0aCBkPSJNLTEyIC0yMCBxNCA4IDAgMTQgTTAgLTIyIHE0IDggMCAxNCBNMTIgLTIwIHE0IDggMCAxNCIgc3Ryb2tlPSIjOGE5MmE4IiBzdHJva2Utd2lkdGg9IjQiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICAgIDxlbGxpcHNlIGN4PSIwIiBjeT0iMjAiIHJ4PSIyMiIgcnk9IjE1IiBmaWxsPSIjZWVmMGY3Ij48L2VsbGlwc2U+CiAgICAgICAgPCEtLSBleWVzIC0tPgogICAgICAgIDxlbGxpcHNlIGN4PSItMTYiIGN5PSI2IiByeD0iOSIgcnk9IjEwIiBmaWxsPSIjZThmZjdhIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi42Ij48L2VsbGlwc2U+CiAgICAgICAgPGVsbGlwc2UgY3g9IjE2IiBjeT0iNiIgcng9IjkiIHJ5PSIxMCIgZmlsbD0iI2U4ZmY3YSIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjIuNiI+PC9lbGxpcHNlPgogICAgICAgIDxlbGxpcHNlIGN4PSItMTMiIGN5PSI2IiByeD0iMyIgcnk9IjgiIGZpbGw9IiMxYjEwMzAiPjwvZWxsaXBzZT48ZWxsaXBzZSBjeD0iMTkiIGN5PSI2IiByeD0iMyIgcnk9IjgiIGZpbGw9IiMxYjEwMzAiPjwvZWxsaXBzZT4KICAgICAgICA8IS0tIGJ1c2h5IHdoaXRlIGV5ZWJyb3dzIC0tPgogICAgICAgIDxwYXRoIGQ9Ik0tMzIgLTYgUS0yMiAtMjIgLTQgLTggUS0xNiAtMTIgLTMyIC02eiBNMzIgLTYgUTIyIC0yMiA0IC04IFExNiAtMTIgMzIgLTZ6IiBmaWxsPSIjZmZmIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi42IiBzdHJva2UtbGluZWpvaW49InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTS00IDE2IGg4IGwtNCA1eiIgZmlsbD0iI2ZmN2FhMiI+PC9wYXRoPgogICAgICAgIDwhLS0gbG9uZyB3aGl0ZSB3aGlza2VycyB0aGF0IEFSRSB0aGUgYmVhcmQgLS0+CiAgICAgICAgPGcgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiB0cmFuc2Zvcm09InRyYW5zbGF0ZSgwIDE4KSBzY2FsZSguODYgLjY2KSB0cmFuc2xhdGUoMCAtMTgpIj4KICAgICAgICAgIDxnIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSI3LjUiPjxwYXRoIGQ9Ik0tMjQgMTggQy01MiAzMCAtNDYgNjIgLTM0IDc4IEMtMzAgODQgLTI2IDg4IC0yOCA5NCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMTggMjAgQy00MCA0MCAtMzAgNzAgLTIwIDg0IEMtMTYgOTIgLTE4IDk4IC0xNCAxMDQiPjwvcGF0aD48cGF0aCBkPSJNMTggMjAgQzM4IDQwIDMwIDcwIDIyIDg0IEMxOCA5MiAyMiA5OCAxOCAxMDQiPjwvcGF0aD48cGF0aCBkPSJNMjQgMTggQzUyIDMwIDQ2IDYyIDM0IDc4IEMzMCA4NCAzNCA4OCAzMCA5NCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMjIgMTQgQy01MCAxMiAtNjAgMjIgLTY2IDQwIj48L3BhdGg+PHBhdGggZD0iTTIyIDE0IEM1MCAxMiA2MCAyMiA2NiA0MCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMjIgMTkgQy01MiAyNCAtNjIgMzggLTY2IDU2Ij48L3BhdGg+PHBhdGggZD0iTTIyIDE5IEM1MiAyNCA2MiAzOCA2NiA1NiI+PC9wYXRoPjwvZz4KICAgICAgICAgIDxnIHN0cm9rZT0iI2ZiZmNmZiIgc3Ryb2tlLXdpZHRoPSI0Ij48cGF0aCBkPSJNLTI0IDE4IEMtNTIgMzAgLTQ2IDYyIC0zNCA3OCBDLTMwIDg0IC0yNiA4OCAtMjggOTQiPjwvcGF0aD48cGF0aCBkPSJNLTE4IDIwIEMtNDAgNDAgLTMwIDcwIC0yMCA4NCBDLTE2IDkyIC0xOCA5OCAtMTQgMTA0Ij48L3BhdGg+PHBhdGggZD0iTTE4IDIwIEMzOCA0MCAzMCA3MCAyMiA4NCBDMTggOTIgMjIgOTggMTggMTA0Ij48L3BhdGg+PHBhdGggZD0iTTI0IDE4IEM1MiAzMCA0NiA2MiAzNCA3OCBDMzAgODQgMzQgODggMzAgOTQiPjwvcGF0aD48cGF0aCBkPSJNLTIyIDE0IEMtNTAgMTIgLTYwIDIyIC02NiA0MCI+PC9wYXRoPjxwYXRoIGQ9Ik0yMiAxNCBDNTAgMTIgNjAgMjIgNjYgNDAiPjwvcGF0aD48cGF0aCBkPSJNLTIyIDE5IEMtNTIgMjQgLTYyIDM4IC02NiA1NiI+PC9wYXRoPjxwYXRoIGQ9Ik0yMiAxOSBDNTIgMjQgNjIgMzggNjYgNTYiPjwvcGF0aD48L2c+CiAgICAgICAgICAgICAgICAgIDwvZz4KICAgICAgICA8cGF0aCBkPSJNLTEyIDI4IHE2IDYgMTIgMCBxNiA2IDEyIDAiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSIzIiBmaWxsPSJub25lIiBzdHJva2UtbGluZWNhcD0icm91bmQiPjwvcGF0aD4KICAgICAgICA8IS0tIHRhbGwgcmVkLWFuZC13aGl0ZSBzdHJpcGVkIGhhdCwgd2l0aCBhIGJyaW0gLS0+CiAgICAgICAgPGNsaXBQYXRoIGlkPSJoYXRib2R5Ij48cGF0aCBkPSJNLTMxIC0yMCBDLTM3IC01MCAtMzAgLTg4IC0yNSAtMTIwIEwyNSAtMTIwIEMzMSAtODggMzcgLTUwIDMxIC0yMHoiPjwvcGF0aD48L2NsaXBQYXRoPgogICAgICAgIDxnIGNsaXAtcGF0aD0idXJsKCNoYXRib2R5KSI+PHJlY3QgeD0iLTQ0IiB5PSItMTI0IiB3aWR0aD0iODgiIGhlaWdodD0iMTA2IiBmaWxsPSIjZmZmZGY2Ij48L3JlY3Q+CiAgICAgICAgICA8cmVjdCB4PSItNDQiIHk9Ii00MCIgd2lkdGg9Ijg4IiBoZWlnaHQ9IjE3IiBmaWxsPSIjZDYzYjNiIj48L3JlY3Q+PHJlY3QgeD0iLTQ0IiB5PSItNzQiIHdpZHRoPSI4OCIgaGVpZ2h0PSIxNyIgZmlsbD0iI2Q2M2IzYiI+PC9yZWN0PjxyZWN0IHg9Ii00NCIgeT0iLTEwOCIgd2lkdGg9Ijg4IiBoZWlnaHQ9IjE3IiBmaWxsPSIjZDYzYjNiIj48L3JlY3Q+PC9nPgogICAgICAgIDxwYXRoIGQ9Ik0tMzEgLTIwIEMtMzcgLTUwIC0zMCAtODggLTI1IC0xMjAgTDI1IC0xMjAgQzMxIC04OCAzNyAtNTAgMzEgLTIwIiBmaWxsPSJub25lIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iNCIgc3Ryb2tlLWxpbmVqb2luPSJyb3VuZCI+PC9wYXRoPgogICAgICAgIDxlbGxpcHNlIGN4PSIwIiBjeT0iLTEyMCIgcng9IjI1IiByeT0iNiIgZmlsbD0iI2IzMmQyZCIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvZWxsaXBzZT4KICAgICAgICA8ZWxsaXBzZSBjeD0iMCIgY3k9Ii0xNyIgcng9IjU1IiByeT0iMTAiIGZpbGw9IiNkNjNiM2IiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSI0Ij48L2VsbGlwc2U+CiAgICAgICAgPHBhdGggZD0iTS00MCAtMTUgUTAgLTggNDAgLTE1IiBzdHJva2U9IiM5YzI2MjYiIHN0cm9rZS13aWR0aD0iMyIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgIDwvZz4KICAgICAgPCEtLSBzdGFmZiB3aXRoIGEgZ2xvd2luZyBzdG9uZSAtLT4KICAgICAgPGc+CiAgICAgICAgPHBhdGggZD0iTTgwIDU2IFExMDQgMTAgMTMwIC0zNCBRMTQyIC01MiAxNTAgLTcwIiBzdHJva2U9IiMyYTE2MGEiIHN0cm9rZS13aWR0aD0iOSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTTgwIDU2IFExMDQgMTAgMTMwIC0zNCBRMTQyIC01MiAxNTAgLTcwIiBzdHJva2U9IiM4YTVhMmIiIHN0cm9rZS13aWR0aD0iNSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTTE0MiAtNTYgcS0xNCAtMTAgLTggLTI0IHE4IC0xNCAyMiAtOCBxOCA2IDIgMTQiIHN0cm9rZT0iIzJhMTYwYSIgc3Ryb2tlLXdpZHRoPSI3IiBmaWxsPSJub25lIiBzdHJva2UtbGluZWNhcD0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNMTQyIC01NiBxLTE0IC0xMCAtOCAtMjQgcTggLTE0IDIyIC04IHE4IDYgMiAxNCIgc3Ryb2tlPSIjOGE1YTJiIiBzdHJva2Utd2lkdGg9IjMuNCIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPGNpcmNsZSBjeD0iMTUwIiBjeT0iLTg4IiByPSIzNCIgZmlsbD0idXJsKCNnbG93KSI+PC9jaXJjbGU+CiAgICAgICAgPHBhdGggZD0iTTE1MCAtMTA2IGw3IDEyIC03IDE4IC03IC0xOHoiIGZpbGw9IiNmZmY2YzIiIHN0cm9rZT0iI2ZmZDU0YSIgc3Ryb2tlLXdpZHRoPSIyLjIiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8ZyBmaWxsPSIjZmZlMjdhIj48Y2lyY2xlIGN4PSIxODIiIGN5PSItMTAwIiByPSIzLjQiPjwvY2lyY2xlPjxjaXJjbGUgY3g9IjE5MCIgY3k9Ii03NiIgcj0iMi42Ij48L2NpcmNsZT48Y2lyY2xlIGN4PSIxNzQiIGN5PSItMTIyIiByPSIyLjQiPjwvY2lyY2xlPjxjaXJjbGUgY3g9IjExOCIgY3k9Ii0xMTAiIHI9IjIuNiI+PC9jaXJjbGU+PC9nPgogICAgICA8L2c+CiAgICA8L2c+PC9zdmc+Cg=="

# Barre de liens commune à tous les sites de la famille (même ordre partout): le site courant est en gras, avec un lien seulement hors de son accueil.
def barre(lang, ici="", accueil=False):
    l = "en" if lang == "en" else "fr"
    liens = (("www", f"https://www.configmagic.com/{l}/"), ("Public", "https://public.configmagic.com/"), ("Fossil", "https://fossil.configmagic.com/"),
             ("Application" if l == "fr" else "App", f"https://www.configmagic.com/{l}/download/"),
             ("Accès" if l == "fr" else "Access", "https://acces.configmagic.com/"), ("Admin", "https://admin.configmagic.com/"), ("Console", "https://console.configmagic.com/"), ("resdigita.org", "https://resdigita.org/"))
    items = []
    for nom, url in liens:
        a = f'<a href="{html.escape(url)}">{html.escape(nom)}</a>'
        if nom == ici or (ici == "Accès" and nom == "Access"):
            a = f"<b>{html.escape(nom)}</b>" if accueil else f"<b>{a}</b>"
        items.append(a)
    return (f'<div class="cm-bar"><a class="cm-brand" href="https://www.configmagic.com/"><img src="{LOGO}" alt="" width="38" height="30">ConfigMagic</a>'
            f'<nav aria-label="ConfigMagic">{"".join(items)}</nav></div>')


def est_public(chemin):
    try:
        con = sqlite3.connect("file:" + quote(chemin) + "?mode=ro&immutable=1", uri=True, timeout=1)
        try:
            caps = dict(con.execute("SELECT login, cap FROM user WHERE login IN ('nobody','anonymous')").fetchall())
        finally:
            con.close()
    except (sqlite3.Error, OSError):
        return False
    return (caps.get("nobody") or "") == "gjhorz" and not (caps.get("anonymous") or "")


def depots_publics():
    out = []

    def parcours(dossier, prefixe, niveau):
        try:
            entrees = sorted(os.scandir(dossier), key=lambda e: e.name)
        except OSError:
            return
        for e in entrees:
            nom = e.name[:-len(".fossil")] if e.name.endswith(".fossil") else e.name
            if e.is_symlink() or not NOM.match(nom):
                continue
            if e.is_file(follow_symlinks=False) and e.name.endswith(".fossil"):
                if est_public(e.path):
                    out.append(prefixe + nom)
            elif e.is_dir(follow_symlinks=False) and niveau < 2:
                parcours(e.path, prefixe + e.name + "/", niveau + 1)

    parcours(SRC, "", 0)
    return out[:2000]


def copier(source, cible):
    """Copie COHÉRENTE (API de sauvegarde de SQLite, sous le verrou de lecture normal) du dépôt vers `cible`, écrite à côté puis renommée."""
    tmp = cible + ".tmp"
    for suffixe in ("", "-journal", "-wal", "-shm"):
        if os.path.lexists(tmp + suffixe):
            os.unlink(tmp + suffixe)
    src = sqlite3.connect("file:" + quote(source) + "?mode=ro", uri=True, timeout=10)
    try:
        dst = sqlite3.connect(tmp)
        try:
            src.backup(dst)
            # la copie publique n'a aucun compte utilisable: ni droits, ni mot de passe valide, ni coordonnées (nobody garde ses droits de lecture)
            dst.execute("UPDATE user SET cap='', pw='*', info='' WHERE login NOT IN ('nobody')")
            dst.commit()
        finally:
            dst.close()
    finally:
        src.close()
    os.chmod(tmp, 0o640)
    st = os.stat(source)
    os.utime(tmp, ns=(st.st_atime_ns, st.st_mtime_ns))
    os.replace(tmp, cible)


def synchroniser(noms):
    """L'instance publique ne voit PAS les vrais dépôts: elle sert des COPIES des seuls dépôts publics (instantanés refaits quand la source change).
    (Les liens symboliques ne marchent pas avec `fossil server <dossier>` — 404 essayé avec Fossil 2.28 —, et un lien dur fait lire un fichier SQLite
    par deux chemins, donc sans voir le journal de l'autre: copies plutôt.) Retard maximum: l'intervalle du minuteur."""
    src, dest = os.path.realpath(SRC), os.path.realpath(DEST)
    if dest == src or dest.startswith(src + os.sep) or src.startswith(dest + os.sep):
        sys.exit("PUBLIC_DEST ne doit être ni dans PUBLIC_SRC ni le contenir")
    os.makedirs(DEST, exist_ok=True)
    voulus = {n + ".fossil": os.path.join(SRC, n + ".fossil") for n in noms}
    for racine, dossiers, fichiers in os.walk(DEST):
        for f in fichiers:
            rel = os.path.relpath(os.path.join(racine, f), DEST)
            if rel not in voulus and (f.endswith(".fossil") or f.endswith(".tmp")):
                os.unlink(os.path.join(racine, f))
    for rel, source in voulus.items():
        p = os.path.join(DEST, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        try:
            if os.stat(p).st_mtime_ns == os.stat(source).st_mtime_ns:
                continue
        except OSError:
            pass
        try:
            copier(source, p)
        except (sqlite3.Error, OSError) as e:
            print(f"copie de {rel} impossible: {e}", file=sys.stderr)
    for racine, dossiers, fichiers in os.walk(DEST, topdown=False):  # dossiers vides
        if racine != DEST and not os.listdir(racine):
            os.rmdir(racine)


# the version this page belongs to (the same number as internal/release/version.go)
VERSION = "0.3.2"


def page(noms):
    li = ""
    for n in noms:
        q = quote(n)
        src = f' <a href="{html.escape(ECRITURE)}/{q}/">Source (écrire)</a>' if ECRITURE else ""
        li += f'<li><strong>{html.escape(n)}</strong><br><a href="/{q}/">Lire</a>{src}</li>'
    if not li:
        li = '<li class="muted">Aucun dépôt public pour le moment.</li>'
    return (f'<!doctype html><html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">'
            f'<title>Dépôts publics</title><style>{CSS}</style></head><body>{barre("fr", "Public", True)}<header class="cm-head"><h1>Dépôts publics</h1></header><main>'
            f'<p class="muted">Lecture seule, sans connexion. Pour modifier un dépôt, utilisez le lien « Source » (connexion requise).</p>'
            f'<ul>{li}</ul><p class="muted"><small>ConfigMagic {VERSION}</small></p></main></body></html>')


def main():
    noms = depots_publics()
    synchroniser(noms)
    os.makedirs(WWW, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=WWW, prefix=".index-")
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        f.write(page(noms))
    os.chmod(tmp, 0o644)
    os.replace(tmp, os.path.join(WWW, "index.html"))
    print(f"{len(noms)} dépôt(s) public(s)")


if __name__ == "__main__":
    sys.exit(main())
