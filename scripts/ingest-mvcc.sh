#!/bin/sh
set -eu
payload=$(go run ./scripts/jsonquote knowledge/postgresql-mvcc.md | tr -d '\n')
curl -fsS -X POST http://127.0.0.1:8000/knowledge \
  -H 'Content-Type: application/json' \
  --data-binary "{\"title\":\"PostgreSQL MVCC\",\"type\":\"explanation\",\"category\":\"database\",\"tags\":[\"postgresql\",\"mvcc\",\"transactions\"],\"source\":\"Reviewed PostgreSQL behavior\",\"content\":${payload},\"verification_status\":\"verified\"}"
