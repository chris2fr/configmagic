# ConfigMagic seen by its users (December 2026)

We went through ConfigMagic as nine kinds of people and wrote down what each one met. Everything was run on the code of 22 December 2026 (after v0.2.5), on a test machine with test projects.

**Not covered:** the real server and its sign-in, a real phone, Windows and macOS, and the iPhone app. What is said about the phone comes from its documentation and from earlier trials.

## What matters most

1. **The secret check mostly knows English.** It stops `password: …`, `client_secret: …` and private keys. It lets through `mot de passe : …`, `mdp = …`, `пароль: …`, `pwd=…`, `pass: …`, `passphrase: …`, a password inside an address (`postgres://bob:…@db`), an AWS key, a GitHub token and a Bearer token. ConfigMagic's main promise is to refuse passwords, and its people write French and Russian.
2. **A project made with plain Fossil is public, even with a member list.** Fossil lets everyone read a new repository. Put behind the front door, it opens for a stranger, while its list of allowed e-mails suggests otherwise. The administration page does say "Public", but its project administrator cannot make it private: only a global administrator can. Projects made through the request page are not affected: they are private unless asked otherwise.
3. **Somebody with nothing to administer sees the whole administration form, empty.** The message meant for them ("You do not administer any project") is written and then wiped at once.
4. **Being on the list is not enough to do anything, and nothing says so.** An address just added, without a Fossil account yet, lands on a page that offers "Login" and does not explain what is missing.

Points 1 and 2 were fixed the same day.

## Person by person

### The visitor (no account)

- Good: the public list and the public projects open without signing in, and the same link row is everywhere.
- A new project shows "Unnamed Fossil Project" and Fossil's own note about "setup/config". The visitor cannot do anything with that.
- The website loads its code colouring from another company's server (cdnjs), though its fonts are served from the site itself.
- At about 1100 pixels wide, the website's menu takes three lines and covers a sixth of the screen.

### The newcomer (signed in, no access yet)

- Good: the request page is short, in three languages, and shows which projects are already open to them.
- It lists every project name, private ones included. This was a choice; it is worth looking at again as projects are added.
- After asking, nothing tells them the answer: accepting sends no e-mail.

### The reader and the contributor (browser)

- Good: rights are respected everywhere we tried, and a refusal says what is missing.
- A contributor with the default rights can edit wiki pages but not create one. "Create the page" is the natural first step of documenting something.
- Without the ConfigMagic skin, a project's pages are in English only.

### The person who works with files (desktop app)

- Good: the opening screen is clear, the three tabs are easy to follow, and nothing overflows, narrow windows included.
- The history of a new project starts with two lines the person did not write, in English ("initial empty check-in", "Initialize …").
- **Go to version** asks for a version to be typed; choosing it in the history would be more natural.

### The person at the command line

- Good: the refusal of a secret names the file and the line and says what to do instead.
- `configmagic sync` without a server address answers with Fossil's usage line and the path of a program. It should say that no address is set, and how to set one.
- `configmagic remote` answers "off".
- `configmagic undo` and `configmagic revert` say nothing, whether or not they did something.
- `configmagic help merge` prints the general help.
- Some errors are said twice, once by Fossil and once by us ("not within an open check-out").
- The command line is in English only; the app speaks three languages.

### The person in VS Code

- Good: changes, comparison, commit, refusal and discard work.
- Clone, sync and branches have not been tried there, nor has desktop VS Code on any system.

### The person with a phone

- Tickets were tried on a real phone and work. Wiki writing and opening files were not.
- Forum replies and changing files are not possible there. The console may be the answer for files: its page fits a narrow window, but it has not been tried on a phone.

### The project administrator

- Good: accounts, requests, visibility and skin are on one page that works on a phone.
- Rights are shown as Fossil letters (`ghijkmnoprwc`) in the list and when creating an account; only the "Rights" window explains them.
- Fossil's four built-in accounts (`anonymous`, `developer`, `nobody`, `reader`) are listed among the people, each with a **Delete** button.
- Four sections, each with several buttons, follow one another with no way to jump to one.

### The person who runs the server

- Good: one program, clear start-up lines, an audit log, and settings that refuse bad values.
- Nothing warns that a repository dropped into the folder is public (point 2).
- `configmagic-server check` could be the place to say it.

## What we suggest, in order

| | What | Why |
|---|---|---|
| 1 | Teach the secret check French and Russian words, passwords in addresses, and well-known key formats | It is the main promise |
| 2 | Warn about repositories that are public by default; let their own administrator make them private | Avoids an unwanted disclosure |
| 3 | Fix the empty administration page, and explain "on the list, no account yet" | The first minutes of a newcomer |
| 4 | Plain names for rights ("reader", "contributor", "administrator"), letters behind a "details" | Administrators are not Fossil experts |
| 5 | Command line: clear messages for `sync`, `remote`, `undo`, `revert`; help per command | Cheap, and seen daily |
| 6 | Tell people when their request is answered | They are left waiting |
| 7 | Let contributors create wiki pages by default (to decide) | Writing is the point |
