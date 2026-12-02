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

FROM composer:2 AS composer

FROM php:8.4-apache-trixie

ARG RASPISMS_VERSION=v3.9.5

RUN apt-get update \
 && apt-get install -y --no-install-recommends git unzip libicu-dev libgmp-dev libzip-dev mariadb-client \
 && docker-php-ext-install pdo_mysql mysqli pcntl posix sysvmsg sysvsem sysvshm intl gmp bcmath zip \
 && a2enmod rewrite headers setenvif \
 && rm -rf /var/lib/apt/lists/*

COPY --from=composer /usr/bin/composer /usr/bin/composer

RUN git clone --depth 1 --branch "$RASPISMS_VERSION" https://github.com/RaspbianFrance/raspisms.git /tmp/raspisms \
 && rm -rf /var/www/html /tmp/raspisms/.git \
 && mv /tmp/raspisms /var/www/html \
 && cd /var/www/html \
 && composer config --no-interaction audit.ignore --json '["PKSA-ny8z-1rqf-8z42"]' \n && composer install --no-dev --no-interaction --no-progress --optimize-autoloader \
 && mkdir -p data/public /var/run/raspisms /var/log/raspisms \
 && chown -R www-data:www-data data /var/run/raspisms /var/log/raspisms \
 && echo 'SetEnvIf X-Forwarded-Proto "^https$" HTTPS=on' > /etc/apache2/conf-enabled/pi-appliance.conf \
 && printf '<Directory /var/www/html>\n  AllowOverride All\n</Directory>\n' >> /etc/apache2/conf-enabled/pi-appliance.conf

COPY --chmod=755 entrypoint.sh /usr/local/bin/pi-appliance-raspisms

VOLUME /var/www/html/data

ENTRYPOINT ["/usr/local/bin/pi-appliance-raspisms"]
CMD ["apache2-foreground"]
