# ConfigMagic for Chrome and Firefox

A button in the browser's toolbar. On a ConfigMagic project page it opens the project in the
ConfigMagic app, or goes to its tickets, wiki, forum, files, history, branches, tags, downloads, chat,
console or administration page. Elsewhere, type a project's name. English, French, Spanish, Russian, Arabic.

It can read only the address of the tab you are on, and only when you press the button
(`activeTab`). It keeps your server addresses (`storage`). It sends nothing anywhere.

## Try it

Chrome, Edge, Chromium: unzip `ConfigMagic-chrome.zip`, open `chrome://extensions`, turn on
**Developer mode**, **Load unpacked**, choose the folder.

Firefox: open `about:debugging#/runtime/this-firefox`, **Load Temporary Add-on…**, choose
`ConfigMagic-firefox.zip`. It stays until Firefox is closed: a lasting installation needs the
package signed by Mozilla: `ConfigMagic-firefox.xpi` in releases made with signing set up (RELEASE.md).

## Develop

    node --test browser/test/*.test.js
    scripts/build-browser-ext.sh dist 1.2.3
