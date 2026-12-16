# ConfigMagic's own configuration project

Seed content for the ConfigMagic project that is hosted at `configmagic.configmagic.com`: ConfigMagic's own configuration information, kept in ConfigMagic. It is **not** part of the public website (`docs/` and MkDocs); it lives in that project's repository.

Layout follows the multilingual skin: `docs/<lang>/home.md` is the project's home page, other pages sit beside it.

Rule: pointers, never secrets. Say where a secret is kept, never the secret.

## Load it into the project

```bash
configmagic clone https://configmagic.configmagic.com/ configmagic     # or: configmagic init configmagic
cp -r projects/configmagic/docs ~/ConfigMagic/configmagic/
cd ~/ConfigMagic/configmagic && configmagic commit -m "Add the new-project runbook" && configmagic sync
```

Pages marked **to confirm** hold facts I could not verify from here; check and fix them in the project, which is then the source of truth.
