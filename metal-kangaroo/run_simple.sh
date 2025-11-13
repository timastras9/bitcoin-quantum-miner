#!/bin/bash
# Simple runner - shows output directly in terminal

cd "$(dirname "$0")/build"

echo "🚀 Starting ULTRA Metal Kangaroo"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Kangaroos: 16,384 parallel workers"
echo "Target: Puzzle 135 (13.5 BTC)"
echo "GPU: M4 Pro Metal"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "Running... (Press Ctrl+C to stop)"
echo ""

./metal_kangaroo_optimized
