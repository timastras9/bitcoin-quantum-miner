#!/bin/bash

echo "🤖 Setting up AI-Guided Bitcoin Puzzle Solver"
echo "════════════════════════════════════════════════════════"
echo ""

# Check Python version
python3 --version

echo ""
echo "📦 Installing MLX (Apple Silicon optimized ML framework)..."
pip3 install mlx mlx-nn mlx-optimizers numpy

echo ""
echo "✅ Installation complete!"
echo ""
echo "🧪 Testing MLX..."
python3 << 'EOF'
import mlx.core as mx
import numpy as np

print(f"MLX version: {mx.__version__}")
print(f"MLX device: {mx.default_device()}")

# Quick test
x = mx.array([1.0, 2.0, 3.0])
y = mx.array([4.0, 5.0, 6.0])
z = x + y
print(f"Test computation: {x} + {y} = {z}")
print("✅ MLX working on M4 Pro!")
EOF

echo ""
echo "════════════════════════════════════════════════════════"
echo "✅ Ready to train AI model!"
echo ""
echo "Next steps:"
echo "  cd /Users/tim/bitcoin-quantum-miner/ai-kangaroo"
echo "  python3 train_jump_predictor.py"
