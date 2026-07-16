#!/bin/bash

set -e

BACKUP_DIR="$HOME/whatssend/restore/$(date +%Y%m%d-%H%M%S)"

mkdir -p "$BACKUP_DIR"

echo "A criar backup em:"
echo "  $BACKUP_DIR"
echo

cp -a "$HOME/whatssend/cmd"              "$BACKUP_DIR/" 2>/dev/null || true
cp -a "$HOME/whatssend/internal"         "$BACKUP_DIR/" 2>/dev/null || true
cp -a "$HOME/whatssend/web"              "$BACKUP_DIR/" 2>/dev/null || true
cp -a "$HOME/whatssend/config"           "$BACKUP_DIR/" 2>/dev/null || true

cp "$HOME/whatssend/go.mod"              "$BACKUP_DIR/" 2>/dev/null || true
cp "$HOME/whatssend/go.sum"              "$BACKUP_DIR/" 2>/dev/null || true
cp "$HOME/whatssend/docker-compose.yml"  "$BACKUP_DIR/" 2>/dev/null || true

echo "Backup concluído."
echo
echo "Restauro:"
echo "  cp -a $BACKUP_DIR/* $HOME/whatssend/"
