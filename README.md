# Getting Started with Go (Golang) – A Beginner's Guide

## 1. Title & Objective

**Technology:** Go (Golang)  
**Why Go?** Go is a statically typed, compiled language designed by Google that's known for its simplicity, excellent concurrency support, and fast compilation. It's widely used for building web servers, cloud services, CLI tools, and microservices.

**End Goal:** Create a simple HTTP server that responds with JSON data and demonstrates Go's core features including goroutines (concurrency), structs, and HTTP handling.

---

## 2. Quick Summary of the Technology

**What is Go?**  
Go (or Golang) is an open-source programming language created at Google in 2009. It combines the performance of compiled languages like C++ with the ease of use of interpreted languages like Python.

**Where is it used?**
- Docker (container platform)
- Kubernetes (container orchestration)
- Terraform (infrastructure as code)
- Backend APIs and microservices
- CLI tools and system utilities

**Real-world example:** Docker, one of the most popular containerization platforms, is written entirely in Go.

---

## 3. System Requirements

- **OS:** Linux, macOS, or Windows
- **Tools Required:**
  - Text editor (VS Code, Vim, or any editor)
  - Terminal/Command Prompt
  - Go compiler (we'll install this)
- **Internet connection** for downloading Go

---

## 4. Installation & Setup Instructions

### Step 1: Install Go

**For Linux:**
```bash
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

**For macOS:**
```bash
brew install go
```

**For Windows:**
- Download the installer from https://go.dev/dl/
- Run the MSI installer

### Step 2: Verify Installation
```bash
go version
```

### Step 3: Set up Go Workspace
```bash
mkdir -p ~/go-beginner-toolkit
cd ~/go-beginner-toolkit
go mod init github.com/yourusername/go-beginner-toolkit
```

---

## 5. Minimal Working Example

### What This Example Does:
This program creates a simple HTTP server that:
1. Responds to GET requests at `/hello` with a JSON greeting
2. Responds to GET requests at `/time` with the current server time
3. Demonstrates Go's concurrency with a simulated async task
4. Shows struct usage and JSON marshaling

### Running the Example:
```bash
go run main.go
```

### Test the endpoints:
```bash
curl http://localhost:8080/hello
curl http://localhost:8080/time
```

### Expected Output:

**curl http://localhost:8080/hello:**
```json
{
  "message": "Hello from Go!",
  "language": "Golang",
  "version": "1.21"
}
```

**curl http://localhost:8080/time:**
```json
{
  "current_time": "2024-01-15T10:30:45Z",
  "timezone": "UTC"
}
```

---

## 6. AI Prompt Journal

### Prompt 1: Initial Learning
**Prompt used:**  
"Explain Go programming language basics for a complete beginner. What makes it different from Python and Java?"

**Link to curriculum:** [ai.moringaschool.com - Introduction to Go](https://ai.moringaschool.com)

**AI's response summary:**  
The AI explained that Go is statically typed (unlike Python), compiled to native code (faster than Java), has built-in concurrency with goroutines, and uses a simpler syntax than both languages.

**Evaluation:**  
Very helpful for understanding Go's positioning. Helped me decide to focus on concurrency and HTTP handling as key differentiators.

---

### Prompt 2: Project Setup
**Prompt used:**  
"How do I set up a new Go project from scratch? Explain go mod init and project structure."

**Link to curriculum:** [ai.moringaschool.com - Go Project Setup](https://ai.moringaschool.com)

**AI's response summary:**  
The AI explained that `go mod init` creates a go.mod file for dependency management, similar to package.json in Node.js.

**Evaluation:**  
Clear and actionable. Helped me understand Go modules immediately.

---

### Prompt 3: HTTP Server Implementation
**Prompt used:**  
"Show me how to create a simple HTTP server in Go that returns JSON responses. Include error handling and multiple routes."

**Link to curriculum:** [ai.moringaschool.com - Go HTTP Servers](https://ai.moringaschool.com)

**AI's response summary:**  
The AI provided code using the `net/http` package, showed how to use `http.HandleFunc` for routing, and demonstrated `json.NewEncoder` for JSON responses.

**Evaluation:**  
Excellent starting point. The code worked immediately with minor adjustments.

---

### Prompt 4: Concurrency with Goroutines
**Prompt used:**  
"Explain goroutines in Go with a simple example. How are they different from threads?"

**Link to curriculum:** [ai.moringaschool.com - Go Concurrency](https://ai.moringaschool.com)

**AI's response summary:**  
The AI explained that goroutines are lightweight (2KB stack vs 1MB for threads), managed by Go runtime, and started with the `go` keyword.

**Evaluation:**  
Good conceptual explanation. Helped me add a concurrent task simulation to the example.

---

### Prompt 5: Error Handling and Best Practices
**Prompt used:**  
"What are Go best practices for error handling and code organization for beginners?"

**Link to curriculum:** [ai.moringaschool.com - Go Best Practices](https://ai.moringaschool.com)

**AI's response summary:**  
The AI emphasized explicit error checking (no try-catch), early returns, and descriptive error messages.

**Evaluation:**  
Helped me refactor the code to be more idiomatic Go.

---

## 7. Common Issues & Fixes

### Issue 1: "go: command not found"
**Problem:** After installing Go, the terminal doesn't recognize the `go` command.

**Solution:**
```bash
export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

---

### Issue 2: "package X is not in GOROOT"
**Problem:** Trying to import a package that doesn't exist or isn't installed.

**Solution:**
```bash
go mod init your-module-name
go mod tidy
```

---

### Issue 3: "address already in use"
**Problem:** Port 8080 is already being used by another application.

**Solution:**
```bash
lsof -i :8080
# Or change the port in main.go to ":8081"
```

---

### Issue 4: JSON not formatting correctly
**Problem:** JSON response shows as plain text or has encoding issues.

**Solution:**
```go
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(data)
```

---

### Issue 5: "imported and not used" error
**Problem:** Go is strict about unused imports.

**Solution:**
```go
// Remove unused imports
// Or use goimports to auto-fix
go install golang.org/x/tools/cmd/goimports@latest
goimports -w .
```

---

## 8. References

### Official Documentation
- [Go Official Website](https://go.dev/)
- [Go Documentation](https://go.dev/doc/)
- [A Tour of Go](https://go.dev/tour/) - Interactive tutorial
- [Effective Go](https://go.dev/doc/effective_go) - Best practices guide

### Video Tutorials
- [Go Programming – Golang Course with Bonus Projects](https://www.youtube.com/watch?v=un6ZyFkqFKo) - freeCodeCamp
- [Learn Go Programming - Golang Tutorial for Beginners](https://www.youtube.com/watch?v=YS4e4q9oBaU) - TechWorld with Nana

### Helpful Blog Posts
- [Go by Example](https://gobyexample.com/) - Hands-on introduction
- [The Go Blog](https://go.dev/blog/) - Official blog
- [Practical Go Lessons](https://www.practical-go-lessons.com/) - Free book

### Community Resources
- [r/golang](https://www.reddit.com/r/golang/) - Reddit community
- [Gophers Slack](https://gophers.slack.com/) - Active Slack community
- [Go Forum](https://forum.golangbridge.org/) - Q&A forum

---

## 9. Next Steps

After completing this toolkit, try:

1. **Add more routes** - Create POST endpoints that accept data
2. **Connect to a database** - Use `database/sql` with SQLite or PostgreSQL
3. **Build a CLI tool** - Use the `flag` package for command-line arguments
4. **Explore concurrency** - Build a web scraper using goroutines
5. **Write tests** - Go has built-in testing with `testing` package

---

## 10. Project Structure

```
go-beginner-toolkit/
├── main.go           # Main application code
├── go.mod            # Module definition and dependencies
├── README.md         # This file
└── TOOLKIT.md        # Detailed toolkit documentation
```

---

## License

MIT License - Feel free to use this for learning purposes.

---

**Happy Coding! 🚀**

*Built with ❤️ using GenAI and Go*
