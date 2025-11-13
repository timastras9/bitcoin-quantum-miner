package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

func main() {
	fmt.Println("🏁 KANGAROO PERFORMANCE BENCHMARK")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Println()

	// Kill any existing kangaroo processes
	exec.Command("killall", "kangaroo_ultra").Run()
	time.Sleep(2 * time.Second)

	// Start ultra-optimized kangaroo in background
	fmt.Println("🚀 Starting ULTRA-OPTIMIZED kangaroo on Puzzle 135...")
	cmd := exec.Command("/tmp/kangaroo_ultra")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		fmt.Printf("Error starting: %v\n", err)
		return
	}

	fmt.Printf("✅ Ultra-optimized kangaroo running (PID: %d)\n", cmd.Process.Pid)
	fmt.Println()
	fmt.Println("📊 Watch performance in real-time:")
	fmt.Println("   tail -f puzzle_135_ultra_optimized.log")
	fmt.Println()
	fmt.Println("💡 Compare with current optimized version:")
	fmt.Println("   tail -f optimized_kangaroo.log")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	// Wait for process
	cmd.Wait()
}
