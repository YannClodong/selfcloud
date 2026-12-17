# OIDC authentication

Configure these Viper keys before starting the backend:

- `oidc.provider_url`: trusted OIDC issuer URL.
- `oidc.client_id`: OAuth client ID.
- `oidc.client_secret`: client secret, if required by the provider.
- `oidc.redirect_url`: registered HTTPS callback URL ending in `/callback`.
- `oidc.scopes`: additional scopes; `openid` is always requested.
- `oidc.login_cookie_key`: a persistent, secret 32-byte random key encoded in
  standard Base64. Generate one with `openssl rand -base64 32` and supply it
  through a secret manager, not source control. All backend instances must use
  the same key; changing it invalidates pending logins.

The provider must support PKCE with S256 and reject reused authorization codes.
Login state, nonce, PKCE verifier and return path are encrypted in an
HttpOnly, Secure, SameSite=Lax cookie for up to 10 minutes. The backend does
not maintain a server-side replay cache; code reuse prevention relies on the
provider. The cookie is replaced by a new login attempt in the same browser.
HTTPS must terminate at a trusted local reverse proxy.
The `listen_host` setting defaults to `127.0.0.1`; set it explicitly when the
backend must accept connections from other interfaces.

## Development container

Open the repository with VS Code's **Dev Containers: Reopen in Container**.
The container includes Go and Node.js; Compose starts PostgreSQL and Keycloak.
The first PostgreSQL startup creates both databases. Existing volumes are not
reinitialized.

Before starting the backend, run the VS Code task **Database: migrate up** inside the devcontainer to
apply all pending migrations with go-migrate. It connects to the development
database using `PGPASSWORD` supplied by Compose and records applied versions
in `schema_migrations`.

The resources and graph migration upgrades existing cloud functions in place,
preserving their IDs as resource IDs. It requires unique project names within
each organization, resource names within each project, user emails, and
user/project pairs; resolve any existing duplicates before migrating. Rolling
this migration back removes graph data and resources other than cloud
functions, so back up the database before rolling back.
If an upgrade fails, go-migrate marks the version dirty; inspect the database
and resolve the cause before correcting the recorded version and retrying.

Run repository integration tests inside the devcontainer with
`go test ./selfcloud_backend/database/...`. They require PostgreSQL and
`PGPASSWORD`, and create and remove isolated temporary databases using the
project migrations.

Migration tests can use `MigrationTester.TestMigration` with before/after hooks
to prepare and check data across an upgrade and rollback. For expected
failures, `GetDbBeforeMigration` and `MigrateUp` provide the isolated prior
schema and the underlying migration error.

On the host, the initialization script creates `.devcontainer/.env` with
random local passwords and a cookie key. Keep this untracked file private and
do not use these development settings in production. To sign in to the
Keycloak admin console at <http://localhost:8080>, use `devadmin` and the
`KC_BOOTSTRAP_ADMIN_PASSWORD` value from that file. Create a user in the
`selfcloud` realm for testing.

Inside the devcontainer, start the backend with:

```sh
go run . -config .devcontainer/config.yaml
```

The development configuration listens on all container interfaces so the
backend is reachable from Windows at <http://localhost:3000>. Docker publishes
the port on the host's loopback interface only. Restart the backend after
changing its configuration.

`cors_allowed_origins` lists the exact frontend origins allowed to send
credentialed requests. It defaults to `http://localhost:5173`; the development
configuration also permits `http://localhost:5174` for forwarded ports. Add
the frontend's exact origin when using a different port.

In another terminal, run `npm ci` and `npm run dev` from `frontend`. The
backend, frontend and Keycloak ports are forwarded to localhost. Keycloak may
take a short time to start; wait for its console before starting the backend.
This HTTP-only localhost setup is for development; production requires HTTPS.
Login cookies use `Secure`, so browser testing requires localhost's secure-context
exception or a trusted HTTPS setup.

Adminer is available at <http://localhost:8081>. Connect to server `postgres`
with user `selfcloud`, database `selfcloud`, and the `POSTGRES_PASSWORD` value
from `.devcontainer/.env`.
