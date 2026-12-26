#!/bin/bash

file_env() {
	local var="$1"
	local fileVar="${var}_FILE"
	local def="${2:-}"
	if [ "${!var:-}" ] && [ "${!fileVar:-}" ]; then
		printf >&2 'error: both %s and %s are set (but are exclusive)\n' "$var" "$fileVar"
		exit 1
	fi
	local val="$def"
	if [ "${!var:-}" ]; then
		val="${!var}"
	elif [ "${!fileVar:-}" ]; then
		val="$(< "${!fileVar}")"
	fi
	export "$var"="$val"
	unset "$fileVar"
}

file_env "WAKAPI_PASSWORD_SALT"
file_env "WAKAPI_DB_PASSWORD"
file_env "WAKAPI_MAIL_SMTP_PASS"
file_env "WAKAPI_SUBSCRIPTIONS_STRIPE_SECRET_KEY"
file_env "WAKAPI_SUBSCRIPTIONS_STRIPE_ENDPOINT_SECRET"

if [ "$#" -eq 0 ]; then
  set -- serve
fi

if [ -z "${WAKAPI_DB_DSN:-}" ] && [ -n "${WAKAPI_DB_HOST:-}" ]; then
  echo "Waiting for PostgreSQL"
  exec ./wait-for-it.sh -h "$WAKAPI_DB_HOST" -p "${WAKAPI_DB_PORT:-5432}" -s -t 60 -- ./wakana "$@"
fi

exec ./wakana "$@"
