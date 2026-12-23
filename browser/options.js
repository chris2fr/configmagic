'use strict';
(async () => {
  words();
  const s = await settings(), names = Object.keys(ConfigMagic.DEFAULTS);
  for (const n of names) document.getElementById(n).value = s[n];
  document.getElementById('form').onsubmit = async e => {
    e.preventDefault();
    const out = {}, said = document.getElementById('said');
    for (const n of names) {
      const typed = document.getElementById(n).value.trim();
      out[n] = typed && ConfigMagic.base(typed); // empty: this server has no such site
      if (typed && !out[n]) { said.textContent = t('badAddress') + ' ' + typed; return; }
    }
    await api.storage.local.set(out);
    for (const n of names) document.getElementById(n).value = out[n];
    said.textContent = t('saved');
  };
})();
