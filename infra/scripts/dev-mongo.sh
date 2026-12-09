#!/usr/bin/env bash
# Starts a local single-node MongoDB replica set for development.
# Data lives in .data/mongo at the repository root.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
mkdir -p "$root/.data/mongo"

if ! mongosh --quiet --eval 'db.runCommand({ ping: 1 }).ok' >/dev/null 2>&1; then
  mongod --replSet rs0 --dbpath "$root/.data/mongo" --port 27017 --bind_ip 127.0.0.1 \
    --fork --logpath "$root/.data/mongod.log"
fi

mongosh --quiet --eval 'try { rs.status().ok } catch (e) { rs.initiate({ _id: "rs0", members: [{ _id: 0, host: "127.0.0.1:27017" }] }).ok }'
echo "MongoDB is running: mongodb://127.0.0.1:27017/?replicaSet=rs0"
