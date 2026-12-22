# Ready-to-fill pages

Copy one of these into a wiki page or a file, and replace what is between `<` and `>`. They are short on purpose: a page with five true lines helps more than a perfect form left empty.

In each, two lines matter most: **who to ask**, and **where the secret is kept** (never the secret).

## The home page of a project

```markdown
# <Name of the project>

<One sentence: what this is and who uses it.>

- Responsible: <name>, <how to reach them>
- If they are away: <name>
- In an emergency: see [Something is broken](Incident)

## Where to look

- [Access](Access): how to get in, and where the credentials are kept
- [Servers](Servers): what runs where
- [Procedures](Procedures): the regular jobs, step by step
- [Contacts](Contacts): providers and support
```

## A server or a service

One file per item, for example `servers/web1.md`. Always the same names on the left: that is what makes a list possible later.

```markdown
# <web1>

- Kind: <web server>
- What depends on it: <the public site, the shop>
- Where: <provider, town or data centre>
- Responsible: <name>
- How to get in: <SSH with your own key; ask NAME to be added>
- Where the credentials are kept: <team vault, folder Production, item web1>
- Backups: <every night, to PLACE; last restored on DATE>
- Renew before: <date of the certificate, domain or contract>
- Checked on: <date>, by <name>
```

## Access

```markdown
| System | How to get in | Where the credentials are kept | Who can grant access |
|---|---|---|---|
| <Domain names> | <provider's site> | <team vault, item Domains> | <name> |
| <E-mail> | <address of the panel> | <team vault, item E-mail> | <name> |
```

## A procedure

```markdown
# <Renew the certificate of the public site>

- When: <every year, in March>, or when <the browser shows a warning>
- Takes: <15 minutes>. Can it break something? <The site is away for a minute>
- You need: <access to web1>

1. <Do this.>
2. <Do that.>

**It worked if** <the site opens and shows the new date>.
**To go back:** <restore the previous file from the history>.

Last done on <date>, by <name>.
```

## Something is broken

A **ticket**, so that it has a date, a state and an end.

```markdown
What people see: <the shop shows an error>
Since: <time>
Who is on it: <name>

What was tried:
- <time>: <what, and what happened>

Cause: <once known>
So that it does not happen again: <what to change, and who does it>
```

## A supplier or a contract

```markdown
# <Name of the supplier>

- What they do for us: <hosting of the public site>
- Customer number: <number>
- Support: <telephone, hours>
- Who may call them: <names>
- Where the account is kept: <team vault, item SUPPLIER>
- Ends or renews on: <date>; to cancel: <how, how long before>
```

## Someone arrives

```markdown
- [ ] Added to the projects: <which ones>
- [ ] Has read: the home page, Access, Procedures
- [ ] Own accounts created on: <systems>
- [ ] Has done one procedure with someone watching: <which one>
```

## Someone leaves

```markdown
- [ ] Taken off the projects: <which ones>
- [ ] Own accounts closed on: <systems>
- [ ] Shared passwords they knew, changed: <which ones; see Access>
- [ ] Pages where they are "Responsible" now name someone else
- [ ] What only they knew is written down
```
