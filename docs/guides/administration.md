# Administration

The commands below are for the setup from [Getting started](getting-started.md).
Elsewhere, run `/pplexam` with the same arguments inside the container.

## Users

Create the first admin on the command line:

```sh
make admin NAME=nico
```

Everything else is on the admin page: creating accounts, disabling them and
setting a new password. Disabling an account or changing its password logs that
person out on every device. Admins cannot disable themselves.

Visitors can only sign up on their own if `SIGNUP_ENABLED` is `true`.

## Questions

The button on the admin page reads the Markdown files again. The page also lists
the last ten imports, with the mistakes of failed ones.

## Backup

```sh
make backup
```

This writes a file such as `data/backups/pplexam-20261226T140405Z.db` while the app
keeps running, and deletes all but the newest 30. The time in the name is in UTC.

To do it every night at 3:30, add a line with `crontab -e`:

```text
30 3 * * * cd /path/to/PPL-exam-prep && docker compose exec -T pplexam /pplexam backup --keep 30
```

The backups are on the same disk as the database. Copy the folder to another
machine as well. A backup holds all users and their password hashes, so keep it
private.

## Restore

Stop the app first. The `-wal` and `-shm` files belong to the old database and would
damage the restored one, so they have to go too:

```sh
make down
mkdir -p data/replaced
mv data/pplexam.db* data/replaced/
cp data/backups/pplexam-20261226T140405Z.db data/pplexam.db
make up
```

The old database is now in `data/replaced`. Delete that folder once everything
works. An older backup is upgraded to the current version at startup.
