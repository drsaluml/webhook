# What is webhook? ![build-status][badge]

 <img src="docs/logo/logo-128x128.png" alt="Webhook" align="left" />
 
 [webhook][w] is a lightweight configurable tool written in Go, that allows you to easily create HTTP endpoints (hooks) on your server, which you can use to execute configured commands. You can also pass data from the HTTP request (such as headers, payload or query variables) to your commands. [webhook][w] also allows you to specify rules which have to be satisfied in order for the hook to be triggered.

For example, if you're using GitHub or Bitbucket, you can use [webhook][w] to set up a hook that runs a redeploy script for your project on your staging server, whenever you push changes to the master branch of your project.

If you use Mattermost or Slack, you can set up an "Outgoing webhook integration" or "Slash command" to run various commands on your server, which can then report back directly to you or your channels using the "Incoming webhook integrations", or the appropriate response body.

[webhook][w] aims to do nothing more than it should do, and that is:
 1. receive the request,
 2. parse the headers, payload and query variables,
 3. check if the specified rules for the hook are satisfied,
 4. and finally, pass the specified arguments to the specified command via
    command line arguments, environment variables or temporary files.

Everything else is the responsibility of the command's author.

## Not what you're looking for?
| <a href="https://www.hookdoo.com/?github"><img src="https://hookdoo.com/img/Hookdoo_Logo_1.png" height="48" alt="hookdoo" /></a> | <picture><source media="(prefers-color-scheme: dark)" srcset="images/hookdeck-white.svg"><img height="36" alt="hookdeck" src="images/hookdeck-black.svg"></picture></a> |
| :-: | :-: |
| Scriptable webhook gateway to safely run your custom builds, deploys, and proxy scripts on your servers.                                      | An event gateway to reliably ingest, verify, queue, transform, filter, inspect, monitor, and replay webhooks. |
 

## Table of contents
- [Getting started](#getting-started)
  - [Installation](#installation)
  - [Configuration](#configuration)
  - [Quick test](#quick-test)
- [Securing your hooks](#securing-your-hooks)
- [Multipart form data](#multipart-form-data)
- [Templates](#templates)
- [Using HTTPS](#using-https)
- [Running behind a reverse proxy](#running-behind-a-reverse-proxy)
- [Running under `systemd`](#running-under-systemd)
- [Docker](#docker)
- [Examples](#examples)
- [Documentation](#documentation)
- [Development](#development)

# Getting started
## Installation
### Building from source
Make sure you have [Go](https://go.dev/doc/install) 1.26 or newer installed (Go 1.27 is recommended; the module pins the `go1.27.4` toolchain and the `go` command will download it automatically if needed).

Clone this repository and build it:
```bash
git clone https://github.com/drsaluml/webhook.git
cd webhook
go build
```

This produces a `webhook` binary in the current directory. To install it into `$(go env GOPATH)/bin` instead, run `go install .` from the same directory.

> **Note:** `go install github.com/drsaluml/webhook@latest` does not work, because the module path in `go.mod` is still `github.com/adnanh/webhook`. Running `go install github.com/adnanh/webhook@latest` installs the upstream project, which does not include the fixes in this repository. Build from a clone as shown above.

Release binaries for all supported platforms can be built with `make release` (Unix) and `make release-windows`.

### Upstream packages and binaries
The packages and binaries below are built from the upstream [adnanh/webhook](https://github.com/adnanh/webhook) project, not from this repository. They do not include the Go 1.27 update or the security fixes made here (see [Securing your hooks](#securing-your-hooks)).

#### Snap store
[![Get it from the Snap Store](https://snapcraft.io/static/images/badges/en/snap-store-white.svg)](https://snapcraft.io/webhook)

#### Ubuntu
If you are using Ubuntu linux (17.04 or later), you can install webhook using `sudo apt-get install webhook` which will install community packaged version.

#### Debian
If you are using Debian linux ("stretch" or later), you can install webhook using `sudo apt-get install webhook` which will install community packaged version (thanks [@freeekanayaka](https://github.com/freeekanayaka)) from https://packages.debian.org/sid/webhook

#### FreeBSD
If you are using FreeBSD, you can install webhook using `pkg install webhook`.

#### Prebuilt binaries
Upstream prebuilt binaries are available at [adnanh/webhook Releases](https://github.com/adnanh/webhook/releases). This repository does not publish releases yet; build from source instead.

## Configuration
Next step is to define some hooks you want [webhook][w] to serve.
[webhook][w] supports JSON or YAML configuration files, but we'll focus primarily on JSON in the following example.
Begin by creating an empty file named `hooks.json`. This file will contain an array of hooks the [webhook][w] will serve. Check [Hook definition page](docs/Hook-Definition.md) to see the detailed description of what properties a hook can contain, and how to use them.

Let's define a simple hook named `redeploy-webhook` that will run a redeploy script located in `/var/scripts/redeploy.sh`. Make sure that your bash script has `#!/bin/sh` shebang on top.

Our `hooks.json` file will now look like this:
```json
[
  {
    "id": "redeploy-webhook",
    "execute-command": "/var/scripts/redeploy.sh",
    "command-working-directory": "/var/webhook"
  }
]
```

**NOTE:** If you prefer YAML, the equivalent `hooks.yaml` file would be:
```yaml
- id: redeploy-webhook
  execute-command: "/var/scripts/redeploy.sh"
  command-working-directory: "/var/webhook"
```

You can now run [webhook][w] using
```bash
/path/to/webhook -hooks hooks.json -verbose
```

It will start up on default port 9000 and will provide you with one HTTP endpoint
```http
http://yourserver:9000/hooks/redeploy-webhook
```

Check [webhook parameters page](docs/Webhook-Parameters.md) to see how to override the ip, port and other settings such as hook hotreload, verbose output, etc, when starting the [webhook][w].

By performing a simple HTTP GET or POST request to that endpoint, your specified redeploy script would be executed. Neat!

However, a hook defined like that could pose a security threat to your system, because anyone who knows your endpoint can send a request and execute your command. To prevent that, use the `"trigger-rule"` property to specify the exact circumstances under which the hook is triggered — see [Securing your hooks](#securing-your-hooks) below and the [Hook rules page](docs/Hook-Rules.md) for a detailed list of available rules and their usage.

## Quick test
With [webhook][w] running, trigger the hook from another terminal:
```bash
curl -i http://localhost:9000/hooks/redeploy-webhook
```

A request to `http://localhost:9000/` returns `OK` and can be used as a simple health check.

# Securing your hooks
Every hook runs a command on your server, so treat each endpoint as a remote-execution entry point.

### Verify the sender with an HMAC signature
Most webhook providers sign the request body with a shared secret. For example, GitHub sends an `X-Hub-Signature-256` header, which you can verify like this:
```json
[
  {
    "id": "redeploy-webhook",
    "execute-command": "/var/scripts/redeploy.sh",
    "command-working-directory": "/var/webhook",
    "http-methods": ["POST"],
    "trigger-rule": {
      "and": [
        {
          "match": {
            "type": "payload-hmac-sha256",
            "secret": "{{ getenv "GITHUB_WEBHOOK_SECRET" | js }}",
            "parameter": { "source": "header", "name": "X-Hub-Signature-256" }
          }
        },
        {
          "match": {
            "type": "value",
            "value": "refs/heads/main",
            "parameter": { "source": "payload", "name": "ref" }
          }
        }
      ]
    }
  }
]
```

Start [webhook][w] with `-template` so the secret is read from the environment instead of being stored in the hooks file:
```bash
GITHUB_WEBHOOK_SECRET=change-me /path/to/webhook -hooks hooks.json -template
```

When running under systemd you can use the `credential` template function with `LoadCredential=` instead; see the [Templates page](docs/Templates.md).

### Checklist
- **Always use a `trigger-rule`.** Prefer `payload-hmac-sha256` or `payload-hmac-sha512` over a plain shared value; `payload-hmac-sha1` exists only for legacy providers.
- **Restrict methods** with `http-methods` per hook or `-http-methods` globally.
- **`ip-whitelist`** compares against the direct peer address. A bare IPv4 address matches only that host (`/32`) and a bare IPv6 address only that host (`/128`); use CIDR notation for ranges. Behind a reverse proxy, enforce IP restrictions in the proxy instead (see below).
- **Limit request size.** Request bodies larger than `-max-request-body` (default 32 MiB) are rejected with `413 Request Entity Too Large`. Lower it if your hooks only receive small payloads.
- **Don't run as root.** Use `-setuid`/`-setgid` to drop privileges after binding the port, or bind to a Unix socket with `-socket`.
- **Use HTTPS** (`-secure`) or terminate TLS in a reverse proxy.
- **Mind your logs.** `-verbose` logs command arguments, environment and output; `-debug` additionally dumps full requests, including headers and bodies. Avoid both in production if requests or commands carry secrets. Log files created with `-logfile` are not world-readable (`0640`).
- **Treat request values as untrusted in your scripts.** Arguments are passed directly to the command (no shell is involved), but your script must still validate them — for example, a value starting with `-` may be interpreted as an option.
- **Be careful with `include-command-output-in-response`** (and `-on-error`): command output is returned to whoever made the request.

The HTTP server applies a 10 second header read timeout and a 120 second idle timeout to protect against slow-client attacks.

# Multipart form data
[webhook][w] provides limited support for parsing multipart form data.
Multipart form data can contain two types of parts: values and files.
All form _values_ are automatically added to the `payload` scope.
Use the `parse-parameters-as-json` settings to parse a given value as JSON.
All files are ignored unless they match one of the following criteria:

1. The `Content-Type` header is `application/json`.
1. The part is named in the `parse-parameters-as-json` setting.

In either case, the given file part will be parsed as JSON and added to the `payload` map.

# Templates
[webhook][w] can parse the hooks configuration file as a Go template when given the `-template` [CLI parameter](docs/Webhook-Parameters.md). See the [Templates page](docs/Templates.md) for more details on template usage.

# Using HTTPS
[webhook][w] by default serves hooks using HTTP. If you want [webhook][w] to serve secure content using HTTPS, you can use the `-secure` flag while starting [webhook][w]. Files containing a certificate and matching private key for the server must be provided using the `-cert /path/to/cert.pem` and `-key /path/to/key.pem` flags. If the certificate is signed by a certificate authority, the cert file should be the concatenation of the server's certificate followed by the CA's certificate.

TLS version and cipher suite selection flags are available from the command line. The minimum TLS version defaults to 1.2 (`-tls-min-version`). To list available cipher suites, use the `-list-cipher-suites` flag; it can be combined with `-tls-min-version`. Key exchange uses Go's defaults, which include X25519 and the post-quantum hybrid X25519MLKEM768.

# Running behind a reverse proxy
[webhook][w] may be run behind a "reverse proxy" - another web-facing server such as [Apache httpd](https://httpd.apache.org) or [Nginx](https://nginx.org) that accepts requests from clients and forwards them on to [webhook][w].  You can have [webhook][w] listen on a regular TCP port or on a Unix domain socket (with the `-socket` flag), then configure your proxy to send requests for a specific host name or sub-path over that port or socket to [webhook][w].

Note that when running in this mode the [`ip-whitelist`](docs/Hook-Rules.md#match-whitelisted-ip-range) trigger rule will not work as expected, since it will be checking the address of the _proxy_, not the _client_.  Client IP restrictions will need to be enforced within the proxy, before it decides whether to forward the request to [webhook][w].

## CORS headers
If you want to set CORS headers, you can use the `-header name=value` flag while starting [webhook][w] to set the appropriate CORS headers that will be returned with each response.

# Running under `systemd`
On platforms that use [systemd](https://systemd.io), [webhook][w] supports the _socket activation_ mechanism.  If [webhook][w] detects that it has been launched from a systemd-managed socket it will automatically use that instead of opening its own listening port.  See [the systemd page](docs/Systemd-Activation.md) for full details.

# Docker
This repository includes a `Dockerfile`, a Cloud Build config and a GitHub Actions workflow that push the image to Google Container Registry, and a Docker Compose setup.

## The image
`Dockerfile` builds a static binary from the vendored sources and packages it on Alpine:
- **Size and user:** the image is about 30 MB and runs as an unprivileged user (`uid 10001`).
- **Port and health check:** it exposes port 9000 and has a `HEALTHCHECK` on `/`.
- **No packages installed:** CA certificates come with Alpine, and the time zone database is embedded in the binary, so `TZ` works without extra files.
- **Default command:** `-hooks /etc/webhook/hooks.json -verbose`.
- **Tools for your scripts:** the base has a shell and BusyBox (`sh`, `wget`, `flock`, ...). If your scripts need more, extend the image:

```dockerfile
FROM gcr.io/YOUR_PROJECT_ID/webhook:latest
USER root
RUN apk add --no-cache git curl
USER webhook
```

Build it locally:
```bash
docker build -t webhook:local .
```

The base images are build arguments. If Docker Hub rate-limits your pulls, point them at a mirror:
```bash
docker build \
  --build-arg GO_IMAGE=mirror.gcr.io/library/golang:1.27.4-alpine \
  --build-arg RUNTIME_IMAGE=mirror.gcr.io/library/alpine:3.24 \
  -t webhook:local .
```

## Build and push to GCR with Cloud Build
`cloudbuild.yaml` builds the image in three steps:
1. Runs `go vet` and the tests.
2. Builds the image and tags it as `gcr.io/$PROJECT_ID/webhook:<tag>` and `:latest`.
3. Writes the tag to `/workspace/tag`.

When the build finishes, Cloud Build pushes both tags.

A Cloud Build trigger tags the image with the commit's short SHA. For a manual build, pass the tag yourself:
```bash
gcloud builds submit --config cloudbuild.yaml \
  --substitutions=_TAG="$(git rev-parse --short HEAD)" .
```

`gcr.io` is now served by Artifact Registry. If your project has no `gcr.io` repository yet, create one once:
```bash
gcloud artifacts repositories create gcr.io --repository-format=docker --location=us
```

To push to a regional Artifact Registry repository instead, override `_IMAGE`, for example `--substitutions=_IMAGE=asia-southeast1-docker.pkg.dev/PROJECT/REPO/webhook,_TAG=...`.

## Build and push to GCR with GitHub Actions
`.github/workflows/docker-gcr.yml` builds the image and pushes it to `gcr.io/<project>/webhook`. It runs on every push to `master`, on version tags (`v*`), and manually from the Actions tab (**Run workflow**).

The workflow pushes these tags:

| Tag | When |
| --- | --- |
| `:<short-sha>` | every run |
| `:latest` | pushes to `master` |
| `:<git tag>` | version tags (`v*`) |

One-time setup:
1. Create a service account that can push images, and download a key for it:
   ```bash
   PROJECT_ID=your-project-id
   gcloud iam service-accounts create github-gcr --project "$PROJECT_ID"
   gcloud artifacts repositories add-iam-policy-binding gcr.io --location=us --project "$PROJECT_ID" \
     --member="serviceAccount:github-gcr@${PROJECT_ID}.iam.gserviceaccount.com" \
     --role=roles/artifactregistry.writer
   gcloud iam service-accounts keys create key.json \
     --iam-account="github-gcr@${PROJECT_ID}.iam.gserviceaccount.com"
   ```
2. In the GitHub repository, open **Settings → Secrets and variables → Actions** and add:
   - the variable `GCP_PROJECT_ID`, set to your project ID
   - the secret `GCP_SA_KEY`, set to the whole contents of `key.json`
3. Delete `key.json` from your machine.

If either value is missing, the workflow stops early and its error names the missing setting.

The service account can only write to the `gcr.io` repository. Even so, a downloaded key does not expire, so rotate it periodically. For key-less authentication, switch to Workload Identity Federation with `google-github-actions/auth`.

## Docker Compose
`docker-compose.yml` runs the image with the files in `docker/`:
- `docker/hooks.json.tmpl` is a `deploy` hook protected by a token. It is the [CI deploy-trigger example](docs/Hook-Examples.md#deploy-trigger-from-a-ci-pipeline-token-header--curl).
- `docker/scripts/deploy.sh` is the script that hook runs. Replace its body with your own deployment commands.

```bash
cp .env.example .env    # set WEBHOOK_TOKEN, and WEBHOOK_IMAGE to use the GCR image
docker compose up -d    # without WEBHOOK_IMAGE, the image is built locally
```

Test it:
```bash
curl --fail -X POST http://localhost:9000/hooks/deploy \
  -H "X-Webhook-Token: $WEBHOOK_TOKEN" \
  -H "X-Deploy-Sha: abc1234"
```

The `docker/` directory is mounted read-only at `/etc/webhook`. After you edit the hooks file, reload it without restarting:
```bash
docker compose kill -s HUP webhook
```

The service is hardened as follows:
- `read_only` root filesystem, with a `tmpfs` on `/tmp`
- all capabilities dropped (`cap_drop: ALL`)
- `no-new-privileges`
- log rotation

To publish only on localhost, for example behind a reverse proxy, set `WEBHOOK_BIND=127.0.0.1` in `.env`.

> **Deploying other containers from a hook:** if `deploy.sh` needs to run `docker` commands on the host, the container needs the Docker socket and a Docker CLI. Mounting `/var/run/docker.sock` gives that container, and anyone who can trigger the hook, root-equivalent control of the host. Only do this with a strong trigger rule, preferably HMAC, and consider running webhook directly on the host instead.

## Community images
Other Docker images built from the upstream project (please also read [this discussion](https://github.com/adnanh/webhook/issues/63)):
- [almir/webhook](https://github.com/almir/docker-webhook)
- [roxedus/webhook](https://github.com/Roxedus/docker-webhook)
- [thecatlady/webhook](https://github.com/thecatlady/docker-webhook)
- [lwlook/webhook](https://hub.docker.com/r/lwlook/webhook) - This setup allows direct access to the Docker host, providing a streamlined and efficient way to manage webhooks.

# Examples
Check out [Hook examples page](docs/Hook-Examples.md) for more complex examples of hooks, including a [deploy trigger called from a CI pipeline with `curl`](docs/Hook-Examples.md#deploy-trigger-from-a-ci-pipeline-token-header--curl).

### Guides featuring webhook
 - [Plex 2 Telegram](https://gitlab.com/-/snippets/1972594) by [@psyhomb](https://github.com/psyhomb)
 - [Webhook & JIRA](https://sites.google.com/site/mrxpalmeiras/more/jira-webhooks) by [@perfecto25](https://github.com/perfecto25)
 - [Trigger Ansible AWX job runs on SCM (e.g. git) commit](http://jpmens.net/2017/10/23/trigger-awx-job-runs-on-scm-commit/) by [@jpmens](http://mens.de/)
 - [Deploy using GitHub webhooks](https://davidauthier.wearemd.com/blog/deploy-using-github-webhooks.html) by [@awea](https://davidauthier.wearemd.com)
 - [Setting up Automatic Deployment and Builds Using Webhooks](https://willbrowning.me/setting-up-automatic-deployment-and-builds-using-webhooks/) by [Will Browning](https://willbrowning.me/about/)
 - [Auto deploy your Node.js app on push to GitHub in 3 simple steps](https://webhookrelay.com/blog/2018/07/17/auto-deploy-on-git-push/) by Karolis Rusenas
 - [Automate Static Site Deployments with Salt, Git, and Webhooks](https://www.linode.com/docs/applications/configuration-management/automate-a-static-site-deployment-with-salt/) by [Linode](https://www.linode.com)
 - [Using Prometheus to Automatically Scale WebLogic Clusters on Kubernetes](https://blogs.oracle.com/weblogicserver/using-prometheus-to-automatically-scale-weblogic-clusters-on-kubernetes-v5) by [Marina Kogan](https://blogs.oracle.com/author/9a4fe754-1cc2-4c64-95fc-360642b62927)
 - [Github Pages and Jekyll - A New Platform for LACNIC Labs](https://labs.lacnic.net/a-new-platform-for-lacniclabs/) by [Carlos Martínez Cagnazzo](https://twitter.com/carlosm3011)
 - [How to Deploy React Apps Using Webhooks and Integrating Slack on Ubuntu](https://www.alibabacloud.com/blog/how-to-deploy-react-apps-using-webhooks-and-integrating-slack-on-ubuntu_594116) by Arslan Ud Din Shafiq
 - [Private webhooks](https://tmertz.com/2018/01/private-webhooks/) by [Thomas](https://tmertz.com)
 - [Adventures in webhooks](https://medium.com/@draketech/adventures-in-webhooks-2d6584501c62) by [Drake](https://medium.com/@draketech)
 - [GitHub pro tips](http://notes.spencerlyon.com/2016/01/04/github-pro-tips/) by [Spencer Lyon](http://notes.spencerlyon.com/)
 - [XiaoMi Vacuum + Amazon Button = Dash Cleaning](https://www.instructables.com/id/XiaoMi-Vacuum-Amazon-Button-Dash-Cleaning/) by [c0mmensal](https://www.instructables.com/member/c0mmensal/)
 - [Set up Automated Deployments From Github With Webhook](https://maximorlov.com/automated-deployments-from-github-with-webhook/) by [Maxim Orlov](https://twitter.com/_maximization)
 - [Kick Me Now with Webhooks](https://freebsdfoundation.org/kick-me-now-with-webhooks/) By Dave Cottlehuber
 - VIDEO: [Gitlab CI/CD configuration using Docker and adnanh/webhook to deploy on VPS - Tutorial #1](https://www.youtube.com/watch?v=Qhn-lXjyrZA&feature=youtu.be) by [Yes! Let's Learn Software Engineering](https://www.youtube.com/channel/UCH4XJf2BZ_52fbf8fOBMF3w)
- [Automatically Updating My Zola Site Using a Webhook](https://osc.garden/blog/updating-site-with-webhook/) by [Óscar Fernández](https://osc.garden/)
 - ...
 - Want to add your own? Open an Issue or create a PR :-)
 
# Documentation
| Page | Contents |
| --- | --- |
| [Hook definition](docs/Hook-Definition.md) | All properties a hook can contain |
| [Hook rules](docs/Hook-Rules.md) | `and` / `or` / `not` / `match` trigger rules, HMAC and IP checks |
| [Referencing request values](docs/Referencing-Request-Values.md) | Using headers, query, payload and request values as arguments |
| [Templates](docs/Templates.md) | `-template` mode, `getenv`, `cat` and `credential` functions |
| [Webhook parameters](docs/Webhook-Parameters.md) | All command-line flags |
| [Systemd activation](docs/Systemd-Activation.md) | Socket activation under systemd |
| [Hook examples](docs/Hook-Examples.md) | Ready-made configurations for common providers |

# Development
```bash
go test ./...        # run the test suite
go test -race ./...  # run tests with the race detector
go vet ./...
```

Dependencies are vendored; after changing `go.mod`, run `go mod tidy && go mod vendor`. CI runs the tests on Go 1.26 and 1.27 across Linux, Windows and macOS, plus the race detector and [`govulncheck`](https://go.dev/doc/tutorial/govulncheck) on Linux. See [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## Community contributions
See the [webhook-contrib][wc] repository for a collection of tools and helpers related to [webhook][w] that have been contributed by the [webhook][w] community.

## Need help?
For problems with this repository, check its [existing issues](https://github.com/drsaluml/webhook/issues) or [open a new one](https://github.com/drsaluml/webhook/issues/new). For general questions about webhook, also see the [upstream issues](https://github.com/adnanh/webhook/issues).

# Support active development

## Sponsors
## <a href="https://www.digitalocean.com/?ref=webhook"><img src="http://www.hajdarevic.net/DO_Logo_Horizontal_Blue.png" alt="DigitalOcean" width="250"/></a>
[DigitalOcean](https://www.digitalocean.com/?ref=webhook) is a simple and robust cloud computing platform, designed for developers.


## <a href="https://www.browserstack.com/?ref=webhook"><img src="http://www.hajdarevic.net/browserstack.svg" alt="BrowserStack" width="250"/></a>
[BrowserStack](https://www.browserstack.com/?ref=webhook) is a cloud-based cross-browser testing tool that enables developers to test their websites across various browsers on different operating systems and mobile devices, without requiring users to install virtual machines, devices or emulators.

---

Support this project by becoming a sponsor. Your logo will show up here with a link to your website.

<a href="https://opencollective.com/webhook/sponsor/0/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/0/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/1/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/1/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/2/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/2/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/3/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/3/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/4/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/4/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/5/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/5/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/6/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/6/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/7/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/7/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/8/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/8/avatar.svg"></a>
<a href="https://opencollective.com/webhook/sponsor/9/website" target="_blank"><img src="https://opencollective.com/webhook/sponsor/9/avatar.svg"></a>

## By contributing

This project exists thanks to all the people who contribute. [Contribute!](CONTRIBUTING.md).
<a href="https://github.com/adnanh/webhook/graphs/contributors"><img src="https://opencollective.com/webhook/contributors.svg?width=890" /></a>

## By giving money

 - [OpenCollective Backer](https://opencollective.com/webhook#backer)
 - [OpenCollective Sponsor](https://opencollective.com/webhook#sponsor)
 - [PayPal](https://paypal.me/hookdoo)
 - [Patreon](https://www.patreon.com/webhook)

---

Thank you to all our backers!

<a href="https://opencollective.com/webhook#backers" target="_blank"><img src="https://opencollective.com/webhook/backers.svg?width=890"></a>

# License

The MIT License (MIT)

Copyright (c) 2015 Adnan Hajdarevic <adnanh@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.


[w]: https://github.com/drsaluml/webhook
[wc]: https://github.com/adnanh/webhook-contrib
[badge]: https://github.com/drsaluml/webhook/actions/workflows/build.yml/badge.svg
