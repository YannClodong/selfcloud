#!/bin/sh
set -eu
templateRealm() {
  mkdir -p .devcontainer/keycloak-import
  cp .devcontainer/realm.json .devcontainer/keycloak-import/selfcloud-realm.json
  sed -i "s/{{KC_CLIENT_SECRET}}/$KC_CLIENT_SECRET/" .devcontainer/keycloak-import/selfcloud-realm.json
}

env_file=".devcontainer/.env"
if [ -e "$env_file" ]; then
  . "$env_file"
  templateRealm
  exit 0  
fi

umask 077
postgres_password="$(openssl rand -hex 24)"
keycloak_password="$(openssl rand -hex 24)"
cookie_key="$(openssl rand -base64 32)"
client_secret="$(openssl rand -hex 24)"
tmp_file="$(mktemp .devcontainer/.env.XXXXXX)"
trap 'rm -f "$tmp_file"' EXIT HUP INT TERM
cat > "$tmp_file" <<EOF
POSTGRES_PASSWORD=$postgres_password
KC_BOOTSTRAP_ADMIN_PASSWORD=$keycloak_password
SELFCLOUD_COOKIE_KEY=$cookie_key
KC_CLIENT_SECRET=$client_secret
SELFCLOUD_OIDC_CLIENT_SECRET=$client_secret
VITE_API_URL=http://localhost:3000
EOF

mv "$tmp_file" "$env_file"

. "$env_file"
templateRealm