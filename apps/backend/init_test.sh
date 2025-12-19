#!/bin/bash
if [ ! -f "apps/backend/encore.app" ]; then
  echo "FAIL: Encore app not initialized"
  exit 1
fi
echo "PASS"
