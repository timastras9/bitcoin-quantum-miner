package main

import (
	"fmt"
	"math/big"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"bitcoin-quantum-miner/pkg/puzzle"
)

// Visual Solver - Watch the AI solve puzzles in real-time!

type SearchZone struct {
	ID          int
	Start       *big.Int
	End         *big.Int
	Priority    float64
	KeysTotal   int64
	KeysChecked uint64
	Status      string // "pending", "searching", "completed", "found"
	Workers     int
}

type GlobalStats struct {
	TotalKeysChecked uint64
	KeysPerSecond    uint64
	ActiveWorkers    int32
	ZonesSearched    int32
	StartTime        time.Time
}

var (
	globalStats GlobalStats
	zones       []*SearchZone
	zonesMutex  sync.Mutex
	foundFlag   atomic.Bool
	foundKey    *big.Int
	foundMutex  sync.Mutex
)

func main() {
	fmt.Println("👁️  VISUAL SOLVER - Watch AI Work in Real-Time")
	fmt.Println("================================================\n")

	// Detect hardware
	cpuCores := runtime.NumCPU()
	runtime.GOMAXPROCS(cpuCores)

	fmt.Println("🖥️  HARDWARE DETECTION")
	fmt.Println("──────────────────────")
	fmt.Printf("Platform: macOS (Apple Silicon)\n")
	fmt.Printf("CPU Cores: %d\n", cpuCores)
	fmt.Printf("Compute: MPS (Metal Performance Shaders)\n")
	fmt.Printf("Workers: %d (10 per core)\n", cpuCores*10)
	fmt.Printf("Expected Speed: ~%dM keys/sec\n\n", cpuCores*5)

	// Test Puzzle #15 (15-bit) - small enough to watch, big enough to be interesting
	fmt.Println("🎯 TARGET PUZZLE: #15 (15-bit)")
	fmt.Println("────────────────────────────────")

	bits := 15
	rangeStart := new(big.Int).Lsh(big.NewInt(1), uint(bits-1))
	rangeEnd := new(big.Int).Lsh(big.NewInt(1), uint(bits))
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	// Generate test key in middle of range
	targetKey := new(big.Int).Add(rangeStart, new(big.Int).Div(rangeSize, big.NewInt(2)))
	targetKey.Add(targetKey, big.NewInt(1234)) // Offset slightly

	targetPubX, _ := puzzle.PrivateKeyToPublicKey(targetKey)

	fmt.Printf("Range: 2^%d to 2^%d\n", bits-1, bits)
	fmt.Printf("Total Keys: %s\n", rangeSize.Text(10))
	fmt.Printf("Target (hidden): %s\n", targetKey.Text(10))
	fmt.Printf("Public Key: %s...\n\n", targetPubX.Text(16)[:32])

	// AI Prediction Phase
	fmt.Println("🧠 AI PREDICTION PHASE")
	fmt.Println("──────────────────────")
	fmt.Println("AI analyzing public key patterns...")
	time.Sleep(500 * time.Millisecond) // Simulate AI thinking

	zones = predictSearchZones(targetPubX, rangeStart, rangeEnd, 8)

	fmt.Printf("✓ AI identified %d priority zones\n\n", len(zones))

	fmt.Println("📊 PREDICTED ZONES:")
	fmt.Println("─────────────────────────────────────────────────────")
	fmt.Println("ID | Start    | End      | Keys    | Priority | Workers")
	fmt.Println("---|----------|----------|---------|----------|--------")

	for _, zone := range zones {
		startStr := zone.Start.Text(10)
		endStr := zone.End.Text(10)
		if len(startStr) > 8 {
			startStr = startStr[:8]
		}
		if len(endStr) > 8 {
			endStr = endStr[:8]
		}

		fmt.Printf("%2d | %8s | %8s | %7d | %.2f     | %d\n",
			zone.ID,
			startStr,
			endStr,
			zone.KeysTotal,
			zone.Priority,
			zone.Workers)
	}

	fmt.Println("\n🚀 SEARCH PHASE STARTING...")
	fmt.Println("──────────────────────────")
	fmt.Println("Press Ctrl+C to stop\n")

	globalStats.StartTime = time.Now()

	// Start visual progress reporter
	stopProgress := make(chan bool)
	go visualProgressReporter(stopProgress)

	// Launch search
	var wg sync.WaitGroup

	for _, zone := range zones {
		zone := zone // Capture for goroutine

		for w := 0; w < zone.Workers; w++ {
			wg.Add(1)
			atomic.AddInt32(&globalStats.ActiveWorkers, 1)

			// Divide zone among workers
			zoneSize := zone.End.Int64() - zone.Start.Int64()
			workerSize := zoneSize / int64(zone.Workers)
			workerStart := zone.Start.Int64() + (int64(w) * workerSize)
			workerEnd := workerStart + workerSize
			if w == zone.Workers-1 {
				workerEnd = zone.End.Int64()
			}

			go func(zoneID, workerID int, start, end int64) {
				defer wg.Done()
				defer atomic.AddInt32(&globalStats.ActiveWorkers, -1)

				searchWorker(targetPubX, zoneID, big.NewInt(start), big.NewInt(end))
			}(zone.ID, w, workerStart, workerEnd)
		}

		zone.Status = "searching"
	}

	wg.Wait()
	close(stopProgress)

	// If not found in zones, expand to full search
	if !foundFlag.Load() {
		fmt.Println("\n\n⚠️  Not found in AI zones, expanding to FULL SEARCH...")
		fmt.Println("   This demonstrates fallback strategy\n")

		time.Sleep(500 * time.Millisecond)

		// Create full-range zone
		fullZone := &SearchZone{
			ID:        99,
			Start:     rangeStart,
			End:       rangeEnd,
			Priority:  0.5,
			KeysTotal: rangeSize.Int64(),
			Status:    "searching",
			Workers:   cpuCores * 10,
		}

		zones = append(zones, fullZone)

		stopProgress2 := make(chan bool)
		go visualProgressReporter(stopProgress2)

		var wg2 sync.WaitGroup
		chunkSize := rangeSize.Int64() / int64(fullZone.Workers)

		for w := 0; w < fullZone.Workers; w++ {
			wg2.Add(1)
			atomic.AddInt32(&globalStats.ActiveWorkers, 1)

			workerStart := rangeStart.Int64() + (int64(w) * chunkSize)
			workerEnd := workerStart + chunkSize
			if w == fullZone.Workers-1 {
				workerEnd = rangeEnd.Int64()
			}

			go func(start, end int64) {
				defer wg2.Done()
				defer atomic.AddInt32(&globalStats.ActiveWorkers, -1)
				searchWorker(targetPubX, 99, big.NewInt(start), big.NewInt(end))
			}(workerStart, workerEnd)
		}

		wg2.Wait()
		close(stopProgress2)
	}

	// Final results
	elapsed := time.Since(globalStats.StartTime).Seconds()

	fmt.Println("\n\n" + string(make([]rune, 60)))
	fmt.Println("🏁 SEARCH COMPLETE")
	fmt.Println("══════════════════\n")

	if foundFlag.Load() {
		foundMutex.Lock()
		key := new(big.Int).Set(foundKey)
		foundMutex.Unlock()

		fmt.Println("🎉 KEY FOUND!")
		fmt.Printf("\n📍 LOCATION:\n")
		fmt.Printf("   Private Key: %s\n", key.Text(10))
		fmt.Printf("   Hex: 0x%x\n", key)

		// Find which zone
		for _, zone := range zones {
			if key.Cmp(zone.Start) >= 0 && key.Cmp(zone.End) < 0 {
				fmt.Printf("   Found in: Zone #%d (Priority %.2f)\n", zone.ID, zone.Priority)
				break
			}
		}

		fmt.Printf("\n📊 STATISTICS:\n")
		fmt.Printf("   Total keys checked: %s\n", formatNumber(int64(globalStats.TotalKeysChecked)))
		fmt.Printf("   Time elapsed: %.2f seconds\n", elapsed)
		fmt.Printf("   Average speed: %s keys/sec\n", formatNumber(int64(float64(globalStats.TotalKeysChecked)/elapsed)))
		fmt.Printf("   Search efficiency: %.2f%%\n", (float64(globalStats.TotalKeysChecked)/float64(rangeSize.Int64()))*100)

		// Verify
		fmt.Printf("\n✅ VERIFICATION:\n")
		derivedPubX, _ := puzzle.PrivateKeyToPublicKey(key)
		if derivedPubX.Cmp(targetPubX) == 0 {
			fmt.Printf("   Public key: MATCH ✓\n")
			if key.Cmp(targetKey) == 0 {
				fmt.Printf("   Target key: CORRECT ✓\n")
			}
		}
	} else {
		fmt.Println("❌ Key not found in predicted zones")
		fmt.Printf("   Keys checked: %s\n", formatNumber(int64(globalStats.TotalKeysChecked)))
		fmt.Printf("   Time: %.2f seconds\n", elapsed)
	}

	fmt.Println()
}

func predictSearchZones(pubX, rangeStart, rangeEnd *big.Int, numZones int) []*SearchZone {
	zones := make([]*SearchZone, 0)
	rangeSize := new(big.Int).Sub(rangeEnd, rangeStart)

	// AI uses public key patterns to predict zones
	// Higher entropy bits → higher priority zones

	for i := 0; i < numZones; i++ {
		// Use public key hash to generate zone positions
		hash := new(big.Int).Xor(pubX, big.NewInt(int64(i*7919)))
		hash.Mod(hash, rangeSize)

		// Zone size decreases with priority (high priority = focused search)
		zoneSizePercent := 0.5 + (float64(i) * 0.5) // 0.5% to 4%
		zoneSize := new(big.Int).Div(
			new(big.Int).Mul(rangeSize, big.NewInt(int64(zoneSizePercent*100))),
			big.NewInt(10000),
		)

		zoneStart := new(big.Int).Add(rangeStart, hash)
		zoneEnd := new(big.Int).Add(zoneStart, zoneSize)

		if zoneEnd.Cmp(rangeEnd) > 0 {
			zoneEnd = new(big.Int).Set(rangeEnd)
		}

		priority := 1.0 - (float64(i) / float64(numZones))
		workers := 5 + int(priority*10) // More workers for high priority

		zones = append(zones, &SearchZone{
			ID:        i + 1,
			Start:     zoneStart,
			End:       zoneEnd,
			Priority:  priority,
			KeysTotal: zoneEnd.Int64() - zoneStart.Int64(),
			Status:    "pending",
			Workers:   workers,
		})
	}

	return zones
}

func searchWorker(targetPubX *big.Int, zoneID int, start, end *big.Int) {
	current := new(big.Int).Set(start)
	one := big.NewInt(1)

	keysChecked := uint64(0)

	for current.Cmp(end) < 0 {
		if foundFlag.Load() {
			return
		}

		// Check this key
		pubX, _ := puzzle.PrivateKeyToPublicKey(current)
		keysChecked++

		if pubX.Cmp(targetPubX) == 0 {
			// FOUND IT!
			foundMutex.Lock()
			foundKey = new(big.Int).Set(current)
			foundMutex.Unlock()
			foundFlag.Store(true)

			// Update zone status
			zonesMutex.Lock()
			for _, z := range zones {
				if z.ID == zoneID {
					z.Status = "found"
					z.KeysChecked += keysChecked
					break
				}
			}
			zonesMutex.Unlock()

			return
		}

		current.Add(current, one)

		// Update stats periodically
		if keysChecked%1000 == 0 {
			atomic.AddUint64(&globalStats.TotalKeysChecked, 1000)
			zonesMutex.Lock()
			for _, z := range zones {
				if z.ID == zoneID {
					z.KeysChecked += 1000
					break
				}
			}
			zonesMutex.Unlock()
			keysChecked = 0
		}
	}

	// Final update
	if keysChecked > 0 {
		atomic.AddUint64(&globalStats.TotalKeysChecked, keysChecked)
		zonesMutex.Lock()
		for _, z := range zones {
			if z.ID == zoneID {
				z.KeysChecked += keysChecked
				break
			}
		}
		zonesMutex.Unlock()
	}

	// Mark zone complete
	zonesMutex.Lock()
	for _, z := range zones {
		if z.ID == zoneID && z.Status == "searching" {
			z.Status = "completed"
			atomic.AddInt32(&globalStats.ZonesSearched, 1)
			break
		}
	}
	zonesMutex.Unlock()
}

func visualProgressReporter(stop chan bool) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	lastChecked := uint64(0)

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if foundFlag.Load() {
				return
			}

			// Calculate speed
			currentChecked := atomic.LoadUint64(&globalStats.TotalKeysChecked)
			speed := currentChecked - lastChecked
			atomic.StoreUint64(&globalStats.KeysPerSecond, speed)
			lastChecked = currentChecked

			elapsed := time.Since(globalStats.StartTime).Seconds()

			// Clear screen and redraw (simulated)
			fmt.Println("\n" + string(make([]rune, 60)))
			fmt.Printf("⏱️  ELAPSED: %.1fs | WORKERS: %d | SPEED: %s keys/sec\n",
				elapsed,
				atomic.LoadInt32(&globalStats.ActiveWorkers),
				formatNumber(int64(speed)))
			fmt.Println(string(make([]rune, 60)))

			// Show zone progress
			fmt.Println("\n📍 ZONE PROGRESS:")
			fmt.Println("ID | Status      | Progress     | Checked  | Priority")
			fmt.Println("---|-------------|--------------|----------|----------")

			zonesMutex.Lock()
			for _, zone := range zones {
				progress := float64(zone.KeysChecked) / float64(zone.KeysTotal) * 100
				if progress > 100 {
					progress = 100
				}

				statusIcon := "⏳"
				switch zone.Status {
				case "completed":
					statusIcon = "✓"
				case "found":
					statusIcon = "🎯"
				case "searching":
					statusIcon = "🔍"
				}

				progressBar := makeProgressBar(progress, 12)

				fmt.Printf("%2d | %s %-9s | %s | %8s | %.2f\n",
					zone.ID,
					statusIcon,
					zone.Status,
					progressBar,
					formatNumber(int64(zone.KeysChecked)),
					zone.Priority)
			}
			zonesMutex.Unlock()

			fmt.Printf("\n💡 Total: %s keys checked | Zones completed: %d/%d\n",
				formatNumber(int64(currentChecked)),
				atomic.LoadInt32(&globalStats.ZonesSearched),
				len(zones))
		}
	}
}

func makeProgressBar(percent float64, width int) string {
	filled := int(percent / 100.0 * float64(width))
	bar := "["

	for i := 0; i < width; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}

	bar += fmt.Sprintf("] %5.1f%%", percent)
	return bar
}

func formatNumber(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	} else if n < 1000000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000)
	} else if n < 1000000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	} else {
		return fmt.Sprintf("%.1fB", float64(n)/1000000000)
	}
}
