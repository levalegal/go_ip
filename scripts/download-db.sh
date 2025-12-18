#!/bin/bash

# Скрипт для скачивания MaxMind баз данных

set -e

MAXMIND_LICENSE_KEY="${MAXMIND_LICENSE_KEY:-}"
DB_DIR="${DB_DIR:-./data}"

if [ -z "$MAXMIND_LICENSE_KEY" ]; then
    echo "Error: MAXMIND_LICENSE_KEY is not set"
    echo "Get your license key from: https://www.maxmind.com/en/accounts/current/license-key"
    echo "Usage: MAXMIND_LICENSE_KEY=your_key ./scripts/download-db.sh"
    exit 1
fi

echo "Downloading MaxMind databases..."
mkdir -p "$DB_DIR"

# Скачивание GeoLite2-City
echo "Downloading GeoLite2-City..."
curl -L -o /tmp/GeoLite2-City.tar.gz \
    "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-City&license_key=${MAXMIND_LICENSE_KEY}&suffix=tar.gz"

tar -xz -f /tmp/GeoLite2-City.tar.gz -C "$DB_DIR" --strip-components=1 --wildcards "*.mmdb"
mv "$DB_DIR"/GeoLite2-City*.mmdb "$DB_DIR/GeoLite2-City.mmdb" 2>/dev/null || true

# Скачивание GeoLite2-ASN
echo "Downloading GeoLite2-ASN..."
curl -L -o /tmp/GeoLite2-ASN.tar.gz \
    "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-ASN&license_key=${MAXMIND_LICENSE_KEY}&suffix=tar.gz"

tar -xz -f /tmp/GeoLite2-ASN.tar.gz -C "$DB_DIR" --strip-components=1 --wildcards "*.mmdb"
mv "$DB_DIR"/GeoLite2-ASN*.mmdb "$DB_DIR/GeoLite2-ASN.mmdb" 2>/dev/null || true

# Очистка
rm -f /tmp/GeoLite2-*.tar.gz

echo "Databases downloaded successfully!"
ls -lh "$DB_DIR"/*.mmdb

