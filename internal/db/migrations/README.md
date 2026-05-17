# SQL migrations

Versioned schema for the transactions service.

## Quick start

```bash
mysql -uroot -e "CREATE DATABASE IF NOT EXISTS visa;"
make deps    # install migrate CLI with MySQL driver
make migrate
./scripts/migrate.sh version
```

Full details: [docs/db.md](../../../docs/db.md).
