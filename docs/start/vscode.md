# Visual Studio Code

The ConfigMagic extension shows a project in VS Code's **Source Control** view: what changed, the differences, commit and sync. It comes with ConfigMagic from v0.2.6.

## Install

1. Install the [`configmagic` command line](../download.md). The extension does everything through it.
2. Download [`ConfigMagic-vscode.vsix`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-vscode.vsix).
3. In VS Code: **Extensions**, **⋯**, **Install from VSIX…**, and choose the file.

If it says the program was not found, give its place in the setting **configmagic.path**.

## Every day

Open a project's folder. In **Source Control**:

- Click a file to compare it with the last committed version.
- Write what changed and why, then press **Ctrl+Enter**. This commits **everything** listed, new and deleted files included. A file that looks like it holds a password or key is refused: write where the secret is kept instead.
- **Synchronise** exchanges commits with the server. If it needs a sign-in, use the app or run `configmagic login` once. From v0.4.4 it then offers to change auto-sync: a notice when it is on, a question when it is off.
- From v0.3.1 the **⋯** menu also has **Push** (only send), **Pull** (only receive) and **Auto-sync…**: on each commit, off, or check that it can work. It needs the `configmagic` program of the same version or later.
- From v0.3.1, **Open the ConfigMagic Interface** (the window icon in the title of Source Control, or **⋯**) shows the whole interface in a tab of VS Code. Links open in your browser.
- The **⋯** menu has branches, update, the server's address, a new project and clone.

The extension is new: comparing, committing, the password check and discarding were tried in a browser version of VS Code, not yet on Windows or macOS.
