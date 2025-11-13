#!/bin/bash
# Monitor all running solvers

echo "🔍 ACTIVE BITCOIN PUZZLE SOLVERS"
echo "=================================="
echo ""

# Check Puzzle 135 (GPU Metal)
if ps aux | grep "metal_kangaroo_optimized" | grep -v grep > /dev/null; then
    echo "✅ Puzzle 135 (GPU Metal): RUNNING"
    ps aux | grep "metal_kangaroo_optimized" | grep -v grep | awk '{print "   PID: "$2", CPU: "$3"%, MEM: "$4"%, Runtime: "$10}'
    if [ -f /Users/tim/bitcoin-quantum-miner/metal-kangaroo/puzzle_135_optimized.log ]; then
        echo "   Latest:"
        tail -3 /Users/tim/bitcoin-quantum-miner/metal-kangaroo/puzzle_135_optimized.log | sed 's/^/   /'
    fi
else
    echo "❌ Puzzle 135: NOT RUNNING"
fi

echo ""

# Check Puzzle 66 (CPU)
if ps aux | grep "puzzle_66_solver" | grep -v grep > /dev/null; then
    echo "✅ Puzzle 66 (CPU): RUNNING"
    ps aux | grep "puzzle_66_solver" | grep -v grep | awk '{print "   PID: "$2", CPU: "$3"%, MEM: "$4"%, Runtime: "$10}'
    if [ -f /Users/tim/bitcoin-quantum-miner/puzzle_66.log ]; then
        echo "   Latest:"
        tail -3 /Users/tim/bitcoin-quantum-miner/puzzle_66.log | sed 's/^/   /'
    fi
else
    echo "❌ Puzzle 66: NOT RUNNING"
fi

echo ""
echo "📊 System Resources:"
echo "   CPU Usage: $(ps aux | awk '{sum+=$3} END {print sum"%"}')"
echo "   Memory: $(vm_stat | grep "Pages active" | awk '{print $3}')"
