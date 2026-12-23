# Set up a project

In the ConfigMagic app: **New Project**, give it a name, and choose under **Start with**:

| Template | For | It brings |
|---|---|---|
| Computers and subscriptions (`estate`) | an inventory | computers, equipment, subscriptions, password managers |
| Servers and services (`servers`) | machines and what runs on them | servers, services, configuration files |
| IT operations (`operations`) | running IT properly | changes, incidents, problems, releases, test campaigns, environments, architecture, orders |
| A client (`client`) | what you run for one client | contract, systems, orders, handover |
| An association or small office (`office`) | who does what | accounts, suppliers, calendar |

Or on the command line:

```bash
configmagic init atelier --template estate --lang en
```

The project gets wiki pages explaining how each thing is handled, an `example.md` file in each folder, and ticket types to match. Replace what is marked `…`. Examples are not listed on the CMDB screen.

**Add…** works in any project, whatever it was started with: it makes the folder when needed.

**One client, one project.** Rights cover a whole project, so keep each client apart.

## A worked example

To look around before writing your own (version 0.2.10):

```bash
configmagic example
```

It creates the project `example`: an invented organisation with computers, servers, a domain, an incident, its problem and the change that fixed it, a planned release with its tests, two orders, three tickets and some history. Some dates are past and some soon, counted from the day you create it. Open it in the app and go to **Base → Local → CMDB**. In French: `configmagic example exemple --lang fr`.
