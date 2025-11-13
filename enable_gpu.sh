#!/bin/bash

echo "🎮 Enabling Metal GPU for Kangaroo Solver"
echo "════════════════════════════════════════════════"
echo ""

# Step 1: Switch to Xcode (requires sudo/password)
echo "📍 Step 1: Switching to Xcode.app (needs password)..."
sudo xcode-select --switch /Applications/Xcode.app/Contents/Developer

if [ $? -eq 0 ]; then
    echo "✅ Switched to Xcode!"
else
    echo "❌ Failed to switch. Try manually:"
    echo "   sudo xcode-select --switch /Applications/Xcode.app/Contents/Developer"
    exit 1
fi

echo ""

# Step 2: Download Metal Toolchain
echo "📍 Step 2: Downloading Metal Toolchain..."
xcodebuild -downloadComponent MetalToolchain

echo ""

# Step 3: Verify Metal works
echo "📍 Step 3: Verifying Metal compiler..."
xcrun metal --version

if [ $? -eq 0 ]; then
    echo ""
    echo "╔═══════════════════════════════════════════════════════╗"
    echo "║  ✅ METAL GPU READY! Building solver...              ║"
    echo "╚═══════════════════════════════════════════════════════╝"
    echo ""

    # Build GPU solver
    cd /Users/tim/bitcoin-quantum-miner/metal-kangaroo
    make clean
    make

    if [ $? -eq 0 ]; then
        echo ""
        echo "🎉 GPU KANGAROO SOLVER BUILT!"
        echo ""
        echo "Current CPU: 1.37M jumps/sec"
        echo "Expected GPU: 50-200M jumps/sec"
        echo ""
        echo "Run: cd metal-kangaroo && ./build/metal_kangaroo"
    fi
else
    echo "❌ Metal compiler not ready yet"
fi
