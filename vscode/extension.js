// Configmagic for VS Code: a Source Control view on Configmagic (Fossil) checkouts. It does
// everything through the `configmagic` program, so the same rules apply as everywhere else:
// above all, a commit that looks like it holds a password or key is refused.
'use strict';
const vscode = require('vscode');
const fs = require('fs');
const path = require('path');
const { spawn } = require('child_process');
const cm = require('./fossil');

const t = vscode.l10n.t;
const BASE = 'configmagic-base'; // a file as it was last committed
const DOWNLOAD = 'https://www.configmagic.com/en/download/';

let output;
const projects = new Map(); // checkout folder -> Project
const contentsChanged = new vscode.EventEmitter(); // committed texts that may have moved on

const program = () => vscode.workspace.getConfiguration('configmagic').get('path') || 'configmagic';

/** Says what went wrong; a long answer (a list of suspect lines) goes to the output panel too. */
async function report(error) {
  if (error.missing) {
    const get = t('Get Configmagic'), set = t('Set its location');
    const pick = await vscode.window.showErrorMessage(t('The configmagic program was not found.'), get, set);
    if (pick === get) vscode.env.openExternal(vscode.Uri.parse(DOWNLOAD));
    if (pick === set) vscode.commands.executeCommand('workbench.action.openSettings', 'configmagic.path');
    return;
  }
  output.appendLine(error.message);
  const show = t('Show details');
  const first = error.message.split('\n').slice(0, 3).join(' ').slice(0, 300);
  if (await vscode.window.showErrorMessage(first, show) === show) output.show();
}

const progress = (title, work) => vscode.window.withProgress({ location: vscode.ProgressLocation.SourceControl, title }, work);

const COLORS = {
  modified: ['M', 'gitDecoration.modifiedResourceForeground', () => t('changed')],
  added: ['A', 'gitDecoration.addedResourceForeground', () => t('added')],
  new: ['U', 'gitDecoration.untrackedResourceForeground', () => t('not yet tracked')],
  deleted: ['D', 'gitDecoration.deletedResourceForeground', () => t('deleted')],
  renamed: ['R', 'gitDecoration.renamedResourceForeground', () => t('renamed')],
  conflict: ['!', 'gitDecoration.conflictingResourceForeground', () => t('conflict')],
};

// The "Fossil" extension lists the same checkouts in Source Control. One extension cannot turn
// another off, so the person is told once and may leave that list to it.
const FOSSIL_EXTENSION = 'koog1000.fossil';
const listed = () => vscode.workspace.getConfiguration('configmagic').get('sourceControl') !== false;
/** A project not listed still answers the commands: it has a folder and a message, no view. */
const unlisted = (root) => ({ rootUri: vscode.Uri.file(root), inputBox: { value: '' }, createResourceGroup: () => ({ resourceStates: [] }), dispose() {} });

async function offerToStepBack(context) {
  if (!projects.size || !listed() || !vscode.extensions.getExtension(FOSSIL_EXTENSION)) return;
  if (context.workspaceState.get('askedAboutFossil')) return;
  await context.workspaceState.update('askedAboutFossil', true);
  const leave = t('Leave the list to Fossil'), keep = t('Keep both');
  const pick = await vscode.window.showInformationMessage(t('The Fossil extension is installed too, so Source Control may list this project twice.'), leave, keep);
  if (pick === leave) await vscode.workspace.getConfiguration('configmagic').update('sourceControl', false, vscode.ConfigurationTarget.Workspace);
}

const decorations = new Map();
const decorationsChanged = new vscode.EventEmitter();

class Project {
  constructor(root) {
    this.root = root;
    this.listed = listed();
    this.source = this.listed ? vscode.scm.createSourceControl('configmagic', 'Configmagic', vscode.Uri.file(root)) : unlisted(root);
    this.group = this.source.createResourceGroup('changes', t('Changes'));
    this.source.inputBox.placeholder = t('Message: what changed, and why (Ctrl+Enter commits all)');
    this.source.acceptInputCommand = { command: 'configmagic.commit', title: t('Commit'), arguments: [this.source] };
    this.source.quickDiffProvider = { provideOriginalResource: (uri) => (uri.scheme === 'file' && uri.fsPath.startsWith(root + path.sep) ? this.base(path.relative(root, uri.fsPath)) : undefined) };
    this.branches = [];
    this.timer = undefined;
    // Fossil writes its own database whenever it is asked anything: those files are not news
    this.watcher = vscode.workspace.createFileSystemWatcher(new vscode.RelativePattern(root, '**/*'));
    const soon = (uri) => {
      if (/^(\.fslckout|_FOSSIL_)/.test(path.basename(uri.fsPath))) return;
      clearTimeout(this.timer);
      this.timer = setTimeout(() => this.refresh(true), 500);
    };
    if (!this.listed) return;
    this.watcher.onDidChange(soon);
    this.watcher.onDidCreate(soon);
    this.watcher.onDidDelete(soon);
  }

  base(name) {
    return vscode.Uri.from({ scheme: BASE, path: '/' + name.split(path.sep).join('/'), query: JSON.stringify({ root: this.root, name }) });
  }

  async refresh(quiet) {
    let status;
    try {
      status = await cm.status(program(), this.root);
    } catch (e) {
      if (!quiet) await report(e);
      else output.appendLine(e.message);
      return;
    }
    this.branches = status.branches;
    for (const key of [...decorations.keys()]) if (key.startsWith(this.root + path.sep)) decorations.delete(key);
    this.group.resourceStates = status.files.map((file) => {
      const full = path.join(this.root, file.path);
      const uri = vscode.Uri.file(full);
      const [letter, color, words] = COLORS[file.kind];
      if (this.listed) decorations.set(uri.fsPath, new vscode.FileDecoration(letter, words(), new vscode.ThemeColor(color)));
      const name = path.basename(file.path);
      let command = { command: 'vscode.open', title: t('Open'), arguments: [uri] };
      if (file.kind === 'modified' || file.kind === 'conflict') {
        command = { command: 'vscode.diff', title: t('Show changes'), arguments: [this.base(file.path), uri, t('{0} (changes)', name)] };
      } else if (file.kind === 'deleted') {
        command = { command: 'vscode.open', title: t('Show the deleted file'), arguments: [this.base(file.path)] };
      }
      return { resourceUri: uri, command, contextValue: file.kind, decorations: { strikeThrough: file.kind === 'deleted', tooltip: words() } };
    });
    this.source.count = status.files.length;
    this.source.statusBarCommands = [
      { command: 'configmagic.switchBranch', title: '$(git-branch) ' + status.branch, tooltip: t('Switch branch'), arguments: [this.source] },
      { command: 'configmagic.sync', title: '$(sync)', tooltip: t('Synchronise with the server'), arguments: [this.source] },
    ];
    decorationsChanged.fire(undefined);
    for (const document of vscode.workspace.textDocuments) {
      if (document.uri.scheme === BASE) contentsChanged.fire(document.uri);
    }
  }

  dispose() {
    clearTimeout(this.timer);
    this.watcher.dispose();
    this.source.dispose();
  }
}

/** Finds the checkouts of the open folders and the open files. */
function discover() {
  const seen = new Set();
  for (const folder of vscode.workspace.workspaceFolders || []) {
    if (folder.uri.scheme !== 'file') continue;
    const root = cm.findRoot(folder.uri.fsPath);
    if (root) seen.add(root);
  }
  for (const [root, project] of projects) {
    if (!seen.has(root)) { project.dispose(); projects.delete(root); }
  }
  for (const root of seen) {
    if (projects.has(root)) continue;
    const project = new Project(root);
    projects.set(root, project);
    project.refresh(true);
  }
  vscode.commands.executeCommand('setContext', 'configmagic.hasCheckout', projects.size > 0);
}

/** The project a command is about: the one clicked, the only one, or the one chosen. */
async function which(source) {
  if (source && source.rootUri) return projects.get(source.rootUri.fsPath);
  const all = [...projects.values()];
  if (all.length < 2) {
    if (!all.length) vscode.window.showInformationMessage(t('No Configmagic project is open. Clone one, or open its folder.'));
    return all[0];
  }
  const pick = await vscode.window.showQuickPick(all.map((p) => ({ label: path.basename(p.root), description: p.root, project: p })), { placeHolder: t('Which project?') });
  return pick && pick.project;
}

/** One action of the program on a project, then what has changed is shown. */
async function act(source, title, args, done) {
  const project = await which(source);
  if (!project) return;
  await progress(title, async () => {
    try {
      const said = await cm.run(program(), args, project.root);
      output.appendLine(said.trim());
      if (done) done(project, said);
    } catch (e) {
      await report(e);
    }
    await project.refresh(true);
  });
}

async function commit(source) {
  const project = await which(source);
  if (!project) return;
  let message = project.source.inputBox.value.trim();
  if (!message) message = ((await vscode.window.showInputBox({ prompt: t('Message: what changed, and why') })) || '').trim();
  if (!message) return;
  // what is on screen is what is committed
  if (!(await vscode.workspace.saveAll(false))) return;
  await act(project.source, t('Committing'), ['commit', '-m', message], (p, said) => {
    if (/Nothing to commit/.test(said)) vscode.window.showInformationMessage(t('Nothing to commit.'));
    else p.source.inputBox.value = '';
  });
}

const sync = (source) => act(source, t('Synchronising'), ['sync'], (p, said) => {
  if (/not authorized/i.test(said)) vscode.window.showWarningMessage(t('The server refused: you are not authorised. Sign in with the Configmagic app, then try again.'));
  askAutosync(p);
});

/** With auto-sync on, a notice that goes away by itself; with it off, a question that waits. */
async function askAutosync(project) {
  let on;
  try { on = cm.autosyncOn(await cm.run(program(), ['settings', 'autosync'], project.root)); } catch (e) { output.appendLine(e.message); return; }
  if (on === undefined) return;
  const yes = t('Change auto-sync');
  const question = on ? t('Auto-sync on each commit.') : t('Auto-sync is off.');
  const pick = on ? await vscode.window.showInformationMessage(question, yes) : await vscode.window.showInformationMessage(question, { modal: true }, yes);
  if (pick === yes) await autosync(project.source);
}

/** Only send, or only receive. */
const transfer = (source, verb) => act(source, verb === 'push' ? t('Pushing') : t('Pulling'), [verb], (p, said) => {
  if (/not authorized/i.test(said)) vscode.window.showWarningMessage(t('The server refused: you are not authorised. Sign in with the Configmagic app, then try again.'));
});

/** Sync by itself on each commit, or not; the check says what stands in the way. */
async function autosync(source) {
  const project = await which(source);
  if (!project) return;
  const pick = await vscode.window.showQuickPick([
    { label: t('On each commit'), mode: 'on' },
    { label: t('Off'), mode: 'off' },
    { label: t('Check auto-sync'), mode: 'check' },
  ], { placeHolder: t('Auto-sync') });
  if (!pick) return;
  await act(project.source, t('Auto-sync'), ['autosync', pick.mode], (p, said) => {
    output.appendLine('');
    if (pick.mode === 'check') output.show();
    else vscode.window.showInformationMessage(pick.mode === 'on' ? t('Auto-sync on each commit.') : t('Auto-sync is off.'));
  });
}

async function switchBranch(source) {
  const project = await which(source);
  if (!project) return;
  await project.refresh(false);
  const create = { label: '$(add) ' + t('New branch…'), create: true };
  const pick = await vscode.window.showQuickPick([create, ...project.branches.map((b) => ({ label: b.name, description: b.current ? t('current') : '' }))], { placeHolder: t('Switch branch') });
  if (!pick) return;
  if (!pick.create) return act(project.source, t('Switching branch'), ['switch', pick.label]);
  const name = await vscode.window.showInputBox({ prompt: t('Name of the new branch'), validateInput: (v) => (cm.isProjectName(v) ? undefined : t('Letters, digits, dots, dashes and underscores only.')) });
  if (name) return act(project.source, t('Creating the branch'), ['branch', 'new', name]);
}

async function revert(...states) {
  const chosen = states.filter((s) => s && s.resourceUri && s.contextValue !== 'new');
  if (!chosen.length) return;
  const yes = t('Discard changes');
  const what = chosen.length === 1 ? path.basename(chosen[0].resourceUri.fsPath) : t('{0} files', chosen.length);
  if (await vscode.window.showWarningMessage(t('Discard the changes to {0}? This cannot be undone here.', what), { modal: true }, yes) !== yes) return;
  for (const project of projects.values()) {
    const names = chosen.map((s) => s.resourceUri.fsPath).filter((f) => f.startsWith(project.root + path.sep)).map((f) => cm.asPath(path.relative(project.root, f)));
    if (names.length) await act(project.source, t('Discarding'), ['revert', ...names]);
  }
}

let shown; // the interface's tab, one for the window

/** The Configmagic interface in a tab of the editor, served by the program while the tab is open. */
async function openInterface(source) {
  if (shown) return shown.reveal();
  const project = source && source.rootUri ? projects.get(source.rootUri.fsPath) : [...projects.values()][0];
  const child = spawn(program(), ['gui', '--no-open', '--embed'], { cwd: project ? project.root : require('os').homedir(), windowsHide: true, stdio: ['ignore', 'pipe', 'pipe'] });
  let said = '';
  const address = await new Promise((resolve) => {
    const give = setTimeout(() => resolve(''), 20000);
    const read = (chunk) => { said += chunk; const a = cm.guiAddress(said); if (a) { clearTimeout(give); resolve(a); } };
    child.stdout.on('data', read);
    child.stderr.on('data', read);
    child.on('error', (e) => { said = e.message; clearTimeout(give); resolve(e.code === 'ENOENT' ? 'missing' : ''); });
    child.on('exit', () => { clearTimeout(give); resolve(cm.guiAddress(said)); });
  });
  if (!address || address === 'missing') {
    child.kill();
    const failure = new Error(/not defined: -embed/.test(said) ? t('This needs a newer configmagic program (v0.3.1 or later).') : said.trim() || t('The interface did not start.'));
    failure.missing = address === 'missing';
    return report(failure);
  }
  const local = new URL(address);
  // on a remote machine the editor forwards the port to this computer
  const outside = (await vscode.env.asExternalUri(vscode.Uri.parse(local.origin))).toString(true).replace(/\/$/, '');
  const panel = vscode.window.createWebviewPanel('configmagic.interface', projects.size === 1 ? `Cm: ${path.basename([...projects.keys()][0])}` : 'Configmagic', vscode.ViewColumn.Active, { enableScripts: true, retainContextWhenHidden: true });
  shown = panel;
  panel.webview.html = cm.framePage(outside + local.pathname + local.search);
  panel.webview.onDidReceiveMessage((m) => {
    if (m && typeof m.open === 'string' && /^https?:\/\//.test(m.open)) vscode.env.openExternal(vscode.Uri.parse(m.open));
  });
  panel.onDidDispose(() => { shown = undefined; child.kill(); });
  running.add(child);
  child.on('exit', () => { running.delete(child); if (shown === panel) panel.dispose(); });
}

const running = new Set();

async function setRemote(source) {
  const project = await which(source);
  if (!project) return;
  let now = '';
  try { now = (await cm.run(program(), ['remote'], project.root)).trim(); } catch (e) { return report(e); }
  const address = await vscode.window.showInputBox({ prompt: t('Server address of this project'), value: /^https:/.test(now) ? now : '', validateInput: (v) => (cm.isServerAddress(v) ? undefined : t('A plain https address, without a name or password in it.')) });
  if (address) await act(project.source, t('Saving the address'), ['remote', address]);
}

async function offerToOpen(said) {
  const folder = cm.checkoutOf(said);
  if (!folder || !fs.existsSync(folder)) return;
  const here = t('Open the folder');
  if (await vscode.window.showInformationMessage(t('The project is in {0}', folder), here) === here) {
    await vscode.commands.executeCommand('vscode.openFolder', vscode.Uri.file(folder), { forceNewWindow: !!vscode.workspace.workspaceFolders });
  }
}

async function create(args, title) {
  await vscode.window.withProgress({ location: vscode.ProgressLocation.Notification, title }, async () => {
    try {
      const said = await cm.run(program(), args, require('os').homedir());
      output.appendLine(said.trim());
      offerToOpen(said);
    } catch (e) {
      await report(e);
    }
  });
}

const askName = (value) => vscode.window.showInputBox({ prompt: t('Name of the project on this computer'), value, validateInput: (v) => (cm.isProjectName(v) ? undefined : t('Letters, digits, dots, dashes and underscores only.')) });

async function clone() {
  const address = await vscode.window.showInputBox({ prompt: t('Address of the project on the server'), placeHolder: 'https://fossil.example.org/project', ignoreFocusOut: true, validateInput: (v) => (cm.isServerAddress(v) ? undefined : t('A plain https address, without a name or password in it.')) });
  if (!address) return;
  const name = await askName(cm.nameFor(address));
  if (name) await create(['clone', address, name], t('Cloning {0}', name));
}

async function init() {
  const name = await askName('');
  if (name) await create(['init', name], t('Creating {0}', name));
}

/** The program's own pages run in a terminal: closing it stops them. */
async function terminal(source, name, args) {
  const project = await which(source);
  if (project) vscode.window.createTerminal({ name, cwd: project.root, shellPath: program(), shellArgs: args }).show(true);
}

function activate(context) {
  output = vscode.window.createOutputChannel('Configmagic');
  const command = (name, handler) => context.subscriptions.push(vscode.commands.registerCommand('configmagic.' + name, handler));
  command('clone', clone);
  command('init', init);
  command('commit', commit);
  command('sync', sync);
  command('push', (s) => transfer(s, 'push'));
  command('pull', (s) => transfer(s, 'pull'));
  command('autosync', autosync);
  command('update', (s) => act(s, t('Updating'), ['update']));
  command('refresh', async (s) => { discover(); const p = await which(s); if (p) await p.refresh(false); });
  command('switchBranch', switchBranch);
  command('revert', revert);
  command('setRemote', setRemote);
  command('openInterface', openInterface);
  // one button, always there, for the whole interface: with or without a project open
  const button = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 5);
  button.command = 'configmagic.openInterface';
  button.text = '$(layout) Configmagic';
  button.tooltip = t('Open the Configmagic Interface');
  button.show();
  context.subscriptions.push(button);
  command('openInterfaceInBrowser', (s) => terminal(s, 'Configmagic', ['gui']));
  command('openFossil', (s) => terminal(s, 'Fossil', ['ui']));

  context.subscriptions.push(
    output,
    vscode.window.registerFileDecorationProvider({ onDidChangeFileDecorations: decorationsChanged.event, provideFileDecoration: (uri) => (uri.scheme === 'file' ? decorations.get(uri.fsPath) : undefined) }),
    vscode.workspace.registerTextDocumentContentProvider(BASE, {
      onDidChange: contentsChanged.event,
      async provideTextDocumentContent(uri) {
        const { root, name } = JSON.parse(uri.query);
        try {
          return await cm.run(program(), ['fossil', 'cat', cm.asPath(name)], root);
        } catch (e) {
          return ''; // a file that was never committed has no earlier text
        }
      },
    }),
    vscode.workspace.onDidChangeWorkspaceFolders(discover),
    vscode.workspace.onDidChangeConfiguration((e) => {
      if (e.affectsConfiguration('configmagic.sourceControl')) {
        // listed or not is settled when a project is made: make them again
        projects.forEach((p) => p.dispose());
        projects.clear();
        decorations.clear();
        decorationsChanged.fire(undefined);
        discover();
      } else if (e.affectsConfiguration('configmagic')) projects.forEach((p) => p.refresh(true));
    }),
    { dispose: () => projects.forEach((p) => p.dispose()) },
    { dispose: () => running.forEach((c) => c.kill()) },
  );
  discover();
  offerToStepBack(context).catch((e) => output.appendLine(e.message));
  return { projects }; // for the tests
}

module.exports = { activate, deactivate() {} };
