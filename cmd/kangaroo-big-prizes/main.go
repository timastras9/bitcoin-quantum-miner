package main

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

type DP struct {
	X        *big.Int
	Distance *big.Int
	IsTame   bool
	StartK   *big.Int
}

var (
	dpMap      = make(map[string]*DP)
	dpMutex    sync.RWMutex
	totalJumps uint64
	dpBits     = 20 // Higher bits for bigger puzzles
)

// Big puzzles with exposed public keys!
var bigPuzzles = []struct {
	num     int
	addr    string
	pubKeyX string
	prefix  byte // 0x02 for even Y, 0x03 for odd Y
	prize   float64
}{
	{
		num:     135,
		addr:    "16RGFo6hjq9ym6Pj7N5H7L1NR1rVPJyw2v",
		pubKeyX: "145D2611C823A396EF6712CE0F712F09B9B4F3135E3E0AA3230FB9B6D08D1E16",
		prefix:  0x02, // Even Y coordinate
		prize:   13.5,
	},
	{
		num:     140,
		addr:    "1QKBaU6WAeycb3DbKbLBkX7vJiaS8r42Xo",
		pubKeyX: "1F6A332D3C5C4F2DE2378C012F429CD109BA07D69690C6C701B6BB87860D6640",
		prefix:  0x03, // Odd Y coordinate
		prize:   14.0,
	},
	{
		num:     145,
		addr:    "19GpszRNUej5yYqxXoLnbZWKew3KdVLkXg",
		pubKeyX: "AFDDA497369E219A2C1C369954A930E4D3740968E5E4352475BCFFCE3140DAE5",
		prefix:  0x03, // Odd Y coordinate
		prize:   14.5,
	},
}

func jumpSize(x *big.Int) *big.Int {
	hash := sha256.Sum256(x.Bytes())
	val := new(big.Int).SetBytes(hash[:4])
	jumpBits := val.Mod(val, big.NewInt(24)).Uint64() + 1
	return new(big.Int).Lsh(big.NewInt(1), uint(jumpBits))
}

func isDistinguished(x *big.Int) bool {
	mask := new(big.Int).Lsh(big.NewInt(1), uint(dpBits))
	mask.Sub(mask, big.NewInt(1))
	return new(big.Int).And(x, mask).Sign() == 0
}

func tameKangaroo(startK, rangeEnd *big.Int, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	k := new(big.Int).Set(startK)
	distance := big.NewInt(0)
	px, _ := puzzle.PrivateKeyToPublicKey(k)

	for !stopFlag.Load() {
		jump := jumpSize(px)
		k.Add(k, jump)
		distance.Add(distance, jump)

		if k.Cmp(rangeEnd) >= 0 {
			return
		}

		px, _ = puzzle.PrivateKeyToPublicKey(k)
		atomic.AddUint64(&totalJumps, 1)

		if isDistinguished(px) {
			key := px.Text(16)
			dpMutex.Lock()
			if existing, found := dpMap[key]; found {
				if !existing.IsTame {
					// Collision!
					privateKey := new(big.Int).Set(startK)
					privateKey.Add(privateKey, distance)
					privateKey.Sub(privateKey, existing.Distance)

					dpMutex.Unlock()
					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
				dpMap[key] = &DP{
					X:        new(big.Int).Set(px),
					Distance: new(big.Int).Set(distance),
					IsTame:   true,
					StartK:   new(big.Int).Set(startK),
				}
			}
			dpMutex.Unlock()
		}
	}
}

func wildKangaroo(targetX, targetY *big.Int, resultChan chan *big.Int, stopFlag *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	px := new(big.Int).Set(targetX)
	py := new(big.Int).Set(targetY)
	distance := big.NewInt(0)

	for !stopFlag.Load() {
		jump := jumpSize(px)
		distance.Add(distance, jump)

		jumpX, jumpY := puzzle.PrivateKeyToPublicKey(jump)
		px, py = puzzle.AddPoints(px, py, jumpX, jumpY)
		atomic.AddUint64(&totalJumps, 1)

		if isDistinguished(px) {
			key := px.Text(16)
			dpMutex.Lock()
			if existing, found := dpMap[key]; found {
				if existing.IsTame {
					// Collision!
					privateKey := new(big.Int).Set(existing.StartK)
					privateKey.Add(privateKey, existing.Distance)
					privateKey.Sub(privateKey, distance)

					dpMutex.Unlock()
					stopFlag.Store(true)
					resultChan <- privateKey
					return
				}
			} else {
				dpMap[key] = &DP{
					X:        new(big.Int).Set(px),
					Distance: new(big.Int).Set(distance),
					IsTame:   false,
				}
			}
			dpMutex.Unlock()
		}
	}
}

func solveBigPuzzle(puzzleNum int, addr, pubKeyX string, prefix byte, prize float64) {
	fmt.Printf("\n🦘 POLLARD'S KANGAROO - BIG PUZZLE!\n")
	fmt.Printf("═══════════════════════════════════════════════════════\n")
	fmt.Printf("🎯 Puzzle #%d\n", puzzleNum)
	fmt.Printf("📍 Address: %s\n", addr)
	fmt.Printf("💰 Prize: %.1f BTC (~$%.0fK USD)\n", prize, prize*45)

	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(puzzleNum))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	fmt.Printf("🔍 Range: 2^%d to 2^%d\n", puzzleNum-1, puzzleNum)
	fmt.Printf("📊 Range size: %s\n", rangeSize.String())

	sqrt := new(big.Float).Sqrt(new(big.Float).SetInt(rangeSize))
	expected, _ := sqrt.Uint64()
	fmt.Printf("⚡ Expected jumps: ~%d (√n)\n", expected)
	fmt.Printf("🦘 Distinguished point bits: %d\n", dpBits)
	fmt.Printf("═══════════════════════════════════════════════════════\n\n")

	// Decompress public key from X coordinate and prefix
	targetX, targetY, err := puzzle.DecompressPublicKey(pubKeyX, prefix)
	if err != nil {
		fmt.Printf("❌ Error decompressing public key: %v\n", err)
		return
	}
	fmt.Printf("✅ Public key decompressed successfully\n")
	fmt.Printf("📍 Target X: %064x\n", targetX)
	fmt.Printf("📍 Target Y: %064x\n\n", targetY)

	resultChan := make(chan *big.Int, 1)
	var stopFlag atomic.Bool
	var wg sync.WaitGroup

	// Launch tame kangaroos
	numTame := runtime.NumCPU()
	step := new(big.Int).Div(rangeSize, big.NewInt(int64(numTame)))

	fmt.Printf("🚀 Launching %d tame kangaroos...\n", numTame)
	for i := 0; i < numTame; i++ {
		wg.Add(1)
		startK := new(big.Int).Mul(step, big.NewInt(int64(i)))
		startK.Add(startK, rangeStart)
		go tameKangaroo(startK, rangeEnd, resultChan, &stopFlag, &wg)
	}

	// Launch wild kangaroo
	fmt.Printf("🌟 Launching wild kangaroo from target...\n\n")
	wg.Add(1)
	go wildKangaroo(targetX, targetY, resultChan, &stopFlag, &wg)

	// Progress reporter
	startTime := time.Now()
	ticker := time.NewTicker(30 * time.Second)
	logFile, _ := os.OpenFile(fmt.Sprintf("puzzle_%d_kangaroo.log", puzzleNum), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

	go func() {
		for !stopFlag.Load() {
			<-ticker.C
			jumps := atomic.LoadUint64(&totalJumps)
			elapsed := time.Since(startTime)
			rate := float64(jumps) / elapsed.Seconds()

			dpMutex.RLock()
			dps := len(dpMap)
			dpMutex.RUnlock()

			msg := fmt.Sprintf("🦘 [Puzzle #%d] Jumps: %d | DPs: %d | %.0f jumps/sec | %s\n",
				puzzleNum, jumps, dps, rate, elapsed.Round(time.Second))
			fmt.Print(msg)
			if logFile != nil {
				logFile.WriteString(time.Now().Format("2006-01-02 15:04:05") + " " + msg)
			}
		}
	}()

	// Wait for result
	privateKey := <-resultChan
	stopFlag.Store(true)
	ticker.Stop()
	wg.Wait()
	if logFile != nil {
		logFile.Close()
	}

	elapsed := time.Since(startTime)
	totalJumpsVal := atomic.LoadUint64(&totalJumps)

	// Verify
	pubX, pubY := puzzle.PrivateKeyToPublicKey(privateKey)
	foundAddr := puzzle.PublicKeyToAddress(pubX, pubY, true)

	if foundAddr == addr {
		fmt.Printf("\n╔═══════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║  🎉🎉🎉 PUZZLE #%d SOLVED! %.1f BTC! 🎉🎉🎉           ║\n", puzzleNum, prize)
		fmt.Printf("╚═══════════════════════════════════════════════════════════╝\n\n")
		fmt.Printf("🔑 Private Key (HEX): %064x\n", privateKey)
		fmt.Printf("🔑 Private Key (DEC): %s\n\n", privateKey.String())
		fmt.Printf("📍 Public Key X: %064x\n", pubX)
		fmt.Printf("📍 Public Key Y: %064x\n\n", pubY)
		fmt.Printf("💰 Address: %s\n", foundAddr)
		fmt.Printf("💰 Prize: %.1f BTC (~$%.0fK USD)\n\n", prize, prize*45)
		fmt.Printf("⏱️  Total Jumps: %d\n", totalJumpsVal)
		fmt.Printf("⏱️  Time: %s\n", elapsed)
		fmt.Printf("🚀 Performance: %.0f jumps/sec\n\n", float64(totalJumpsVal)/elapsed.Seconds())

		// Save
		f, _ := os.OpenFile("BIG_PRIZES_FOUND.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		defer f.Close()
		f.WriteString(fmt.Sprintf("\n=== PUZZLE #%d SOLVED (Pollard's Kangaroo) ===\n", puzzleNum))
		f.WriteString(fmt.Sprintf("Private Key (HEX): %064x\n", privateKey))
		f.WriteString(fmt.Sprintf("Private Key (DEC): %s\n", privateKey.String()))
		f.WriteString(fmt.Sprintf("Address: %s\n", foundAddr))
		f.WriteString(fmt.Sprintf("Prize: %.1f BTC (~$%.0fK USD)\n", prize, prize*45))
		f.WriteString(fmt.Sprintf("Jumps: %d | Time: %s\n", totalJumpsVal, elapsed))
		f.WriteString("===========================================\n")

		fmt.Printf("✅ WINNER! Details saved to BIG_PRIZES_FOUND.txt\n")
		fmt.Printf("📋 IMPORT THIS KEY TO CLAIM YOUR %.1f BTC!\n\n", prize)
	}
}

func main() {
	fmt.Println("🦘 BIG BITCOIN PRIZES - Pollard's Kangaroo Hunt")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Printf("🖥️  CPU Cores: %d\n", runtime.NumCPU())
	fmt.Println("🎯 Target: Puzzles 135, 140, 145")
	fmt.Println("💰 Total Potential: 42 BTC (~$1.89M USD)")
	fmt.Println("✅ PUBLIC KEYS AVAILABLE - True Pollard's Kangaroo!")
	fmt.Println("📝 Winners logged to: BIG_PRIZES_FOUND.txt")
	fmt.Println("📊 Progress logs: puzzle_XXX_kangaroo.log")
	fmt.Println("═══════════════════════════════════════════════════════")

	runtime.GOMAXPROCS(runtime.NumCPU())

	for _, p := range bigPuzzles {
		dpMap = make(map[string]*DP)
		atomic.StoreUint64(&totalJumps, 0)

		solveBigPuzzle(p.num, p.addr, p.pubKeyX, p.prefix, p.prize)

		fmt.Println("\n⏸️  Moving to next puzzle...")
		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n🏁 All big puzzles processed!")
}
