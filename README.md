# GWiki - a lightweight Git-backed wiki

Latest Linux build: [download gwiki](https://github.com/magomedcoder/gwiki/gwiki/releases/latest/download/gwiki).

```bash
chmod +x gwiki
```

## Server

```bash
./gwiki -data ./data -addr :8000 -pepper 'long-secret0123456789' -secure
```

| Flag               | Default                | Purpose                                                                                                                                     |
|--------------------|------------------------|---------------------------------------------------------------------------------------------------------------------------------------------|
| `-data`            | `./data`               | main storage                                                                                                                                |
| `-addr`            | `:8000`                | HTTP address                                                                                                                                |
| `-pepper`          | empty                  | password hash secret, same as for `user add` and `user passwd`                                                                              |
| `-secure`          | off                    | secure cookie and strict transport header; requires HTTPS                                                                                   |
| `-home`            | `README.md`            | branch root page                                                                                                                            |
| `-lang`            | `ru`                   | default UI language (`ru`, `en`)                                                                                                            |
| `-csrf-secret`     | derived from `-pepper` | HMAC key for CSRF tokens; if both are empty, a random key is generated at start (with a warning) and sessions' CSRF tokens reset on restart |
| `-trusted-proxies` | empty                  | comma-separated CIDRs of reverse proxies whose `X-Forwarded-For` is trusted                                                                 |
| `-site-name`       | `GWiki`                | site name in the header and SEO tags                                                                                                        |
| `-public-url`      | empty                  | public site URL for canonical links, sitemap and robots (e.g. `https://wiki.example.com`)                                                   |


## Users

Set the password with `-password`. If the flag is empty, it is read hidden from the terminal.

The first user becomes an administrator. `-admin` also makes later users administrators.

```bash
./gwiki user add -data ./data -email gwiki@example.com -name GWiki -surname GWiki -password 'S3cure-Wiki-Pass' -pepper 'long-secret0123456789' -admin

./gwiki user passwd -data ./data -email gwiki@example.com -password 'N3w-Wiki-Password' -pepper 'long-secret0123456789'

./gwiki user block -data ./data -email editor@example.com

./gwiki user unblock -data ./data -email editor@example.com

./gwiki user delete -data ./data -email editor@example.com
```

| Command        | Flags                                                              |
|----------------|--------------------------------------------------------------------|
| `user add`     | `-data` `-email` `-name` `-surname` `-password` `-pepper` `-admin` |
| `user passwd`  | `-data` `-email` `-password` `-pepper`                             |
| `user block`   | `-data` `-email`                                                   |
| `user unblock` | `-data` `-email`                                                   |
| `user delete`  | `-data` `-email`                                                   |

`-pepper` for `user add`, `user passwd`, and the server must match. Otherwise existing passwords will not work.

---

## Docker

```bash
docker build -t gwiki .
docker run -p 8000:8000 -v gwiki-data:/var/lib/data gwiki -pepper 'long-secret0123456789'
```

Data lives in the `gwiki-data` volume. First user:

```bash
docker run --rm -v gwiki-data:/var/lib/data gwiki user add -data ./data -email gwiki@example.com -name GWiki -surname GWiki -password 'S3cure-Wiki-Pass' -pepper 'long-secret0123456789' -admin
```

---

## Build from source

Requires Go 1.27, Node.js 22, and Yarn 1.22.

```bash
make build  # yarn --cwd web install && yarn --cwd web build, then go build -o build/gwiki ./cmd/gwiki
```

The Vue SPA is built into `web/dist` and embedded into the binary, so `web/dist` must exist before `go build` / `go test`. For frontend development run `make web-dev` (Vite proxies `/api` to `127.0.0.1:8000`) next to `./gwiki -addr 127.0.0.1:8000`.

Pages keep their URLs (`/`, `/{slug}`, `/b/{branch}/{slug}`), plus `/git`, `/b/{branch}/media/...`, `/sitemap.xml` and `/robots.txt`. The browser UI is a Vue 3 SPA talking to a JSON API under `/api` (state-changing requests need the `X-CSRF-Token` header, fetched from `GET /api/auth/csrf`). Sessions created before this version are not valid: users have to sign in once more.

---

## Files and Git

Browse and edit files at `/files` (or `/b/{branch}/files`). Max file size 2 MiB.

Wiki branches are folders in the repo (`main/`, `docs/`, ...). Clone and push via `/git` with HTTP Basic (email and password):

```bash
git clone http://127.0.0.1:8000/git
cd git
git add -A && git commit -m "update"
git push origin HEAD
```
