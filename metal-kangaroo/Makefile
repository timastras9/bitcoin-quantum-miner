# Metal Kangaroo Makefile

CC = clang
METAL_COMPILER = xcrun -sdk macosx metal
METAL_LINKER = xcrun -sdk macosx metallib
CFLAGS = -O3 -Wall -framework Metal -framework Foundation -framework CoreGraphics
SRC_DIR = src
SHADER_DIR = shaders
BUILD_DIR = build

TARGET = metal_kangaroo
TARGET_OPT = metal_kangaroo_optimized
SHADER_LIB = secp256k1_complete.metallib
SHADER_LIB_OPT = secp256k1_optimized.metallib

all: $(BUILD_DIR) $(BUILD_DIR)/$(SHADER_LIB) $(BUILD_DIR)/$(TARGET)

optimized: $(BUILD_DIR) $(BUILD_DIR)/$(SHADER_LIB_OPT) $(BUILD_DIR)/$(TARGET_OPT)

$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)

# Compile Metal shader to .air (intermediate)
$(BUILD_DIR)/secp256k1.air: $(SHADER_DIR)/secp256k1_complete.metal
	@echo "🔨 Compiling Metal shader..."
	$(METAL_COMPILER) -c $< -o $@

# Compile optimized Metal shader
$(BUILD_DIR)/secp256k1_optimized.air: $(SHADER_DIR)/secp256k1_optimized.metal
	@echo "🔨 Compiling OPTIMIZED Metal shader..."
	$(METAL_COMPILER) -c $< -o $@

# Link .air to .metallib
$(BUILD_DIR)/$(SHADER_LIB): $(BUILD_DIR)/secp256k1.air
	@echo "🔗 Linking Metal library..."
	$(METAL_LINKER) $< -o $@

$(BUILD_DIR)/$(SHADER_LIB_OPT): $(BUILD_DIR)/secp256k1_optimized.air
	@echo "🔗 Linking OPTIMIZED Metal library..."
	$(METAL_LINKER) $< -o $@

# Compile C host code
$(BUILD_DIR)/$(TARGET): $(SRC_DIR)/metal_kangaroo.m $(BUILD_DIR)/$(SHADER_LIB)
	@echo "🔨 Compiling host code..."
	$(CC) $(CFLAGS) $< -o $@
	@echo "✅ Build complete!"

$(BUILD_DIR)/$(TARGET_OPT): $(SRC_DIR)/metal_kangaroo_optimized.m $(BUILD_DIR)/$(SHADER_LIB_OPT)
	@echo "🔨 Compiling OPTIMIZED host code..."
	$(CC) $(CFLAGS) $< -o $@
	@echo "✅ OPTIMIZED build complete!"

clean:
	rm -rf $(BUILD_DIR)

run: all
	@echo "🚀 Running Metal Kangaroo..."
	cd $(BUILD_DIR) && ./$(TARGET)

run-optimized: optimized
	@echo "🚀 Running OPTIMIZED Metal Kangaroo..."
	cd $(BUILD_DIR) && ./$(TARGET_OPT)

test: all
	@echo "🧪 Running tests..."
	cd $(BUILD_DIR) && ./$(TARGET)

test-optimized: optimized
	@echo "🧪 Running OPTIMIZED tests..."
	cd $(BUILD_DIR) && ./$(TARGET_OPT)

.PHONY: all optimized clean run run-optimized test test-optimized
