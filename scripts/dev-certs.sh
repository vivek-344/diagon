#!/bin/sh
# Creates a local CA and one server certificate for development only.
set -eu

mkdir -p certs
cd certs

openssl req -x509 -newkey rsa:2048 -nodes -days 365 \
  -keyout ca.key -out ca.crt -subj "/CN=diagon-dev-ca"

openssl req -newkey rsa:2048 -nodes \
  -keyout server.key -out server.csr -subj "/CN=diagon-dev"

printf "subjectAltName=DNS:auth,DNS:gateway,DNS:localhost,IP:127.0.0.1\nextendedKeyUsage=serverAuth\n" > server.ext

openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial \
  -out server.crt -days 365 -extfile server.ext

rm server.csr server.ext

# The containers run as a non-root user and must be able to read these.
chmod 644 ca.crt server.crt server.key