# AI-Guided Bitcoin Puzzle Search Strategy

## Overview
Combine neural networks + reinforcement learning + GPU acceleration to intelligently search the SECP256K1 keyspace for Bitcoin puzzle solutions.

## Architecture

### 1. Neural Network Jump Predictor
```
Input: [current_x, current_y, distance_traveled, dp_history, target_x]
Hidden: Dense(512) -> ReLU -> Dense(256) -> ReLU -> Dense(128)
Output: [optimal_jump_size, direction_bias]
```

**Goal**: Learn which jump sizes are most effective given current position

### 2. Reinforcement Learning Search Agent
```
State Space:
- Current position (x, y coordinates)
- Distance from start
- Number of DPs found
- Proximity to target
- Jump history (last 10 jumps)

Action Space:
- Jump size: [2^4, 2^5, ..., 2^27]
- Direction: [forward, backward, random]

Reward Function:
- +1000 for finding target key
- +10 for finding distinguished point
- +1 for exploring new region
- -1 for revisiting same region
```

### 3. Pattern Recognition from Solved Puzzles

Train on 130+ solved puzzles to identify:
- Bit patterns in private keys
- Public key coordinate relationships
- Statistical anomalies
- Clustering patterns

### 4. M4 Pro Hardware Utilization

```
┌─────────────────────────────────────┐
│  M4 Pro Unified Architecture        │
├─────────────────────────────────────┤
│  Neural Engine (38 TOPS)            │
│  → RL Agent Decision Making         │
│  → Pattern Recognition              │
│  → Jump Prediction                  │
├─────────────────────────────────────┤
│  GPU (16 cores)                     │
│  → SECP256K1 EC Operations          │
│  → 4096 Parallel Kangaroos          │
│  → Distinguished Point Detection    │
├─────────────────────────────────────┤
│  Unified Memory (shared)            │
│  → Zero-copy between AI & Crypto    │
└─────────────────────────────────────┘
```

## Implementation Plan

### Phase 1: Data Collection & Training (Week 1)
- [ ] Extract features from 130+ solved puzzles
- [ ] Create synthetic training data
- [ ] Train jump prediction neural network
- [ ] Train RL agent in simulated environment

### Phase 2: Integration (Week 2)
- [ ] Create Metal shaders for NN inference
- [ ] Integrate RL agent with kangaroo solver
- [ ] Implement hybrid mode (AI + random)
- [ ] Add telemetry and metrics

### Phase 3: Optimization (Week 3)
- [ ] Profile AI overhead vs benefit
- [ ] Optimize inference speed
- [ ] Fine-tune reward function
- [ ] A/B test against baseline

## Expected Improvements

### Conservative Estimates:
- **10-100x** better search strategy (vs pure random)
- **2-5x** faster convergence on patterns
- **Better exploration** of promising keyspace regions

### Why This Works:
1. **Learned Heuristics**: NN learns what humans can't see
2. **Adaptive Search**: RL explores promising regions more
3. **Pattern Recognition**: Finds structure in "random" keys
4. **Hardware Synergy**: Neural Engine + GPU working together

## Benchmark Targets

| Puzzle | Current (Random) | Target (AI-Guided) | Improvement |
|--------|------------------|-------------------|-------------|
| 66     | 45 min           | 5-10 min          | 5-10x       |
| 70     | 12 hours         | 1-2 hours         | 6-12x       |
| 75     | 16 days          | 2-4 days          | 4-8x        |
| 80     | 512 days         | 50-100 days       | 5-10x       |

## Technologies

- **CoreML** - For on-device ML inference
- **MLX** - Apple's ML framework for Metal
- **PyTorch** - For training (export to CoreML)
- **Metal Performance Shaders** - For NN ops on GPU
- **Reinforcement Learning** - PPO or DQN algorithm

## Key Insights

1. **Not Breaking Crypto**: We're optimizing *search strategy*, not breaking SECP256K1
2. **Transfer Learning**: Patterns from solved puzzles → unsolved ones
3. **Exploration vs Exploitation**: RL balances trying new areas vs exploiting good areas
4. **Hardware Synergy**: M4 Pro designed for exactly this workload!

## Next Steps

1. Build training dataset from solved puzzles
2. Implement simple NN jump predictor
3. Test on small puzzle (66-70)
4. Measure improvement vs baseline
5. Scale up to larger puzzles
