# Quick Start Guide

Get up and running with Go in 5 minutes!

## Prerequisites

- Go 1.21 or higher installed
- Terminal/Command line access
- curl (for testing) or a web browser

## Installation

### Install Go

**Linux:**
```bash
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

**macOS:**
```bash
brew install go
```

**Windows:**
Download from https://go.dev/dl/ and run the installer.

### Verify Installation
```bash
go version
```

## Run the Example

```bash
# Clone or navigate to the project
cd go-beginner-toolkit

# Run the server
go run main.go
```

You should see:
```
🚀 Server starting on http://localhost:8080
📡 Endpoints available:
   - GET /hello
   - GET /time
```

## Test the Endpoints

**Option 1: Using curl**
```bash
curl http://localhost:8080/hello
curl http://localhost:8080/time
```

**Option 2: Using a browser**
- Open http://localhost:8080/hello
- Open http://localhost:8080/time

## Expected Output

**/hello endpoint:**
```json
{
  "message": "Hello from Go!",
  "language": "Golang",
  "version": "1.21"
}
```

**/time endpoint:**
```json
{
  "current_time": "2024-01-15T10:30:45Z",
  "timezone": "UTC"
}
```

## Stop the Server

Press `Ctrl+C` in the terminal running the server.

## Next Steps

1. Read the full [README.md](README.md) for detailed explanations
2. Check [TOOLKIT.md](TOOLKIT.md) for the complete learning guide
3. Modify the code and experiment!

## Troubleshooting

**"go: command not found"**
- Make sure Go is in your PATH
- Run: `export PATH=$PATH:/usr/local/go/bin`

**"address already in use"**
- Another process is using port 8080
- Change the port in main.go or kill the other process

**Build errors**
- Make sure you're in the project directory
- Run: `go mod tidy`

## Need Help?

- Check the [Common Issues](README.md#7-common-issues--fixes) section
- Visit [Go Documentation](https://go.dev/doc/)
- Ask on [r/golang](https://www.reddit.com/r/golang/)
