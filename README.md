# Go Study

A comprehensive Go programming language learning repository with practical examples covering all fundamental concepts.

## 📚 Repository Structure

```
go-study/
├── basics/                 # Basic Go concepts
│   ├── hello/             # Hello World
│   ├── variables/         # Variable declarations
│   ├── constants/         # Constants and iota
│   └── types/             # Data types and conversions
├── control-flow/          # Control flow structures
│   ├── if-else/          # If-else statements
│   ├── for-loops/        # For loops and iterations
│   └── switch/           # Switch statements
├── functions/             # Functions and closures
├── data-structures/       # Data structures
│   ├── arrays/           # Arrays
│   ├── slices/           # Slices
│   ├── maps/             # Maps
│   └── structs/          # Structs and methods
├── interfaces/            # Interfaces and polymorphism
├── concurrency/           # Concurrency patterns
│   ├── goroutines/       # Goroutines and WaitGroups
│   └── channels/         # Channels and select
└── error-handling/        # Error handling patterns
```

## 🚀 Getting Started

### Prerequisites

- Go 1.16 or higher installed on your system
- Basic understanding of programming concepts

### Installation

Clone the repository:
```bash
git clone https://github.com/huangzh999/go-study.git
cd go-study
```

### Running Examples

Each directory contains a `main.go` file that can be run independently:

```bash
# Run hello world
go run basics/hello/main.go

# Run variables example
go run basics/variables/main.go

# Run goroutines example
go run concurrency/goroutines/main.go
```

## 📖 Learning Path

### 1. Basics
Start with the fundamentals:
- **Hello World**: Your first Go program
- **Variables**: Learn about variable declaration and initialization
- **Constants**: Understand constants and the iota enumerator
- **Types**: Explore Go's type system and type conversions

### 2. Control Flow
Master control structures:
- **If-Else**: Conditional statements and short statements
- **For Loops**: The only loop construct in Go with various patterns
- **Switch**: Switch statements including type switches

### 3. Functions
Understand functions:
- Function declaration and multiple return values
- Named return values
- Variadic functions
- Functions as values and closures

### 4. Data Structures
Work with Go's built-in data structures:
- **Arrays**: Fixed-size arrays
- **Slices**: Dynamic arrays with powerful operations
- **Maps**: Key-value pairs
- **Structs**: Custom types with methods and embedding

### 5. Interfaces
Learn polymorphism in Go:
- Interface definition and implementation
- Empty interface
- Type assertions and type switches

### 6. Concurrency
Explore Go's concurrency model:
- **Goroutines**: Lightweight threads
- **Channels**: Communication between goroutines
- **Select**: Multiplexing channel operations
- Synchronization with WaitGroups and Mutexes

### 7. Error Handling
Master error handling patterns:
- Basic error handling
- Custom error types
- Error wrapping and unwrapping
- Panic and recover

## 💡 Tips for Learning

1. **Run the Examples**: Execute each example and observe the output
2. **Modify the Code**: Change values and see how it affects the behavior
3. **Experiment**: Add your own examples based on what you learn
4. **Read the Comments**: Each example includes explanatory comments
5. **Build Projects**: Apply what you learn in small projects

## 🛠️ Building and Testing

Build all packages:
```bash
go build ./...
```

Format all code:
```bash
go fmt ./...
```

## 📝 Additional Resources

- [Official Go Documentation](https://golang.org/doc/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Tour](https://tour.golang.org/)

## 🤝 Contributing

Feel free to add more examples or improve existing ones! This is a learning repository designed to help understand Go programming.

## 📄 License

This project is for educational purposes. Feel free to use and modify as needed.

