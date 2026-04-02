#!/bin/bash

# run_all_tests.sh - Run all tests with detailed output

echo "=========================================="
echo "LEM-IN COMPLETE TEST SUITE"
echo "=========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to run tests for a package
run_package_tests() {
    package=$1
    echo -e "${YELLOW}Running tests for: $package${NC}"
    echo "----------------------------------------"
    
    # Run tests with verbose output
    go test -v "$package" 2>&1
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ $package tests passed${NC}"
    else
        echo -e "${RED}✗ $package tests failed${NC}"
        return 1
    fi
    echo ""
}

# Track failures
failed=0

# Run all test packages
run_package_tests "./internal/parser" || failed=1
run_package_tests "./internal/solver" || failed=1
run_package_tests "./internal/integration" || failed=1

# Run benchmark tests if any
echo -e "${YELLOW}Running benchmark tests${NC}"
echo "----------------------------------------"
go test -bench=. ./internal/solver 2>&1

echo ""
echo "=========================================="
if [ $failed -eq 0 ]; then
    echo -e "${GREEN}ALL TESTS PASSED SUCCESSFULLY!${NC}"
    exit 0
else
    echo -e "${RED}SOME TESTS FAILED - Check output above${NC}"
    exit 1
fi