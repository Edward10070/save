#!/usr/bin/env sh
set -eu

base_url="${INFLUX_URL:-http://influxdb:8181}"

until curl -fsS "${base_url}/health" >/dev/null; do
  sleep 2
done

create_database() {
  name="$1"
  retention="$2"
  curl -sS -o /dev/null -w "%{http_code}" \
    -X POST "${base_url}/api/v3/configure/database" \
    -H 'Content-Type: application/json' \
    --data "{\"db\":\"${name}\",\"retention_period\":\"${retention}\"}" \
    | grep -E '^(200|201|409)$' >/dev/null
}

create_database nexus_market_hot 30d
create_database nexus_risk_hot 90d
create_database nexus_replay_meta 7d
