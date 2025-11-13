#!/bin/bash

echo "🚀 Setting up Metal GPU Kangaroo Solver"
echo "═══════════════════════════════════════════════════════"

# Step 1: Switch to full Xcode
echo "📍 Step 1: Switching to full Xcode.app..."
sudo xcode-select --switch /Applications/Xcode.app/Contents/Developer

# Verify Metal compiler is available
echo "🔍 Verifying Metal compiler..."
xcrun --find metal
if [ $? -ne 0 ]; then
    echo "❌ Metal compiler not found. Make sure Xcode is fully installed."
    exit 1
fi

echo "✅ Metal compiler found!"
echo ""

# Step 2: Build Metal Kangaroo
echo "📍 Step 2: Building Metal Kangaroo..."
cd metal-kangaroo

# Clean previous builds
make clean

# Build (compile shaders + host code)
make

if [ $? -eq 0 ]; then
    echo ""
    echo "╔═══════════════════════════════════════════════════════════╗"
    echo "║  ✅ GPU KANGAROO SOLVER BUILT SUCCESSFULLY! ✅           ║"
    echo "╚═══════════════════════════════════════════════════════════╝"
    echo ""
    echo "🎯 Next steps:"
    echo "   1. Test: cd metal-kangaroo && ./build/metal_kangaroo"
    echo "   2. Expected: 50M-200M+ jumps/sec on M4 Pro GPU"
    echo "   3. Compare: Current CPU = 1.34M jumps/sec"
    echo ""
    echo "🚀 GPU should be 50-150x faster!"
else
    echo "❌ Build failed. Check errors above."
    exit 1
fi
