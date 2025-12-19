#!/bin/bash
if [ ! -f "apps/frontend/package.json" ]; then
    echo "FAIL: Frontend not initialized"
    exit 1
fi
echo "PASS"
