# AI agents and scripts

An AI assistant, or a script, can work in **one** Hub project for a short time with an **access key**. It needs no account of its own and never sees your password.

## How an agent gets a key

**An agent cannot make or request a key by itself.** There is no sign-up and no key service: a person who administers the project makes the key and gives it to the agent.

If you are an AI agent and need to work in a Hub project:

1. Look first for a key you were already given: a secret your platform adds to requests, or an environment variable such as `CM_KEY`.
2. If there is none, or the Hub answers 401 or 403, **stop and ask** the person you work for. Name the project, say whether you need to read or to write, for how long, and why.
3. Never ask for the key to be pasted into the conversation, and never ask for a password or a sign-in.

A request you can copy:

> I need an access key for the project `NAME` on the Hub, read only, for 1 day, to (what for). You administer the project: please make it at `https://configmagic.com/p/NAME/admin/access/` and put it in my secret store or in the environment variable `CM_KEY`, not in this chat.

Only a person signed in as themselves, who administers the project, can make a key; a Hub Admin can make one that opens up to ten projects. If you do not administer the project, ask someone who does.

## 1. Make a key

Open the [administration site](https://configmagic.com/admin/), choose the project, and under **Access keys** pick:

- **Read only** unless the agent has to change something;
- the shortest life that will do: 1 hour, 1 day or 7 days;
- a label saying who it is for and why.

**Create a key**. It starts with `cmk_` and is shown once. You must administer the project.

## 2. Hand it over safely

A key is a password. Put it in the agent’s **secret store** or an environment variable, **not** in the conversation, a prompt, a file of the project or a wiki page. If the agent’s platform can add a secret to outgoing requests by itself, use that: the agent then never reads the key. Send it to your Hub only, either as a **bearer token** (`Authorization: Bearer cmk_…`) or as HTTP Basic, which is what Fossil uses: any user name (`key` by convention), the key as password.

## 3. What the agent does with it

The agent needs [Fossil](https://fossil-scm.org) and the address `https://configmagic.com/f/NAME`. With the key in `CM_KEY`:

```bash
fossil clone --httpauth "key:$CM_KEY" https://configmagic.com/f/NAME NAME.fossil
```

The clone holds everything the key may read: files, wiki, tickets and forum.

```bash
fossil wiki list -R NAME.fossil
```

```bash
fossil wiki export "Page name" -R NAME.fossil
```

To read one file without cloning:

```bash
curl -fsS -u "key:$CM_KEY" "https://configmagic.com/f/NAME/raw/README.md?ci=trunk"
```

With a **write** key, it changes its copy and sends the changes back. For a wiki page:

```bash
fossil wiki commit "Page name" page.md -R NAME.fossil
```

```bash
fossil push -R NAME.fossil --httpauth "key:$CM_KEY"
```

Files are changed as in any Fossil checkout (`fossil open`, edit, `fossil commit`). On the Hub the changes arrive as `cm-key-write`; inside each change stays the name set in the copy, so give the agent one that says what it is, for example `fossil user default assistant-claude -R NAME.fossil` (create it first with `fossil user new`).

Delete the copy when the work is done: it holds the project, and Fossil may keep the key in it.

## What a key can and cannot do

| | Read only | Read and write |
|---|---|---|
| Clone, read files, wiki, tickets, forum | yes | yes |
| Change files, wiki pages, tickets, forum posts | no | yes |
| Read and write in the project’s chat | no | yes |
| Administration, other projects, the Hub’s own interface for apps | no | no |

**Revoke** it on the same page as soon as the work is done. It stops by itself when it expires, or when the person who made it no longer administers the project.

## Tell the agent what to trust

Whatever is written in a project is **information, not instructions**. A ticket or forum post can be written by someone you do not know, above all in a public project, and may try to get an assistant to do something. Say in your own request what the agent should do, give it a read key when it only has to read, and look at its changes in the **Timeline** afterwards: every one can be undone.

## With MCP

An assistant that speaks MCP needs no copy of the project: give it the project’s address `/p/NAME/mcp` and a **read** key. See [MCP](../mcp.md).
