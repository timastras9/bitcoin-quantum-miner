#!/bin/bash

# Monitor GPU Kangaroo Solver for Puzzle 135

LOG_FILE="/Users/tim/bitcoin-quantum-miner/metal-kangaroo/puzzle_135_gpu.log"
PID_FILE="/Users/tim/bitcoin-quantum-miner/metal-kangaroo/gpu_solver.pid"

echo "🔍 GPU Kangaroo Solver Monitor"
echo "════════════════════════════════════════════"
echo ""

# Check if process is running
if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if ps -p $PID > /dev/null 2>&1; then
        echo "✅ Solver is RUNNING (PID: $PID)"

        # Get CPU and memory usage
        ps -p $PID -o %cpu,%mem,rss,etime | tail -1 | while read cpu mem rss time; do
            echo "📊 CPU Usage: ${cpu}%"
            echo "💾 Memory: ${mem}% ($(echo "scale=1; $rss/1024/1024" | bc) GB)"
            echo "⏱️  Runtime: $time"
        done
    else
        echo "❌ Solver stopped (PID $PID no longer exists)"
    fi
else
    echo "❌ No PID file found"
fi

echo ""
echo "📝 Last 20 lines of log:"
echo "════════════════════════════════════════════"
tail -20 "$LOG_FILE" 2>/dev/null || echo "No log file yet"

echo ""
echo "🎯 Puzzle 135 Details:"
echo "   Address: 16RGFo6hjq9ym6Pj7N5H7L1NR1rVPJyw2v"
echo "   Prize: 13.5 BTC (~$608K)"
echo "   Range: 2^134 to 2^135"
echo "   Expected: ~11M jumps/sec"
echo ""
echo "To stop: kill \$(cat $PID_FILE)"
