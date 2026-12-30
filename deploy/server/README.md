# deploy/server

*In Symfony: Deployer, with the server's PHP-FPM and nginx configuration.*

These scripts put the application on a server of your own. They are optional: the binary and the Docker image also run on any
hosting that accepts one, and this folder can then be deleted.

## How a Go application is deployed

`make build` creates **one file**. It contains the API, the React app, and the migrations, so the server needs no Go, Node, or
Composer. Deploying is copying that file and restarting it. The server runs:

```
the internet → nginx (https) → the binary, as a systemd service → PostgreSQL
                                                                → a storage bucket, for files
```

- **nginx** holds the certificate and passes requests on. There is no PHP-FPM, as the binary is itself a web server.
- **systemd** starts the binary, and starts it again if it stops. It is one process: `serve` answers requests, does the jobs,
  and sends the emails, so there is no separate worker to run, as `messenger:consume` is.

## Before the first deploy

You need:

- a server with **Ubuntu 24.04 or Debian 13, or later**, that you can sign in to over SSH as root, or with sudo
- a domain name, with an `A` record that points at the server
- a **private bucket** at an S3 service, such as AWS, Cloudflare R2, or Hetzner, and a key for it
- an SMTP server, for the emails. It can be added later

Then:

1. Fill in [`site.conf`](site.conf): the name, the domain, and the server.
2. Prepare the server. This opens the settings for you to add the bucket. The database, its password, and the secret are
   filled in already.

   ```
   make server-setup
   ```

3. Put the application live, and make yourself an administrator:

   ```
   make deploy
   ssh root@SERVER shop-cli user:create-admin --email ada@example.com --name "Ada Obi"
   ```

If a step stops, put right what it says and run it again. Nothing is lost by running it twice.

Below, `shop` stands for the `NAME` in `site.conf`. Add `sudo` if you do not sign in as root.

## Without the make commands

The make commands run **on your own computer**, and do their work over SSH. The server needs neither make, Go, nor this
repository. To do the same by hand, copy only the binary and this folder there. With `site.conf` filled in:

```
# on your computer: arm64 instead of amd64 for an ARM server
make build GOOS=linux GOARCH=amd64 BIN=bin/app-linux
scp -r bin/app-linux deploy/server root@SERVER:

# on the server, the first time
./server/setup.sh

# on the server, for each version
shop-release app-linux
```

`shop-release` is put on the server by `setup.sh`. For a later version, only the binary has to be copied.

## Each deploy

`make deploy` builds the binary for the server, copies it there, and runs `shop-release`, which:

1. applies the migrations, while the old version is still running
2. replaces the binary and restarts the service, which takes about a second
3. requests `/healthz`, and **puts the old version back** if it does not answer

The database is not put back, so a migration has to leave the old version working. For example, remove a column in the deploy
*after* the one that stops using it.

Run `make check` and `make e2e` first, as this command does not.

## On the server

| To | Run |
|---|---|
| read the log | `journalctl -u shop -f` |
| change a setting | `nano /etc/shop/env`, then `systemctl restart shop` |
| check the database, the bucket, and the email | `shop-cli doctor` |
| run any other command of the application | `shop-cli`, then the command |
| go back one version | `shop-release /usr/local/bin/shop.prev` |

After a change to a file in this folder, run `make server-setup` again. The settings and the database are kept.

## Backups

At 01:15 each night, `shop-backup` writes the database and every file to one zip. The server keeps the newest in
`/var/backups/shop`, and copies each to a second bucket, which keeps them for 30 days. Every Sunday, `shop-restore-test` restores
the newest one into a database of its own, to show that it can be done.

**They are not complete until you add the second bucket.** Use another region or another company, with a key of its own:

```
nano /etc/shop/backup.env
shop-backup && shop-restore-test
```

Nobody is told if one fails, so look from time to time with `systemctl --failed`.

To put a backup back on the server, replacing what is there:

```
shop-restore /var/backups/shop/shop-20261213T011500Z.zip
```

It asks first, and keeps the replaced database under another name. To open a backup on your own computer, download it and use
`make restore BACKUP=…`. It contains real data, so delete it afterwards.

## Other cases

- **Two applications on one server:** give each its own `NAME`, `DOMAIN`, and `PORT`.
- **A separate worker, for a busy application:** the same binary does this, with another command. In `files/app.service`, change
  `serve` to `serve --worker=false`. Then add a second service that runs `worker`, and restart it in `files/release.sh` too.
- **PDFs, after `make add-gotenberg`:** run Gotenberg on the server with Docker, as in `deploy/compose.yml`, and add
  `APP_GOTENBERG_URL` to the settings.
- **Social logins, after `make social-logins`:** add `APP_ENCRYPTION_KEY` to the settings.
- **Deploying from GitHub Actions:** not included, as it needs a key to your server to be kept at GitHub. A job can run
  `make deploy`, once it has such a key.
