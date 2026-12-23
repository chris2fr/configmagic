# CMDB: add, list, change

In the app this is an **alpha** feature, off to begin with: turn on **CMDB (alpha)** in **ConfigMagic Settings** or on a project’s **Settings** tab (version 0.3.1); it applies to all your projects, then open the project and go to **Base → Local → CMDB** (it is on this computer’s copy, not on the server side). What you type in the form is kept as a draft on your computer until you press **Save** or **Clear**.

## Add

**Add…**, choose what it is, give it a name and answer what you know. An empty answer stays as `…` to fill in later. Press **Save**. ConfigMagic writes a file such as `computers/laptop-reception.md`. **Commit** to keep it.

**An access** is different: it adds a line to the wiki page *Access* (system, how to get in, where the credentials are kept).

## List

The **CMDB** screen lists everything, what is due soonest first; past dates are in red. **Show** limits the list to one kind.

The date in the list is the earliest of **Renew before**, **Warranty until** and **Planned for**. Write `2027-03-31` (or `31.03.2027`). A date that cannot be read is pointed out rather than ignored.

A record whose **Status** begins with *Done*, *Closed*, *Cancelled* or *Rejected* is over: its dates no longer show.

## Change

Press a name in the list, change the answers, then commit. Only the lines you changed are rewritten.

You can also edit the file in any editor. The CMDB screen reads only lines written `- Name: value`, so keep the names on the left as they are.

## For a spreadsheet

In the project’s folder:

```bash
configmagic inventory --csv > inventory.csv
```

One row per record: kind, name, file, next date, days left, then one column for each question.

## Passwords

Write the tool, the vault or folder, who has access and what to do if access is lost. Never the password. ConfigMagic refuses what it recognises as a password or key, **not everything**.
