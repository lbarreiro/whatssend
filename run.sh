#!/bin/bash

set -e

echo "==> Parar WhatsSend"
pkill -x whatssend 2>/dev/null || true

echo
echo "==> Compilar"
go build -o whatssend ./cmd/whatssend

echo
echo "==> Arrancar"
nohup ./whatssend >/tmp/whatssend.log 2>&1 &

sleep 1

echo
echo "Processo:"
pgrep -a whatssend || true

echo
echo "Últimas linhas do log:"
tail -10 /tmp/whatssend.log
