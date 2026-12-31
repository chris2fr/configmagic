// The desktop interface served by the hub at /p/: the projects on the server, and nothing of
// "this computer". Loaded before the page's own script, it answers the page's requests from the
// hub's API; what only a computer can do is not offered.
'use strict';
(() => {
  document.documentElement.classList.add('hubapp');
  // a project's views have addresses: /p/<project>/wiki, and /hub/wiki for the Hub's own
  // project, which is shown under the Hub's menu
  const VIEWS = ['wiki', 'tickets', 'forum', 'chat', 'uv', 'files', 'history', 'branches', 'tags'];
  const own = (location.pathname.match(new RegExp('^/hub/(' + VIEWS.join('|') + ')/?$')) || [])[1];
  const encoded = name => name.split('/').map(encodeURIComponent).join('/');
  let shownProject = '';
  if (own) document.documentElement.classList.add('hubown');
  // the Hub's chat in the window another of its pages opens: the chat alone
  if (/[?&]modal=1(&|$)/.test(location.search)) document.documentElement.classList.add('hubmodal');
  // the language is shared with the hub's other pages, in the cookie the Fossil skin keeps
  const asked = (location.search.match(/[?&]lang=(en|fr|es|ru|ar)(&|$)/) || [])[1] || (document.cookie.match(/(?:^|; )lang=(en|fr|es|ru|ar)(;|$)/) || [])[1];
  if (asked) localStorage.setItem('cm_lang', asked);
  addEventListener('beforeunload', () => {
    const l = localStorage.getItem('cm_lang');
    if (l) document.cookie = 'lang=' + l + ';path=/;max-age=31536000;samesite=lax';
  });
  const style = document.createElement('style');
  style.textContent = '.hubapp #si-other { display: none !important; } .hubapp :is(#menubar, #tab-changes, #panel-changes, #hubtabs [data-vis="local"], #paneacts [data-act]:not([data-act="hubnew"]):not(#refresh), #hubchange, #prefs, #managegone, [data-add="local"], [data-add="open"], [data-add="import"], #me-local, h2:has(+ #me-local), #clonelocal, #usefile, #sitelinks, #about-update) { display: none !important; }'
    // an application, not a page of the website: its own title bar, and no row of site links
    + ' .hubapp #topbar, .hubapp #apptools { background: var(--card); } .hubapp #topbar:not(:empty) { position: sticky; top: 0; z-index: 5; margin: 0; padding: 8px 0; box-shadow: 0 0 0 100vmax var(--card), 0 1px 0 100vmax var(--line); clip-path: inset(0 -100vmax -1px -100vmax); } .hubapp #topbar:has(details[open]) { clip-path: none; box-shadow: 0 1px 0 var(--line); }';
  // the Hub's own pages: its menu, a green line under it, and no other project in sight
  // the Hub's views sit in the frame of the Hub's other pages: its bar, title and menu, in the
  // same column; what the menu and the title already say is not said again
  style.textContent += ' .hubown body { display: block; min-height: 0; } .hubown #cm-hubbar, .hubown main { box-sizing: border-box; max-width: 72rem; width: 100%; margin: 0 auto; }'
    + ' .hubown #cm-hubbar { padding: 16px 16px 0; } .hubown #cm-hubbar nav.hub-menu { margin: 0; } .hubown main { padding: 16px; }'
    + ' .hubown :is(#side, #sidebar, aside, #backapp, #tab-settings, #apptools, .aside, #topbar, #view > .tabs, #panel-server > .row:first-child, #basenav, #baseopen, #wherenote, #statusbar) { display: none !important; }';
  style.textContent += ' .hubown footer.cm-foot { margin-top: 1.5rem; } .hubmodal :is(.cm-bar, .cm-head, #cm-hubbar, footer, .hub-chat) { display: none !important; } .hubmodal main { padding: 8px !important; }';
  document.head.append(style);
  fetch('/admin/api/whoami').then(r => { if (r.status === 401) document.documentElement.classList.add('cm-visitor'); }, () => {});

  // it can be installed, and then opens in a window of its own
  const manifest = document.createElement('link');
  manifest.rel = 'manifest'; manifest.href = '/p/manifest.webmanifest'; manifest.crossOrigin = 'use-credentials';
  const theme = document.createElement('meta');
  theme.name = 'theme-color'; theme.content = '#2e1f7a';
  document.head.append(manifest, theme);

  const api = async (path, params, body) => {
    const q = new URLSearchParams(params || {}).toString();
    const r = await fetch('/admin/api/' + path + (q ? '?' + q : ''), body ? { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Requested-With': 'configmagic' }, body: JSON.stringify(body) } : {});
    const j = await r.json().catch(() => ({ error: r.statusText }));
    return { status: r.status, data: j };
  };
  const must = async (...a) => {
    const { status, data } = await api(...a);
    if (status !== 200) throw new Error(data.error || 'the server refused the request');
    return data;
  };
  let who, projects = [], named_ = null; // named_: a visitor's project that the list does not name
  // without a sign-in, public projects are read all the same: there is then nobody to name
  const whoami = () => who || (who = api('whoami').then(({ status, data }) => {
    if (status === 401) return { email: '', global: false, projects: [] };
    if (status !== 200) throw new Error(data.error || 'the server refused the request');
    // the project's gear leads to its console, for those who may write there
    window.hubConsole = name => (data.consoles || {})[name];
    window.hubConsoleBeta = !!data.console_beta;
    return data;
  }).catch(e => { who = null; throw e; }));
  const list = async () => {
    const signed = !!(await whoami()).email;
    projects = (signed ? await must('projects') : await (await fetch('/api/public')).json()).projects.map(p => ({ name: p.name, path: p.name, color: p.color || '', logo: p.logo || '', title: p.title || '', description: p.description || '', url: p.clone_url || location.origin + '/f/' + p.name, visibility: p.visibility, mine: p.mine }));
    if (named_ && !projects.some(p => p.path === named_.path)) projects.push(named_);
    if (own && !projects.some(p => p.name === 'hub')) projects.push({ name: 'hub', path: 'hub', description: '', url: location.origin + '/f/hub', visibility: 'group' });
    return { server: location.origin + '/f/', sign_in: false, projects, ask: [] };
  };
  const RECENT = 'cm_app_recent';
  const recent = name => {
    let l = [];
    try { l = JSON.parse(localStorage.getItem(RECENT)) || []; } catch (e) {}
    if (name) { l = [name, ...l.filter(x => x !== name)].slice(0, 6); localStorage.setItem(RECENT, JSON.stringify(l)); }
    return l.map(n => ({ name: n, server: n }));
  };
  const forget = (name, all) => {
    let l = [];
    try { l = JSON.parse(localStorage.getItem(RECENT)) || []; } catch (e) {}
    localStorage.setItem(RECENT, JSON.stringify(all ? [] : l.filter(x => x !== name)));
    return recent();
  };
  const open = url => { window.open(url, '_blank', 'noopener'); return {}; };

  // the address follows the view, so that it can be kept and passed on
  window.hubShown = view => {
    const known = VIEWS.includes(view);
    if (own) { if (known && location.pathname !== '/hub/' + view) history.replaceState(null, '', '/hub/' + view); return; }
    if (!shownProject) return;
    const at = '/p/' + encoded(shownProject) + (known ? '/' + view : '');
    if (location.pathname !== at) history.replaceState(null, '', at);
  };

  // in a browser there is one list of projects, the Hub's: the way back goes there
  addEventListener('click', e => {
    if (!own && e.target.closest && e.target.closest('#backapp, #gohome')) { e.stopImmediatePropagation(); e.preventDefault(); location.assign('/hub/p/'); }
  }, true);

  window.hubCalls = {
    groups: async () => [],
    serverprojects: list,
    ssohosts: async () => [{ host: location.host, team: true, state: (await whoami()).email ? 'signed-in' : 'signed-out', who: (await whoami()).email }],
    ssologout: async () => { location.href = '/logout'; return {}; },
    prefs: async () => ({ sync_minutes: 15, inventory: false, orders: false, version: (await whoami()).version, clone_base: location.origin + '/f/' }),
    newversion: async () => ({}),
    ssoprogress: async () => ({}), // the browser's own sign-in: there is nothing to follow
    startlink: async () => {
      if (own) {
        await list();
        const page = new URLSearchParams(location.search).get('name');
        return { link: { action: 'server', path: 'hub', view: own === 'wiki' && page ? 'page' : own, page } };
      }
      const name = decodeURIComponent(location.pathname.replace(/^\/p\/?|\/$/g, ''));
      if (!name) return {};
      await list();
      const named = n => projects.find(x => x.path === n || x.path.endsWith('/' + n));
      let p = named(name), view;
      const last = name.slice(name.lastIndexOf('/') + 1);
      if (!p && VIEWS.includes(last)) { p = named(name.slice(0, -last.length - 1)); view = p && last; }
      // a public project the list does not name: the server still lets anyone read it
      if (!p && !(await whoami()).email) {
        if (VIEWS.includes(last)) view = last;
        const short = view ? name.slice(0, -view.length - 1) : name;
        projects.push(p = named_ = { name: short, path: short, description: '', url: location.origin + '/f/' + short, visibility: 'public' });
      }
      const page = new URLSearchParams(location.search).get('name');
      return p ? { link: { action: 'server', path: p.path, view: view === 'wiki' && page ? 'page' : view, page } } : {};
    },
    socketoffer: async () => ({ offered: false }),
    openurl: async p => open(p.url),
    requestopen: async () => open('/hub/p/new/'),
    baseinfo: async p => {
      const found = projects.find(x => x.path === p.server);
      return { remote: found ? found.url : '', local: false };
    },
    work: async p => {
      if (p.op === 'recent') {
        if (own) return []; // the Hub's own pages are not among one's projects
        const b = p.body || {};
        if (b.clear === '1' || b.forget === '1') return forget(b.server, b.clear === '1');
        // the address says which project is open, so it can be kept and passed on
        if (p.body && p.body.server && p.body.server !== shownProject) {
          shownProject = p.body.server;
          if (!location.pathname.startsWith('/p/' + encoded(shownProject) + '/')) history.replaceState(null, '', '/p/' + encoded(shownProject));
        }
        return recent(p.body && p.body.server);
      }
      if (p.op === 'hubadmin') { const w = await whoami(); return { admin: w.global || w.projects.length > 0 }; }
      if (p.op === 'publicprojects') return [];
      if (p.op === 'myrequests') return must('request/mine');
      if (p.op === 'askaccess') return must('request', null, { project: p.body.project, message: p.body.message, service: '' });
      if (p.op === 'asknew') return must('request/new-project', null, { name: p.body.name, description: p.body.description, visibility: p.body.visibility });
      throw new Error('this needs Configmagic on your computer');
    },
    admin: async p => {
      if (p.op === 'me' || p.op === 'me-set') {
        const r = p.op === 'me' ? await api('me/settings') : await api('me/settings', null, { name: p.name, value: p.value });
        if (r.status !== 200) throw new Error(r.data.error || 'the server refused the request');
        return r.data;
      }
      if (p.op === 'pending') return must('request/pending');
      const what = { whoami: 'whoami', 'email-add': 'emails/add', create: 'users/create' }[p.op];
      if (!what) throw new Error('this needs Configmagic on your computer');
      const { status, data } = p.op === 'whoami' ? await api(what) : await api(what, null, { project: p.project, email: p.email, caps: p.caps });
      if (status !== 200) throw new Error(data.error || 'the server refused the request');
      return data;
    },
    base: async p => {
      const c = p.body, what = c.what;
      const { status, data } = c.body ? await api('repo/' + what, null, { ...c.body, project: p.server }) : await api('repo/' + what, { ...c.params, project: p.server });
      if (status === 401) return { signin: location.origin + '/admin/' };
      if (status !== 200) throw new Error(data.error || (status === 404 ? 'the server does not have this yet: it needs a newer Configmagic' : 'the server refused the request'));
      return data;
    },
  };
  // a file of the project, to save: the hub sends it itself
  window.hubFileURL = (project, ref, name) => ref && ref.startsWith(':ticket:') ? '/admin/api/repo/ticket/file?' + new URLSearchParams({ project, id: ref.slice(8), name })
    : '/admin/api/repo/' + (ref === ':uv' ? 'uv/file?' : 'download?') + new URLSearchParams({ project, ref: ref || '', name });
})();
