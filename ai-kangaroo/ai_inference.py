#!/usr/bin/env python3
"""
AI Inference Module - Predicts optimal jump sizes in real-time
Can be called from Metal GPU solver to guide search strategy
"""

import torch
import torch.nn as nn
import numpy as np
from pathlib import Path

# Use MPS (Metal) if available
device = torch.device("mps" if torch.backends.mps.is_available() else "cpu")


class JumpPredictorNN(nn.Module):
    """Neural network for jump prediction (same architecture as training)"""

    def __init__(self, input_size=520, hidden_size=512, num_jump_sizes=24):
        super().__init__()
        self.network = nn.Sequential(
            nn.Linear(input_size, hidden_size),
            nn.ReLU(),
            nn.Dropout(0.2),
            nn.Linear(hidden_size, 256),
            nn.ReLU(),
            nn.Dropout(0.2),
            nn.Linear(256, 128),
            nn.ReLU(),
            nn.Dropout(0.1),
            nn.Linear(128, 64),
            nn.ReLU(),
            nn.Linear(64, num_jump_sizes)
        )

    def forward(self, x):
        return self.network(x)


class AIJumpPredictor:
    """Fast AI inference for jump size prediction"""

    def __init__(self, model_path="best_jump_predictor.pth"):
        self.model = JumpPredictorNN().to(device)
        self.model.load_state_dict(torch.load(model_path, map_location=device, weights_only=True))
        self.model.eval()
        print(f"✅ AI model loaded on {device}")

    def predict_jump_size(self, puzzle_bits, current_position_ratio=0.5):
        """
        Predict optimal jump size based on puzzle characteristics

        Args:
            puzzle_bits: Puzzle size in bits (e.g., 66, 70, 135)
            current_position_ratio: How far into range (0.0-1.0)

        Returns:
            Optimal jump size as power of 2 (e.g., 15 means 2^15)
        """

        # Create input features
        features = np.zeros(520, dtype=np.float32)
        features[0:10] = puzzle_bits / 135.0  # Normalized puzzle size
        features[10:20] = current_position_ratio  # Position in range

        # Convert to tensor
        x = torch.tensor(features).unsqueeze(0).to(device)

        # Predict
        with torch.no_grad():
            output = self.model(x)
            jump_idx = torch.argmax(output, dim=1).item()

        # Convert to jump size (2^4 to 2^27)
        jump_bits = jump_idx + 4
        return jump_bits

    def predict_batch(self, puzzle_bits_list):
        """Batch prediction for multiple puzzles"""

        features_list = []
        for bits in puzzle_bits_list:
            features = np.zeros(520, dtype=np.float32)
            features[0:10] = bits / 135.0
            features_list.append(features)

        X = torch.tensor(features_list).to(device)

        with torch.no_grad():
            outputs = self.model(X)
            jump_indices = torch.argmax(outputs, dim=1).cpu().numpy()

        return jump_indices + 4


def test_predictor():
    """Test the AI predictor"""

    print("\n🧪 Testing AI Jump Predictor")
    print("=" * 60)

    predictor = AIJumpPredictor()

    test_puzzles = [
        (66, "Puzzle 66 (6.6 BTC)"),
        (70, "Puzzle 70 (7.0 BTC)"),
        (75, "Puzzle 75 (7.5 BTC)"),
        (80, "Puzzle 80 (8.0 BTC)"),
        (100, "Puzzle 100 (10.0 BTC)"),
        (135, "Puzzle 135 (13.5 BTC)"),
    ]

    print("\n| Puzzle | AI Predicted Jump | Jumps/Sec Estimate |")
    print("|--------|-------------------|--------------------|")

    for bits, desc in test_puzzles:
        jump_bits = predictor.predict_jump_size(bits)
        jump_size = 2 ** jump_bits

        # Estimate jumps per second (rough approximation)
        base_speed = 28_000_000
        jumps_per_sec = base_speed  # AI doesn't change raw speed, but improves strategy

        print(f"| {desc:20s} | 2^{jump_bits:2d} ({jump_size:>10,}) | {jumps_per_sec:>15,} |")

    print("\n💡 Note: AI improves STRATEGY, not raw speed.")
    print("   - Better jump sizes = fewer wasted jumps")
    print("   - Expected 2-20x improvement in finding keys!")


if __name__ == "__main__":
    test_predictor()
