# ConfigMagic.com Repostory Root

Documentation in [./docs](./docs).

Build command `cd mkdocs; mkdocs build`

Site resulting from build [./site](./site). The website is not in the repositry, .gitignore is configured this way, but a webhook publishes it to [ConfigMagic.com](https://www.configmagic.com)


## Tool

`bin/configmagic` wraps [Fossil SCM](https://fossil-scm.org) for configuration management. See [docs/cli.md](docs/cli.md). Test with `bash tests/test.sh`.
