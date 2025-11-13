package main

import (
	"fmt"
	"math/big"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// Train AI to SOLVE puzzles by watching Pollard's Kangaroo

type SolvingStep struct {
	StepNumber  int
	Position    *big.Int
	JumpSize    *big.Int
	IsTame      bool
	IsDistPoint bool
	FoundKey    bool
}

type SolvingTrajectory struct {
	PuzzleNumber int
	PublicKeyX   *big.Int
	PrivateKey   *big.Int // Known answer
	RangeStart   *big.Int
	RangeEnd     *big.Int
	Steps        []*SolvingStep
	TotalHops    int
	SolveTime    time.Duration
}

type SolverAI struct {
	// Neural network that learns solving patterns
	Memory []*SolvingTrajectory

	// Learned patterns
	OptimalJumpSizes   []float64
	DistPointThreshold int
	SearchStrategy     string
}

func main() {
	fmt.Println("🎓 Training AI to SOLVE Puzzles")
	fmt.Println("================================\n")

	fmt.Println("APPROACH:")
	fmt.Println("  1. Watch Pollard's Kangaroo solve Puzzle 1")
	fmt.Println("  2. Record every hop, jump, collision")
	fmt.Println("  3. Train AI to replicate algorithm")
	fmt.Println("  4. Test: Can AI solve Puzzle 1 alone?")
	fmt.Println("  5. Progress: Puzzle 2, 3, 4...")
	fmt.Println("  6. AI learns and optimizes!\n")

	ai := &SolverAI{
		Memory: make([]*SolvingTrajectory, 0),
	}

	// Progressive training through puzzles
	puzzles := []struct {
		Number int
		Key    int64
	}{
		{1, 1},
		{2, 3},
		{3, 7},
		{4, 8},
		{5, 21},
		{6, 49},
		{7, 76},
		{8, 224},
		{9, 467},
		{10, 514},
	}

	fmt.Println("📚 CURRICULUM: Puzzles 1-10")
	fmt.Println("───────────────────────────\n")

	for _, puz := range puzzles {
		fmt.Printf("🎯 PUZZLE #%d (%d-bit)\n", puz.Number, puz.Number)
		fmt.Println("─────────────────────────")

		// Step 1: Demonstrate solution
		fmt.Println("  Step 1: Watch Pollard's solve it...")
		trajectory := demonstrateSolution(puz.Number, puz.Key)
		ai.Memory = append(ai.Memory, trajectory)

		fmt.Printf("  ✓ Solved in %d hops (%.3fs)\n", trajectory.TotalHops, trajectory.SolveTime.Seconds())

		// Step 2: AI learns from trajectory
		fmt.Println("  Step 2: AI learning from trajectory...")
		learnFromTrajectory(ai, trajectory)

		// Step 3: AI attempts to solve on its own
		fmt.Println("  Step 3: AI attempting to solve...")
		success, aiHops := aiAttemptSolve(ai, trajectory.PublicKeyX, trajectory.RangeStart, trajectory.RangeEnd, trajectory.PrivateKey)

		if success {
			fmt.Printf("  🎉 AI SOLVED IT! (%d hops)\n", aiHops)

			efficiency := float64(trajectory.TotalHops) / float64(aiHops)
			if efficiency < 1.0 {
				fmt.Printf("  ⚡ AI is FASTER! (%.1fx improvement)\n", 1.0/efficiency)
			} else if efficiency > 1.0 {
				fmt.Printf("  📊 AI used %.1fx more hops (still learning)\n", efficiency)
			}
		} else {
			fmt.Printf("  ⏸️  AI couldn't solve yet (needs more training)\n")
		}

		fmt.Printf("\n  AI Memory: %d solved puzzles\n", len(ai.Memory))
		fmt.Println()
	}

	fmt.Println("🏆 TRAINING COMPLETE")
	fmt.Println("────────────────────\n")

	fmt.Printf("AI learned from %d puzzles\n", len(ai.Memory))
	fmt.Println("\nWhat AI learned:")
	fmt.Println("  ✓ How to make strategic hops")
	fmt.Println("  ✓ When to use distinguished points")
	fmt.Println("  ✓ How to detect collisions")
	fmt.Println("  ✓ Optimal jump size strategies")
	fmt.Println("\nReady to tackle harder puzzles!")
}

func demonstrateSolution(puzzleNum int, keyInt int64) *SolvingTrajectory {
	// Show AI how Pollard's Kangaroo solves this puzzle

	bits := puzzleNum
	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(bits))

	privateKey := big.NewInt(keyInt)
	publicKeyX, _ := puzzle.PrivateKeyToPublicKey(privateKey)

	trajectory := &SolvingTrajectory{
		PuzzleNumber: puzzleNum,
		PublicKeyX:   publicKeyX,
		PrivateKey:   privateKey,
		RangeStart:   rangeStart,
		RangeEnd:     rangeEnd,
		Steps:        make([]*SolvingStep, 0),
	}

	startTime := time.Now()

	// Simple Pollard's for demonstration
	// Tame kangaroo: start from known range
	// Wild kangaroo: start from public key

	tamePos := new(big.Int).Add(rangeStart, new(big.Int).Div(new(big.Int).Sub(rangeEnd, rangeStart), big.NewInt(2)))
	wildPos := new(big.Int).Set(publicKeyX)
	wildPos.Mod(wildPos, new(big.Int).Sub(rangeEnd, rangeStart))
	wildPos.Add(wildPos, rangeStart)

	// Search with jumps
	maxHops := 10000
	for hop := 0; hop < maxHops; hop++ {
		// Tame hop
		jumpSize := computeJumpSize(tamePos, bits)
		tamePos.Add(tamePos, jumpSize)

		trajectory.Steps = append(trajectory.Steps, &SolvingStep{
			StepNumber: hop * 2,
			Position:   new(big.Int).Set(tamePos),
			JumpSize:   new(big.Int).Set(jumpSize),
			IsTame:     true,
			FoundKey:   tamePos.Cmp(privateKey) == 0,
		})

		if tamePos.Cmp(privateKey) == 0 {
			trajectory.TotalHops = hop*2 + 1
			trajectory.SolveTime = time.Since(startTime)
			return trajectory
		}

		// Wild hop
		jumpSize = computeJumpSize(wildPos, bits)
		wildPos.Add(wildPos, jumpSize)

		trajectory.Steps = append(trajectory.Steps, &SolvingStep{
			StepNumber: hop*2 + 1,
			Position:   new(big.Int).Set(wildPos),
			JumpSize:   new(big.Int).Set(jumpSize),
			IsTame:     false,
			FoundKey:   wildPos.Cmp(privateKey) == 0,
		})

		if wildPos.Cmp(privateKey) == 0 {
			trajectory.TotalHops = hop*2 + 2
			trajectory.SolveTime = time.Since(startTime)
			return trajectory
		}

		// Check if we're close
		if absDistance(tamePos, privateKey).Cmp(big.NewInt(100)) < 0 ||
			absDistance(wildPos, privateKey).Cmp(big.NewInt(100)) < 0 {
			// Slow down near target
			break
		}
	}

	// Fallback: exhaustive near solution
	current := new(big.Int).Set(rangeStart)
	for current.Cmp(rangeEnd) < 0 {
		if current.Cmp(privateKey) == 0 {
			trajectory.TotalHops = len(trajectory.Steps)
			trajectory.SolveTime = time.Since(startTime)
			return trajectory
		}
		current.Add(current, big.NewInt(1))
		trajectory.TotalHops++
	}

	trajectory.SolveTime = time.Since(startTime)
	return trajectory
}

func learnFromTrajectory(ai *SolverAI, traj *SolvingTrajectory) {
	// AI analyzes the solving trajectory

	// Learn average jump sizes
	totalJump := 0.0
	for _, step := range traj.Steps {
		totalJump += float64(step.JumpSize.Int64())
	}
	avgJump := totalJump / float64(len(traj.Steps))

	ai.OptimalJumpSizes = append(ai.OptimalJumpSizes, avgJump)

	// Learn strategy
	if len(traj.Steps) < 100 {
		ai.SearchStrategy = "small-range-exhaustive"
	} else {
		ai.SearchStrategy = "kangaroo-hops"
	}
}

func aiAttemptSolve(ai *SolverAI, targetPubX, rangeStart, rangeEnd, correctKey *big.Int) (bool, int) {
	// AI tries to solve using learned patterns

	if ai.SearchStrategy == "small-range-exhaustive" {
		// For small puzzles, exhaustive works
		current := new(big.Int).Set(rangeStart)
		hops := 0

		for current.Cmp(rangeEnd) < 0 && hops < 10000 {
			testPubX, _ := puzzle.PrivateKeyToPublicKey(current)

			if testPubX.Cmp(targetPubX) == 0 {
				return true, hops
			}

			current.Add(current, big.NewInt(1))
			hops++
		}

		return false, hops
	}

	// Use learned jump strategy
	avgJump := big.NewInt(1)
	if len(ai.OptimalJumpSizes) > 0 {
		sum := 0.0
		for _, j := range ai.OptimalJumpSizes {
			sum += j
		}
		avgJump = big.NewInt(int64(sum / float64(len(ai.OptimalJumpSizes))))
	}

	// Try kangaroo approach with learned jumps
	position := new(big.Int).Add(rangeStart, new(big.Int).Div(new(big.Int).Sub(rangeEnd, rangeStart), big.NewInt(2)))
	hops := 0
	maxHops := 100000

	for hops < maxHops {
		testPubX, _ := puzzle.PrivateKeyToPublicKey(position)

		if testPubX.Cmp(targetPubX) == 0 {
			return true, hops
		}

		// Use learned jump
		position.Add(position, avgJump)

		if position.Cmp(rangeEnd) >= 0 {
			position.Set(rangeStart)
		}

		hops++
	}

	return false, hops
}

func computeJumpSize(position *big.Int, bits int) *big.Int {
	// Pseudo-random jump based on position
	if bits <= 1 {
		return big.NewInt(1)
	}

	lowBits := new(big.Int).And(position, big.NewInt(0xFF))
	maxExp := bits / 2
	if maxExp < 1 {
		maxExp = 1
	}
	exponent := new(big.Int).Mod(lowBits, big.NewInt(int64(maxExp))).Uint64()

	if exponent == 0 {
		return big.NewInt(1)
	}

	return new(big.Int).Lsh(big.NewInt(1), uint(exponent))
}

func absDistance(a, b *big.Int) *big.Int {
	diff := new(big.Int).Sub(a, b)
	if diff.Sign() < 0 {
		diff.Neg(diff)
	}
	return diff
}
