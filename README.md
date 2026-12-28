<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="frontend/public/white-logo.png">
    <img src=".github/assets/black-logo.png" alt="Wakana" width="400">
  </picture>
</p>

<!-- <p align="center">
  <img src="https://badges.fw-web.space/github/license/muety/wakapi">
  <a href="https://liberapay.com/muety/"><img src="https://badges.fw-web.space/liberapay/receives/muety.svg?logo=liberapay"></a>
  <img src="https://wakana.io/api/badge/n1try/interval:any/project:wakapi?label=wakapi">
  <img src="https://badges.fw-web.space/github/languages/code-size/muety/wakapi">
  <a href="https://goreportcard.com/report/github.com/muety/wakapi"><img src="https://goreportcard.com/badge/github.com/muety/wakapi"></a>
  <a href="https://sonarcloud.io/dashboard?id=muety_wakapi"><img src="https://sonarcloud.io/api/project_badges/measure?project=muety_wakapi&metric=ncloc"></a>
</p> -->

<h3 align="center">A Self-hosted WakaTime alternative.</h3>

<!-- <div align="center">
  <h3>
    <a href="https://wakana.io">Website</a>
    <span> | </span>
    <a href="#-features">Features</a>
    <span> | </span>
    <a href="#%EF%B8%8F-how-to-use">How to use</a>
    <span> | </span>
    <a href="https://github.com/jemiluv8/wakana/issues">Issues</a>
    <span> | </span>
    <a href="https://github.com/jemiluv8">Contact</a>
  </h3>
</div> -->

<p align="center">
  <img src="frontend/src/docs/screenshots/home.png" alt="Wakana homepage">
</p>

Installation instructions can be found below and in the [Wakana.io](https://wakana.io).

## 🚀 Features

- ✅ Free and open-source
- ✅ Built by developers for developers
- ✅ Statistics for projects, languages, editors, hosts and operating systems
- ✅ Badges
- ✅ Weekly E-Mail reports
- ✅ REST API
- ✅ Partially compatible with WakaTime
- ✅ WakaTime integration
- ✅ Support for Prometheus exports
- ✅ Lightning fast
- ✅ Self-hosted

## ⌨️ How to use?

There are different options for how to use Wakana, ranging from our hosted cloud service to self-hosting it. Regardless
of which option choose, you will always have to do the [client setup](#-client-setup) in addition.

### ☁️ Option 1: Use [wakana.io](https://wakana.io)

If you want to try out a free, hosted cloud service, all you need to do is create an account and then set up your
client-side tooling (see below).

### 🐳 Option 3: Run with Docker Compose

The included [Compose file](compose.yml) runs Wakana and PostgreSQL. Set
`WAKAPI_DB_PASSWORD` and `WAKAPI_SMTP_PASS` in the
environment before running these commands.

```bash
docker compose build wakapi
docker compose up -d db
docker compose run --rm wakapi migrate --all --config /app/config.default.yml
docker compose run --rm wakapi migrate-jobs --config /app/config.default.yml
docker compose up -d wakapi
```

### 🧑‍💻 Option 4: Compile and run from source

Create a PostgreSQL database and role for Wakana. Copy `config.default.yml` to
`wakana.yml` and configure the database connection before running the migrations.

```bash
go build -o wakana .
cp config.default.yml wakana.yml
# Edit wakana.yml before continuing.
./wakana migrate --all --config wakana.yml
./wakana migrate-jobs --config wakana.yml
./wakana serve --config wakana.yml
```

### 💻 Client setup

Wakana relies on the open-source [WakaTime](https://github.com/wakatime/wakatime-cli) client tools. In order to collect
statistics for Wakana, you need to set them up.

1. **Set up WakaTime** for your specific IDE or editor. Please refer to the
   respective [plugin guide](https://wakatime.com/plugins)
2. **Edit your local `~/.wakatime.cfg`** file as follows.

```ini
[settings]

# Your Wakana server URL or 'https://wakana.io/api' when using the cloud server
api_url = http://localhost:3000/api

# Your Wakana API key (get it from the web interface after having created an account)
api_key = 406fe41f-6d69-4183-a4cc-121e0c524c2b
```

## 🔧 Configuration options

You can specify configuration options either via a config file (default: `config.yml`, customizable through the `-c`
argument) or via environment variables. Here is an overview of all options.

| YAML key / Env. variable                                                     | Default                                          | Description                                                                                                                                                                     |
| ---------------------------------------------------------------------------- | ------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `env` /<br>`ENVIRONMENT`                                                     | `dev`                                            | Whether to use development- or production settings                                                                                                                              |
| `app.leaderboard_scope` /<br>`WAKAPI_LEADERBOARD_SCOPE`                      | `7_days`                                         | Aggregation interval for public leaderboard (see [here](https://github.com/muety/wakapi/blob/7d156cd3edeb93af2997bd95f12933b0aabef0c9/config/config.go#L71) for allowed values) |
| `app.heartbeat_max_age /`<br>`WAKAPI_HEARTBEAT_MAX_AGE`                      | `4320h`                                          | Maximum acceptable age of a heartbeat (see [`ParseDuration`](https://pkg.go.dev/time#ParseDuration))                                                                            |
| `app.custom_languages`                                                       | -                                                | Map from file endings to language names                                                                                                                                         |
| `app.avatar_url_template` /<br>`WAKAPI_AVATAR_URL_TEMPLATE`                  | (see [`config.default.yml`](config.default.yml)) | URL template for external user avatar images (e.g. from [Dicebear](https://dicebear.com) or [Gravatar](https://gravatar.com))                                                   |
| `app.date_format` /<br>`WAKAPI_DATE_FORMAT`                                  | `Mon, 02 Jan 2006`                               | Go time format strings to format human-readable date (see [`Time.Format`](https://pkg.go.dev/time#Time.Format))                                                                 |
| `app.datetime_format` /<br>`WAKAPI_DATETIME_FORMAT`                          | `Mon, 02 Jan 2006 15:04`                         | Go time format strings to format human-readable datetime (see [`Time.Format`](https://pkg.go.dev/time#Time.Format))                                                             |
| `server.port` /<br> `WAKAPI_PORT`                                            | `3000`                                           | Port to listen on                                                                                                                                                               |
| `server.listen_ipv4` /<br> `WAKAPI_LISTEN_IPV4`                              | `127.0.0.1`                                      | IPv4 network address to listen on (set to `'-'` to disable IPv4)                                                                                                                |
| `server.listen_ipv6` /<br> `WAKAPI_LISTEN_IPV6`                              | `::1`                                            | IPv6 network address to listen on (set to `'-'` to disable IPv6)                                                                                                                |
| `server.listen_socket` /<br> `WAKAPI_LISTEN_SOCKET`                          | -                                                | UNIX socket to listen on (set to `'-'` to disable UNIX socket)                                                                                                                  |
| `server.listen_socket_mode` /<br> `WAKAPI_LISTEN_SOCKET_MODE`                | `0666`                                           | Permission mode to create UNIX socket with                                                                                                                                      |
| `server.timeout_sec` /<br> `WAKAPI_TIMEOUT_SEC`                              | `30`                                             | Request timeout in seconds                                                                                                                                                      |
| `server.tls_cert_path`                          | -                                                | Path of SSL server certificate (leave blank to not use HTTPS)                                                                                                                   |
| `server.tls_key_path`                            | -                                                | Path of SSL server private key (leave blank to not use HTTPS)                                                                                                                   |
| `server.base_path` /<br> `WAKAPI_BASE_PATH`                                  | `/`                                              | Web base path (change when running behind a proxy under a sub-path)                                                                                                             |
| `server.frontend_uri` /<br> `FRONTEND_URI` | - | Public frontend URL for links, avatars and OAuth callbacks (for example, `https://app.example.com`). Required for organization invitation emails. |
| `security.trusted_header_auth` /<br> `WAKAPI_TRUSTED_HEADER_AUTH`            | `false`                                          | Whether to enable trusted header authentication for reverse proxies (see [#534](https://github.com/muety/wakapi/issues/534)). **Use with caution!**                             |
| `security.trusted_header_auth_key` /<br> `WAKAPI_TRUSTED_HEADER_AUTH_KEY`    | `Remote-User`                                    | Header field for trusted header authentication. **Caution:** proxy must be configured to strip this header from client requests!                                                |
| `security.trust_reverse_proxy_ips` /<br> `WAKAPI_TRUST_REVERSE_PROXY_IPS`    | -                                                | Comma-separated list of IPv4 or IPv6 addresses or CIDRs of reverse proxies to trust to handle authentication (e.g. `172.17.0.1`, `192.168.0.0/24`, `[::1]`).                    |
| `db.host` /<br> `WAKAPI_DB_HOST`                                             | `localhost`                                                | Database host                                                                                                                                                                   |
| `db.port` /<br> `WAKAPI_DB_PORT`                                             | `5432`                                                | Database port                                                                                                                                                                   |
| `db.user` /<br> `WAKAPI_DB_USER`                                             | `wakapi`                                                | Database user                                                                                                                                                                   |
| `db.password` /<br> `WAKAPI_DB_PASSWORD`                                     | -                                                | Database password                                                                                                                                                               |
| `db.name` /<br> `WAKAPI_DB_NAME`                                             | `wakapi`                                   | Database name                                                                                                                                                                   |
| `db.DSN` /<br> `WAKAPI_DB_DSN` | - | PostgreSQL connection string. Overrides the individual connection settings. |
| `db.max_conn` /<br> `WAKAPI_DB_MAX_CONNECTIONS`                              | `2`                                              | Maximum number of database connections                                                                                                                                          |
| `db.ssl` /<br> `WAKAPI_DB_SSL`                                               | `false`                                          | Require TLS when using individual database connection settings                                                                                           |
| `db.automigrate_fail_silently` /<br> `WAKAPI_DB_AUTOMIGRATE_FAIL_SILENTLY`   | `false`                                          | Whether to ignore schema migration failures                                                                                                               |
| `mail.enabled` /<br> `WAKAPI_MAIL_ENABLED`                                   | `true`                                           | Whether to allow Wakana to send e-mail (e.g. for login codes)                                                                                                               |
| `mail.sender` /<br> `WAKAPI_MAIL_SENDER`                                     | `Wakana <noreply@wakana.io>`                     | Default sender address for outgoing mails                                                                                                                                       |
| `mail.provider` /<br> `WAKAPI_MAIL_PROVIDER`                                 | `smtp`                                           | Implementation to use for sending mails (one of [`smtp`])                                                                                                                       |
| `mail.smtp.host` /<br> `WAKAPI_MAIL_SMTP_HOST`                               | -                                                | SMTP server address for sending mail (if using `smtp` mail provider)                                                                                                            |
| `mail.smtp.port` /<br> `WAKAPI_MAIL_SMTP_PORT`                               | -                                                | SMTP server port (usually 465)                                                                                                                                                  |
| `mail.smtp.username` /<br> `WAKAPI_MAIL_SMTP_USER`                           | -                                                | SMTP server authentication username                                                                                                                                             |
| `mail.smtp.password` /<br> `WAKAPI_MAIL_SMTP_PASS`                           | -                                                | SMTP server authentication password                                                                                                                                             |
| `mail.smtp.tls` /<br> `WAKAPI_MAIL_SMTP_TLS`                                 | `false`                                          | Whether the SMTP server requires TLS encryption (`false` for STARTTLS or no encryption)                                                                                         |
| `mail.smtp.skip_verify` /<br> `WAKAPI_MAIL_SMTP_SKIP_VERIFY`                 | `false`                                          | Whether to allow invalid or self-signed certificates for TLS-encrypted SMTP                                                                                                     |
| `enable_pprof` /<br> `WAKAPI_ENABLE_PPROF`                                   | `false`                                          | Whether to expose [pprof](https://pkg.go.dev/runtime/pprof) profiling data as an endpoint for debugging                                                                         |

### PostgreSQL

PostgreSQL is required for self-hosted Wakana. The API, migration commands, and
River jobs use the same configured database. The local Compose setup uses
PostgreSQL 17.

## 🔐 Authentication

Wakana supports different types of user authentication.

- **Cookie:** Set `set_cookie: true` in the JSON body of `POST /api/v1/auth/otp/create` to opt in. On successful
  `POST /api/v1/auth/otp/verify`, the API sets an encrypted, HTTP-only `wakapi_auth` cookie for subsequent requests.
- **API key:**
  - **Via header:** This method is inspired
    by [WakaTime's auth. mechanism](https://wakatime.com/developers/#authentication) and is the common way to
    authenticate against API endpoints. Users set the `Authorization` header to `Basic <BASE64_TOKEN>`, where the
    latter part corresponds to your base64-hashed API key.
  - **Vis query param:** Alternatively, users can also pass their plain API key as a query parameter (
    e.g. `?api_key=86648d74-19c5-452b-ba01-fb3ec70d4c2f`) in the URL with every request.
- **Trusted header:** This mechanism allows to delegate authentication to a **reverse proxy** (e.g. for SSO), that
  Wakana will then trust blindly. See [#534](https://github.com/muety/wakapi/issues/534) for details.
  - Must be enabled via `trusted_header_auth` and configuring `trust_reverse_proxy_ip` in the config
  - Warning: This type of authentication is quite prone to misconfiguration. Make sure that your reverse proxy
    properly strips relevant headers from client requests.

### WakaTime integration

Wakana plays well together with [WakaTime](https://wakatime.com). For one thing, you can **forward heartbeats** from
Wakana to WakaTime to effectively use both services simultaneously. In addition, there is the option to **import
historic data** from WakaTime for consistency between both services. Both features can be enabled in the _Integrations_
section of your Wakana instance's settings page.

## 📦 Data Export

You can export your coding activity from Wakana to CSV in the form of raw heartbeats. While there is no way to
accomplish this directly through the web UI, we provide an easy-to-use Python [script](scripts/download_heartbeats.py)
instead.

```bash
$ pip install requests tqdm
$ python scripts/download_heartbeats.py --api_key API_KEY [--url URL] [--from FROM] [--to TO] [--output OUTPUT]
```

<details>

<summary>Example</summary>

```bash
python scripts/download_heartbeats.py --api_key 04648d14-15c9-432b-b901-dbeec70d4eaf \
  --url https://wakana.io/api \
  --from 2023-01-01 \
  --to 2023-01-31 \
  --output wakapi_export.csv
```

</details>

## 🧪 Tests

### Unit tests

Unit tests are supposed to test business logic on a fine-grained level. They are implemented as part of the application,
using Go's [testing](https://pkg.go.dev/testing?utm_source=godoc) package
alongside [stretchr/testify](https://pkg.go.dev/github.com/stretchr/testify).

#### How to run

```bash
$ CGO_ENABLED=0 go test `go list ./... | grep -v 'github.com/muety/wakapi/scripts'` -json -coverprofile=coverage/coverage.out ./... -run ./...
```

### API end-to-end tests

The Go suite starts Wakana with an in-memory PGlite database and checks API startup, rejection of retired password endpoints, and email OTP login over HTTP. Run it from the repository root.

```sh
npm ci --prefix testing/e2e
go test -tags=e2e -count=1 -v ./testing/e2e
```

Run `make test` to run the suite and generate the HTML coverage report. See the [E2E setup guide](testing/e2e/README.md) for prerequisites and focused test commands.

## ❔ FAQs

Since Wakana heavily relies on the concepts provided by WakaTime, [their FAQs](https://wakatime.com/faq) largely apply
to Wakana as well. You might find answers there.

<details>
<summary><b>What data are sent to Wakana?</b></summary>

<ul>
  <li>File names</li>
  <li>Project names</li>
  <li>Editor names</li>
  <li>Your computer's host name</li>
  <li>Timestamps for every action you take in your editor</li>
  <li>...</li>
</ul>

See the related [WakaTime FAQ section](https://wakatime.com/faq#data-collected) for details.

If you host Wakana yourself, you have control over all your data. However, if you use our webservice and are concerned
about privacy, you can also [exclude or obfuscate](https://wakatime.com/faq#exclude-paths) certain file- or project
names.

</details>

<details>
<summary><b>What happens if I'm offline?</b></summary>

All data are cached locally on your machine and sent in batches once you're online again.

</details>

<details>
<summary><b>How does Wakana compare to WakaTime?</b></summary>

Wakana is a small subset of WakaTime and has a lot less features. Cool WakaTime features, that are missing Wakana,
include:

<ul>
  <li><a href="https://wakatime.com/share/embed">Embeddable Charts</a></li>
  <li>Team- / Organization Support</li>
  <li>Additional Integrations (with GitLab, etc.)</li>
  <li>Richer API</li>
</ul>

WakaTime is worth the price. However, if you only need basic statistics and like to keep sovereignty over your data, you
might want to go with Wakana.

</details>

<details>
<summary><b>How are durations calculated?</b></summary>

Inferring a measure for your coding time from heartbeats works the same as in WakaTime.
Heartbeats that occur within <a href="https://wakatime.com/faq#timeout">timeout intervals</a>,
are considered part of a single session.

</details>

## 👏 Support

Coding in open source is my passion and I would love to do it on a full-time basis and make a living from it one day. So
if you like this project, please consider supporting it 🙂. You can donate either
through [buying me a coffee](https://buymeacoffee.com/jemiluv8) or becoming a GitHub sponsor. Every little donation is highly
appreciated and boosts my motivation to keep improving Wakana!

## 🙏 Thanks

I highly appreciate the efforts of **[@alanhamlett](https://github.com/alanhamlett)** and the WakaTime team and am
thankful for their software being open source. Also **[@muety](https://github.com/muety)** whose project I forked
to get this started.

## 📓 License

MIT @ [Jemilu Mohammed](https://github.com/jemiluv8)
