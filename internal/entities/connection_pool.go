package entities

import (
	"fmt"
	"sync"
	"time"
)

// ConnectionPool manages a pool of database connections for concurrent access.
// It uses a buffered channel to limit the number of active connections.
type ConnectionPool struct {
	connections chan *Connection // connections is the channel holding available connections
}

// Connection represents a database connection with a unique identifier.
type Connection struct {
	ID int // ID is the unique identifier for this connection
}

// NewConnectionPool creates a new connection pool with the specified size.
// The pool is pre-populated with connections ready for use.
func NewConnectionPool(size int) *ConnectionPool {
	pool := &ConnectionPool{
		connections: make(chan *Connection, size),
	}

	for i := 0; i < size; i++ {
		pool.connections <- &Connection{ID: i + 1}
	}

	return pool
}

// Acquire gets an available connection from the pool.
// This call will block if no connections are available.
func (p *ConnectionPool) Acquire() *Connection {
	return <-p.connections
}

// Release returns a connection back to the pool for reuse.
func (p *ConnectionPool) Release(conn *Connection) {
	p.connections <- conn
}

func Example_ConnectionPool() {
	fmt.Println("\n=== Connection Pool ===")

	pool := NewConnectionPool(3)
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(taskID int) {
			defer wg.Done()

			conn := pool.Acquire()
			fmt.Printf("Task %d acquired connection %d\n", taskID, conn.ID)

			time.Sleep(500 * time.Millisecond)

			fmt.Printf("Task %d releasing connection %d\n", taskID, conn.ID)
			pool.Release(conn)
		}(i)
	}

	wg.Wait()
	fmt.Println("All tasks completed")
}
