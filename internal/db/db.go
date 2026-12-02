package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // _ is used to import the package solely for its side-effects (initialization). In this case, it registers the pgx driver with the database/sql package, allowing you to use "pgx" as the driver name when calling sql.Open. The underscore means that we are importing the package but not using it directly in our code. This is a common pattern when you want to register a driver or perform some initialization without actually referencing any of the exported identifiers from the package.
)

// Return a pointer to a sql.DB object and an error. The sql.DB object represents a pool of zero or more underlying connections to the database. It is safe for concurrent use by multiple goroutines.
func Connect(databaseUrl string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseUrl)
	if err != nil {
		// sql.Open is not a db connection, it just prepares the database connection. It does not actually establish a connection to the database. The actual connection is established when a query is executed or when db.Ping() is called.
		// it returns pool of connections, not a single connection. It manages the connections for you, so you don't have to worry about opening and closing connections manually.
		// Benifit of its that you don't create unlimited connections to the database, which can lead to resource exhaustion and performance degradation. It also allows for connection reuse, which can improve performance by reducing the overhead of establishing new connections.
		return nil, fmt.Errorf("sql.Open: %w", err) //%w is used to wrap the original error with additional context. It allows for error unwrapping later.
	}

	db.SetMaxOpenConns(25)                 // Default max open connections is 0, which means unlimited. Setting a limit on the number of open connections can help prevent resource exhaustion and improve performance by reusing existing connections instead of creating new ones.
	db.SetMaxIdleConns(25)                 //Default max idle connections is 2, which means that the connection pool will keep at most 2 idle connections open. Setting a limit on the number of idle connections can help prevent resource exhaustion and improve performance by reusing existing connections instead of creating new ones.
	db.SetConnMaxLifetime(5 * time.Minute) // Default is 0, which means connections are reused forever. Setting a limit on the maximum lifetime of a connection can help prevent issues with stale connections and improve performance by ensuring that connections are periodically refreshed.

	// fail fast pattern
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // cancel the context to release resources when the function returns

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("db.ping: %w", err)
	}

	return db, nil
}
