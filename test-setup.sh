#!/bin/bash

echo "🧪 Testing Go Beginner Toolkit Setup"
echo "===================================="
echo ""

# Check Go installation
echo "1. Checking Go installation..."
if command -v go &> /dev/null; then
    echo "   ✅ Go is installed: $(go version)"
else
    echo "   ❌ Go is not installed"
    exit 1
fi

echo ""

# Check if go.mod exists
echo "2. Checking Go module..."
if [ -f "go.mod" ]; then
    echo "   ✅ go.mod found"
else
    echo "   ❌ go.mod not found"
    exit 1
fi

echo ""

# Check if main.go exists
echo "3. Checking main.go..."
if [ -f "main.go" ]; then
    echo "   ✅ main.go found"
else
    echo "   ❌ main.go not found"
    exit 1
fi

echo ""

# Try to build
echo "4. Building the application..."
if go build -o test-server main.go; then
    echo "   ✅ Build successful"
    rm -f test-server
else
    echo "   ❌ Build failed"
    exit 1
fi

echo ""
echo "===================================="
echo "✅ All checks passed!"
echo ""
echo "To run the server:"
echo "  go run main.go"
echo ""
echo "To test endpoints:"
echo "  curl http://localhost:8080/hello"
echo "  curl http://localhost:8080/time"
