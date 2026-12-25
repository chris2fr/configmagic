'use strict';
(async () => {
  words();
  const $ = id => document.getElementById(id);
  const s = await settings();
  const [tab] = await api.tabs.query({ active: true, currentWindow: true });
  const go = async url => { await api.tabs.create({ url }); window.close(); };

  const show = name => {
    $('project').hidden = false;
    $('none').hidden = true;
    $('name').textContent = name;
    // the tab hands the link to the app and stays where it is
    $('app').onclick = async () => { await api.tabs.update(tab.id, { url: ConfigMagic.appLink(name, s) }); window.close(); };
    $('app').hidden = !ConfigMagic.appLink(name, s);
    $('pages').replaceChildren(...ConfigMagic.PAGES.map(([key, path]) => {
      const b = document.createElement('button');
      b.type = 'button';
      b.dataset.page = key;
      b.textContent = t(key);
      b.disabled = !ConfigMagic.page(name, path, s);
      b.onclick = () => go(ConfigMagic.page(name, path, s));
      return b;
    }));
    for (const which of ['console', 'admin']) {
      const url = ConfigMagic.site(name, which, s);
      $(which).hidden = !url;
      $(which).onclick = () => go(url);
    }
  };

  const current = ConfigMagic.project((tab && tab.url) || '', s);
  if (current) show(current); else $('none').hidden = false;
  $('other').placeholder = t('projectName');
  $('open').onsubmit = e => {
    e.preventDefault();
    const name = $('other').value.trim();
    if (ConfigMagic.validName(name)) show(name); else $('other').select();
  };
  $('server').hidden = !ConfigMagic.base(s.fossil);
  $('server').onclick = () => go(ConfigMagic.base(s.fossil));
  $('public').hidden = !ConfigMagic.publicList(s);
  $('public').onclick = () => go(ConfigMagic.publicList(s));
  $('options').onclick = () => api.runtime.openOptionsPage();
})();
