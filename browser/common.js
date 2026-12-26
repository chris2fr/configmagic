// What the popup and the options page share: the browser's API and the words.
'use strict';
const api = globalThis.browser || globalThis.chrome;
const t = key => api.i18n.getMessage(key) || key;
function words() {
  const lang = api.i18n.getUILanguage();
  document.documentElement.lang = lang;
  document.documentElement.dir = lang.startsWith('ar') ? 'rtl' : 'ltr';
  for (const e of document.querySelectorAll('[data-i]')) e.textContent = t(e.dataset.i);
}
const settings = async () => {
  const s = Object.assign({}, ConfigMagic.DEFAULTS, await api.storage.local.get(Object.keys(ConfigMagic.DEFAULTS)));
  for (const n in s) s[n] = ConfigMagic.today(n, s[n]);
  return s;
};
