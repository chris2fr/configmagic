# Exports

Today a ticket, a wiki page or a forum thread can be saved as **Markdown** (with the link to its original) or printed, to paper or **PDF**, from the apps. No export contains a form.

## Planned formats

The export button becomes a list of formats. Those not yet available are shown greyed.

| Format | What it takes on the Hub | For |
|---|---|---|
| Markdown | nothing | ticket, page, thread (today) |
| Markdown with front matter | nothing | the same, with id, status and dates as data |
| Quarto (`.qmd`) | nothing: it is the source file | writing on with Quarto elsewhere |
| TXT, HTML, JSON | nothing | plain reading, publishing, programs |
| ODT, DOCX | Pandoc, optional | office suites |
| Typst | Pandoc, optional | typesetting |
| PDF | the app's printing today; on the Hub, Pandoc and Typst, optional | sending and filing |
| XLSX, CSV | no extra program | **lists** only: tickets, inventory |

A format whose program is not installed on the Hub stays greyed.

## Rules

- What was written in a project is not trusted. Pandoc runs with `--sandbox`, so that a text cannot pull in files of the server.
- The Hub never renders a Quarto file: Quarto runs the code a document contains.
- No secret is added by an export, and deleted or unapproved forum posts stay out.
