// Addresses of a ConfigMagic project: which one a page belongs to, and where its other views are.
'use strict';
const ConfigMagic = (() => {
  const DEFAULTS = { fossil: 'https://hub.configmagic.com/', admin: 'https://hub.configmagic.com/admin/', console: 'https://console.configmagic.com/' };
  // Fossil's own pages, by the name of the button
  const PAGES = [['home', 'home'], ['tickets', 'reportlist'], ['wiki', 'wcontent'], ['forum', 'forum'], ['files', 'dir?ci=trunk'],
    ['history', 'timeline'], ['branches', 'brlist'], ['tags', 'taglist'], ['chat', 'chat']];

  // a server address as typed: https (or http on this computer), ending with one slash; else ''
  function base(address) {
    let u;
    try { u = new URL(String(address).trim()); } catch (e) { return ''; }
    const local = u.hostname === 'localhost' || u.hostname === '127.0.0.1';
    if (u.username || u.password || !(u.protocol === 'https:' || (u.protocol === 'http:' && local))) return '';
    return u.origin + u.pathname.replace(/\/*$/, '/');
  }

  function validName(name) {
    return /^[A-Za-z0-9][A-Za-z0-9_.~-]{0,63}$/.test(name);
  }

  // the project a page shows, on any of the three sites; '' when it shows none
  function project(address, settings) {
    let u;
    try { u = new URL(address); } catch (e) { return ''; }
    const here = u.origin + u.pathname;
    // the longest site first: on the hub, /admin/ is also under the projects' address
    const sites = ['fossil', 'admin', 'console'].map(site => [site, base(settings[site])])
      .filter(([, b]) => b && here.startsWith(b)).sort((x, y) => y[1].length - x[1].length);
    if (!sites.length) return '';
    const [site, b] = sites[0], parts = here.slice(b.length).split('/');
    if (site === 'admin' && parts[0] === 'p') parts.shift();
    const name = parts[0];
    // the hub's own pages are not projects
    if (site === 'fossil' && ['admin', 'access', 'api', 'auth', 'logout'].includes(name)) return '';
    return validName(name) ? name : '';
  }

  function page(name, path, settings) {
    const b = base(settings.fossil);
    return b && validName(name) ? b + name + '/' + path : '';
  }

  function site(name, which, settings) {
    const b = base(settings[which]);
    return b && validName(name) ? b + name : '';
  }

  // configmagic://host/project for a plain https address; anything else in the long form
  function appLink(name, settings) {
    const address = site(name, 'fossil', settings);
    if (!address) return '';
    return /^https:\/\/[^/?#@:]*\.[^/?#@:]*(\/[^?#]*)?$/.test(address)
      ? 'configmagic://' + address.slice(8)
      : 'configmagic://clone?url=' + encodeURIComponent(address) + '&name=' + encodeURIComponent(name);
  }

  return { DEFAULTS, PAGES, base, validName, project, page, site, appLink };
})();
if (typeof module !== 'undefined') module.exports = ConfigMagic;
