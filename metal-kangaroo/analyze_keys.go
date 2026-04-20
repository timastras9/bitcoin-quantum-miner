package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"math/big"
	"os"
	"sort"
)

type KeyPair struct {
	PrivateKey *big.Int
	Hash160    *big.Int
	Sum        *big.Int
	Diff       *big.Int
	PublicX    *big.Int
	PublicY    *big.Int
}

func loadDataset(filename string, maxSamples int) ([]*KeyPair, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var data []*KeyPair

	// Skip header
	for i, record := range records[1:] {
		if maxSamples > 0 && i >= maxSamples {
			break
		}

		// Check if we have enough columns
		if len(record) < 23 {
			continue
		}

		// Skip known keys (description field is index 1)
		if record[1] != "" {
			continue
		}

		privKey := new(big.Int)
		ok := privKey.SetString(record[10], 10) // private_key column (index 10)
		if !ok {
			continue
		}

		hash160 := new(big.Int)
		ok = hash160.SetString(record[7], 10) // hash160_compressed column (index 7)
		if !ok {
			continue
		}

		sum := new(big.Int)
		ok = sum.SetString(record[19], 10) // sum_priv_hash160 column (index 19)
		if !ok {
			continue
		}

		diff := new(big.Int)
		ok = diff.SetString(record[3], 10) // diff_hash160_priv column (index 3)
		if !ok {
			continue
		}

		pubX := new(big.Int)
		ok = pubX.SetString(record[13], 10) // public_x column (index 13)
		if !ok {
			continue
		}

		pubY := new(big.Int)
		ok = pubY.SetString(record[14], 10) // public_y column (index 14)
		if !ok {
			continue
		}

		data = append(data, &KeyPair{
			PrivateKey: privKey,
			Hash160:    hash160,
			Sum:        sum,
			Diff:       diff,
			PublicX:    pubX,
			PublicY:    pubY,
		})
	}

	return data, nil
}

func calculateStats(values []*big.Float) (mean, stdDev, min, max *big.Float) {
	if len(values) == 0 {
		return big.NewFloat(0), big.NewFloat(0), big.NewFloat(0), big.NewFloat(0)
	}

	// Mean
	sum := big.NewFloat(0)
	min = new(big.Float).Set(values[0])
	max = new(big.Float).Set(values[0])

	for _, v := range values {
		sum.Add(sum, v)
		if v.Cmp(min) < 0 {
			min.Set(v)
		}
		if v.Cmp(max) > 0 {
			max.Set(v)
		}
	}

	mean = new(big.Float).Quo(sum, big.NewFloat(float64(len(values))))

	// Standard deviation
	variance := big.NewFloat(0)
	for _, v := range values {
		diff := new(big.Float).Sub(v, mean)
		diff.Mul(diff, diff)
		variance.Add(variance, diff)
	}
	variance.Quo(variance, big.NewFloat(float64(len(values))))

	stdDevFloat, _ := variance.Float64()
	stdDev = big.NewFloat(math.Sqrt(stdDevFloat))

	return mean, stdDev, min, max
}

func analyzeSumPatterns(data []*KeyPair) {
	fmt.Println("=" + string(make([]byte, 79)))
	fmt.Println("GO-BASED BITCOIN KEY ANALYSIS")
	fmt.Println("=" + string(make([]byte, 79)))
	fmt.Printf("\nAnalyzing %d key pairs...\n\n", len(data))

	// Convert to floats for statistics
	sums := make([]*big.Float, len(data))
	diffs := make([]*big.Float, len(data))
	privKeys := make([]*big.Float, len(data))
	hash160s := make([]*big.Float, len(data))

	for i, kp := range data {
		sums[i] = new(big.Float).SetInt(kp.Sum)
		diffs[i] = new(big.Float).SetInt(kp.Diff)
		privKeys[i] = new(big.Float).SetInt(kp.PrivateKey)
		hash160s[i] = new(big.Float).SetInt(kp.Hash160)
	}

	// Sum analysis
	fmt.Println("1. SUM ANALYSIS (Private + Hash160)")
	fmt.Println("-" + string(make([]byte, 79)))

	sumMean, sumStd, sumMin, sumMax := calculateStats(sums)

	fmt.Printf("Mean:              %e\n", sumMean)
	fmt.Printf("Std Deviation:     %e\n", sumStd)
	fmt.Printf("Min:               %e\n", sumMin)
	fmt.Printf("Max:               %e\n", sumMax)

	// Calculate coefficient of variation
	cv := new(big.Float).Quo(sumStd, sumMean)
	cv.Mul(cv, big.NewFloat(100))
	cvFloat, _ := cv.Float64()

	fmt.Printf("Coeff of Var:      %.2f%%\n", cvFloat)

	if cvFloat < 1.0 {
		fmt.Println("\n🔥 CRITICAL: Sum shows VERY LOW variance!")
		fmt.Println("   This could narrow the search space significantly!")
	} else if cvFloat < 10.0 {
		fmt.Println("\n⚡ Sum shows low variance - some pattern exists")
	} else {
		fmt.Println("\n✓ Sum shows high variance - no exploitable pattern")
	}

	// Difference analysis
	fmt.Println("\n2. DIFFERENCE ANALYSIS (Hash160 - Private)")
	fmt.Println("-" + string(make([]byte, 79)))

	diffMean, diffStd, diffMin, diffMax := calculateStats(diffs)

	fmt.Printf("Mean:              %e\n", diffMean)
	fmt.Printf("Std Deviation:     %e\n", diffStd)
	fmt.Printf("Min:               %e\n", diffMin)
	fmt.Printf("Max:               %e\n", diffMax)

	// Sample data
	fmt.Println("\n3. SAMPLE KEY PAIRS (first 5)")
	fmt.Println("-" + string(make([]byte, 79)))
	fmt.Printf("%-30s %-30s %-30s\n", "Private Key", "Hash160", "Sum")
	fmt.Println("-" + string(make([]byte, 79)))

	for i := 0; i < 5 && i < len(data); i++ {
		kp := data[i]
		fmt.Printf("%-30e %-30e %-30e\n",
			new(big.Float).SetInt(kp.PrivateKey),
			new(big.Float).SetInt(kp.Hash160),
			new(big.Float).SetInt(kp.Sum))
	}

	// Correlation analysis (simplified)
	fmt.Println("\n4. PATTERN DETECTION")
	fmt.Println("-" + string(make([]byte, 79)))

	// Check if ratios are consistent
	ratios := make([]float64, len(data))
	for i, kp := range data {
		privFloat, _ := new(big.Float).SetInt(kp.PrivateKey).Float64()
		hash160Float, _ := new(big.Float).SetInt(kp.Hash160).Float64()
		if privFloat != 0 {
			ratios[i] = hash160Float / privFloat
		}
	}

	sort.Float64s(ratios)
	medianRatio := ratios[len(ratios)/2]

	var sumRatios float64
	for _, r := range ratios {
		sumRatios += r
	}
	meanRatio := sumRatios / float64(len(ratios))

	var variance float64
	for _, r := range ratios {
		diff := r - meanRatio
		variance += diff * diff
	}
	stdRatio := math.Sqrt(variance / float64(len(ratios)))
	cvRatio := (stdRatio / meanRatio) * 100

	fmt.Printf("Hash160/Private Ratio:\n")
	fmt.Printf("  Mean:   %.6e\n", meanRatio)
	fmt.Printf("  Median: %.6e\n", medianRatio)
	fmt.Printf("  Std:    %.6e\n", stdRatio)
	fmt.Printf("  CV:     %.2f%%\n", cvRatio)

	if cvRatio < 1.0 {
		fmt.Println("\n🔥 CONSISTENT RATIO FOUND!")
		fmt.Printf("   Hash160 ≈ %.6e × Private Key\n", meanRatio)
		fmt.Println("   This could be exploitable!")
	} else {
		fmt.Println("\n✓ No consistent ratio - cryptographically secure")
	}

	fmt.Println("\n" + "=" + string(make([]byte, 79)))
	fmt.Println("CONCLUSION")
	fmt.Println("=" + string(make([]byte, 79)))

	if cvFloat < 10 || cvRatio < 10 {
		fmt.Println("\n⚠️  Some patterns detected - worth further investigation")
		fmt.Println("   Consider training a neural network on this data")
	} else {
		fmt.Println("\n✓ Bitcoin cryptography appears secure")
		fmt.Println("   No exploitable mathematical patterns found")
		fmt.Println("\n   Hash functions (SHA256, RIPEMD160) successfully")
		fmt.Println("   hide the relationship between private keys and addresses")
	}
}

func main() {
	fmt.Println("Loading Bitcoin key dataset...")

	data, err := loadDataset("key_dataset.csv", 10000)
	if err != nil {
		fmt.Printf("Error loading dataset: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d key pairs\n\n", len(data))

	analyzeSumPatterns(data)

	fmt.Println("\n" + "=" + string(make([]byte, 79)))
	fmt.Println("Analysis complete!")
	fmt.Println("=" + string(make([]byte, 79)))
}
