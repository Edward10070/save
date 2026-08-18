#!/usr/bin/env bash
set -euo pipefail

broker="${KAFKA_BROKER:-kafka:9092}"
topics=(
  "market.raw"
  "market.normalized"
  "account.events"
  "chain.events"
  "infra.events"
  "risk.signals"
  "incident.events"
  "notification.jobs"
  "im.events"
  "im.commands"
  "audit.events"
  "deadletter.events"
)

for topic in "${topics[@]}"; do
  /opt/kafka/bin/kafka-topics.sh \
    --bootstrap-server "${broker}" \
    --create --if-not-exists \
    --topic "${topic}" \
    --partitions 6 \
    --replication-factor 1
done
