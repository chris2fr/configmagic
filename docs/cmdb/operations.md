# Changes, incidents, releases

Start with the template **IT operations**: its wiki states the rules for each, for you to adapt.

| Situation | Record | The rule to start from |
|---|---|---|
| Something is to be changed | change | proposed, agreed by someone else, planned, checked or undone |
| Something is broken | incident | restore first, then write it down |
| It may come back | problem | the cause, the workaround, the change that removes it |
| Something goes out | release | what it holds, the tests passed, the way back |
| It must be tested | test campaign and environment | what, where, who, the verdict |
| How it all fits | part of the architecture | what it does, what it depends on |

**Add…** writes the record; **Status** and **Planned for** make it appear on the CMDB screen until it is over.

Records link to each other **by name**: an incident names its problem, a problem names the change that removes it, a release names its test campaign.

**Ticket or record?** A ticket for the work in progress and the questions; a record for what you will want to read again.

**Note:** “Agreed by” is what someone wrote, with the history showing who and when. ConfigMagic does not require a second person.
