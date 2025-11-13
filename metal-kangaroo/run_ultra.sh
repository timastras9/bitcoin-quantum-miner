#!/bin/bash
# Run ULTRA Metal Kangaroo with 16,384 parallel kangaroos

cd "$(dirname "$0")"

echo "🚀 ULTRA METAL KANGAROO - Puzzle 135"
echo "===================================================="
echo "Kangaroos: 16,384 (4x more than before!)"
echo "Target: Puzzle 135 (13.5 BTC / $608K)"
echo "GPU: M4 Pro with Metal acceleration"
echo "===================================================="
echo ""

cd build
./metal_kangaroo_optimized
