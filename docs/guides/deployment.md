# Deployment

On the internet, the app needs a reverse proxy in front of it that adds HTTPS.

```mermaid
flowchart TB
    browser[Browser]
    subgraph server [Your server]
        proxy["Reverse proxy<br/>(Caddy)"]
        subgraph container [Container pplexam]
            binary["/pplexam serve<br/>port 8080"]
        end
        data[("Folder data<br/>pplexam.db, backups")]
        content["Folder content<br/>questions, images"]
    end
    browser -->|HTTPS| proxy
    proxy -->|HTTP on a private Docker network| binary
    binary -->|/data, read and write| data
    binary -->|/content, read only| content
```

The container has no shell, runs without root rights and needs nothing but the two
folders.

## Compose service

```yaml
services:
  pplexam:
    build: ./PPL-exam-prep
    user: "1000:1000"             # owner of the data folder
    environment:
      TZ: Europe/Rome
      TRUSTED_PROXIES: 172.18.0.0/16
    volumes:
      - ./data:/data
      - ./PPL-exam-prep/content:/content:ro
    networks: [proxy]
    restart: unless-stopped

networks:
  proxy:
    external: true
```

Three things differ from the setup for your own computer:

- **No `ports`.** Only the proxy can reach the app, so nobody can go around HTTPS.
- **No `COOKIE_SECURE=false`.** The default sends cookies over HTTPS only.
- **`TRUSTED_PROXIES`** is the network of the proxy. Without it, all visitors seem to
  come from the proxy's address and share one limit for login attempts. Find it
  with `docker network inspect proxy`.

With Caddy, this is enough:

```text
ppl.example.com {
    reverse_proxy pplexam:8080
}
```

## Update

Make a [backup](administration.md#backup), get the new version and rebuild:

```sh
docker compose exec pplexam /pplexam backup
git -C PPL-exam-prep pull
docker compose up -d --build pplexam
```

The database is upgraded at startup. To go back to the old version, restore the
backup as well.
