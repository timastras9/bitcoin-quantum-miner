# Metal Kangaroo Makefile

CC = clang
METAL_COMPILER = xcrun -sdk macosx metal
METAL_LINKER = xcrun -sdk macosx metallib
CFLAGS = -O3 -Wall -framework Metal -framework Foundation -framework CoreGraphics
SRC_DIR = src
SHADER_DIR = shaders
BUILD_DIR = build

TARGET = metal_kangaroo
SHADER_LIB = secp256k1_complete.metallib

all: $(BUILD_DIR) $(BUILD_DIR)/$(SHADER_LIB) $(BUILD_DIR)/$(TARGET)

$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)

# Compile Metal shader to .air (intermediate)
$(BUILD_DIR)/secp256k1.air: $(SHADER_DIR)/secp256k1_complete.metal
	@echo "🔨 Compiling Metal shader..."
	$(METAL_COMPILER) -c $< -o $@

# Link .air to .metallib
$(BUILD_DIR)/$(SHADER_LIB): $(BUILD_DIR)/secp256k1.air
	@echo "🔗 Linking Metal library..."
	$(METAL_LINKER) $< -o $@

# Compile C host code
$(BUILD_DIR)/$(TARGET): $(SRC_DIR)/metal_kangaroo.m $(BUILD_DIR)/$(SHADER_LIB)
	@echo "🔨 Compiling host code..."
	$(CC) $(CFLAGS) $< -o $@
	@echo "✅ Build complete!"

clean:
	rm -rf $(BUILD_DIR)

run: all
	@echo "🚀 Running Metal Kangaroo..."
	cd $(BUILD_DIR) && ./$(TARGET)

test: all
	@echo "🧪 Running tests..."
	cd $(BUILD_DIR) && ./$(TARGET)

.PHONY: all clean run test
