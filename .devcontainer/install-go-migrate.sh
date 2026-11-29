#!/bin/sh
set -eu

version=4.20.1
if [ -x /usr/local/bin/migrate ]; then
  installed_version=$(/usr/local/bin/migrate -version)
  if [ "$installed_version" = "$version" ] || [ "$installed_version" = "v$version" ]; then
    exit 0
  fi
fi

tmp_dir=$(mktemp -d)
trap 'rm -f "$tmp_dir/migrate.tar.gz" "$tmp_dir/migrate"; rmdir "$tmp_dir"' EXIT
trap 'exit 1' HUP INT TERM
curl -fsSL "https://github.com/golang-migrate/migrate/releases/download/v$version/migrate.linux-amd64.tar.gz" -o "$tmp_dir/migrate.tar.gz"
tar -xzf "$tmp_dir/migrate.tar.gz" -C "$tmp_dir" migrate
sudo -A install -m 755 "$tmp_dir/migrate" /usr/local/bin/migrate
