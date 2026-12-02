#!/bin/sh
# This file is part of pi-appliance <https://github.com/gmoulard/pi-appliance>.
# Copyright (c) 2026 Guillaume Moulard.
#
# Licensed under the Creative Commons Attribution-NonCommercial-NoDerivatives
# 4.0 International License (CC BY-NC-ND 4.0), with the additional permissions
# of the LICENSE file at the root of the project: this file may be shared and
# integrated into another project unmodified, keeping this notice and a link to
# the project; modified versions may only be published to propose them to the
# official repository. Commercial use requires a separate licence from the
# author: guillaume@moulard.org.
#
# See <https://creativecommons.org/licenses/by-nc-nd/4.0/> and the LICENSE file.

set -eu

cd /var/www/html
: "${DATABASE_HOST:=db}" "${DATABASE_NAME:=raspisms}" "${DATABASE_USER:=raspisms}"
: "${DATABASE_PASSWORD:?}" "${APP_SECRET:?}" "${ADMIN_EMAIL:?}" "${ADMIN_PASSWORD:?}"
: "${PI_SMTP_HOST:=}" "${PI_SMTP_PORT:=25}" "${MAIL_FROM:=$ADMIN_EMAIL}"

quote() {
  printf '%s' "$1" | sed 's/[\&|]/\&/g'
}

sed -e "s|\$dir_path = '/raspisms';|\$dir_path = '';|" \
    -e "s|%APP_ENV%|prod|" \
    -e "s|%APP_SECRET%|$(quote "$APP_SECRET")|" \
    -e "s|%APP_URL_SHORTENER%|false|" \
    env.php.dist > env.php
sed -e "s|%APP_STATIC_HTTP_URL%||" \
    -e "s|%APP_DATABASE_HOST%|$(quote "$DATABASE_HOST")|" \
    -e "s|%APP_DATABASE_NAME%|$(quote "$DATABASE_NAME")|" \
    -e "s|%APP_DATABASE_USER%|$(quote "$DATABASE_USER")|" \
    -e "s|%APP_DATABASE_PASS%|$(quote "$DATABASE_PASSWORD")|" \
    -e "s|%APP_MAIL_SMTP_USER%||" -e "s|%APP_MAIL_SMTP_PASS%||" \
    -e "s|%APP_MAIL_SMTP_HOST%|$(quote "$PI_SMTP_HOST")|" \
    -e "s|%APP_MAIL_SMTP_TLS%|false|" \
    -e "s|%APP_MAIL_SMTP_PORT%|$(quote "$PI_SMTP_PORT")|" \
    -e "s|%APP_MAIL_FROM%|$(quote "$MAIL_FROM")|" \
    -e "s|%APP_URL_SHORTENER_[A-Z]*%||g" \
    -e "s|%APP_REDIS_[A-Z]*%||g" \
    env.prod.php.dist > env.prod.php
sed -e "s|%APP_DATABASE_HOST%|$(quote "$DATABASE_HOST")|" \
    -e "s|%APP_DATABASE_NAME%|$(quote "$DATABASE_NAME")|" \
    -e "s|%APP_DATABASE_USER%|$(quote "$DATABASE_USER")|" \
    -e "s|%APP_DATABASE_PASS%|$(quote "$DATABASE_PASSWORD")|" \
    phinx.yml.dist > phinx.yml
chown www-data:www-data env.php env.prod.php phinx.yml
chmod 640 env.php env.prod.php phinx.yml

until mariadb-admin ping --skip-ssl -h"$DATABASE_HOST" -u"$DATABASE_USER" -p"$DATABASE_PASSWORD" --silent; do
  sleep 2
done
php vendor/bin/phinx migrate --no-interaction
if ! php console.php controllers/internals/Console.php user_exists --email="$ADMIN_EMAIL"; then
  php console.php controllers/internals/Console.php create_update_user --email="$ADMIN_EMAIL" --password="$ADMIN_PASSWORD" --admin=1 >/dev/null
fi

rm -f /var/run/raspisms/*.pid
chown -R www-data:www-data data /var/run/raspisms /var/log/raspisms
su -s /bin/sh www-data -c 'php console.php controllers/internals/Console.php launcher' &

exec docker-php-entrypoint "$@"
