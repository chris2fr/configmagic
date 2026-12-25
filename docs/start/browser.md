# In your browser

A button in Chrome's or Firefox's toolbar, from v0.3.3. **A first version**, not yet in the browsers' stores.

On a ConfigMagic project page it opens the project in the ConfigMagic app, or goes to its tickets, wiki, forum, files, history, branches, tags or chat, or to its console and administration pages. Elsewhere, type a project's name. In English, French, Russian and Arabic, following the browser's language. **Public projects** opens the server’s read-only list, without signing in (from v0.4.4).

## Chrome, Edge, Chromium

1. Download [`ConfigMagic-chrome.zip`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-chrome.zip) and unzip it into a folder you keep.
2. Open `chrome://extensions` and turn on **Developer mode**.
3. **Load unpacked**, and choose that folder.

## Firefox

1. Download [`ConfigMagic-firefox.zip`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-firefox.zip).
2. Open `about:debugging#/runtime/this-firefox`.
3. **Load Temporary Add-on…**, and choose the file.

Firefox removes it when it is closed.

**For good:** when a [release](https://github.com/chris2fr/configmagic/releases) has `ConfigMagic-firefox.xpi`, signed by Mozilla, download it, open Firefox's **Add-ons and themes** page, then the gear menu, **Install Add-on From File…**. It does not update by itself. A release without that file can only be loaded as above.

## What it can see

Only the address of the tab you are on, and only when you press the button. It keeps your server's addresses (to change in its **Settings**, for your own server) and sends nothing anywhere.
