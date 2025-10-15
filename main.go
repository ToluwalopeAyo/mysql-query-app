package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// Get MySQL connection details from environment variables
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbUser := getEnv("DB_USER", "root")
	dbPass := getEnv("DB_PASSWORD", "password")
	dbName := getEnv("DB_NAME", "testdb")

	// Create connection string
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPass, dbHost, dbPort, dbName)

	// Open database connection
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}
	defer db.Close()

	// Test the connection
	err = db.Ping()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}

	log.Println("Successfully connected to MySQL database")

	// Query the database 10 times with 5 second intervals
	for i := 1; i <= 10; i++ {
		log.Printf("Query attempt %d/10", i)
		
		rows, err := db.Query("SELECT * FROM wallets LIMIT 1000")
		if err != nil {
			log.Printf("Error executing query: %v", err)
		} else {
			// Get column names
			columns, err := rows.Columns()
			if err != nil {
				log.Printf("Error getting columns: %v", err)
			} else {
				log.Printf("\nColumns: %v\n", columns)
				
				// Create a slice to hold the values
				values := make([]interface{}, len(columns))
				valuePtrs := make([]interface{}, len(columns))
				
				count := 0
				// Read and display each row
				for rows.Next() {
					// Prepare pointers for Scan
					for i := range columns {
						valuePtrs[i] = &values[i]
					}
					
					// Scan the row
					err := rows.Scan(valuePtrs...)
					if err != nil {
						log.Printf("Error scanning row: %v", err)
						continue
					}
					
					// Print the row data
					fmt.Print("| ")
					for i, col := range values {
						var v string
						if col != nil {
							switch col.(type) {
							case []byte:
								v = string(col.([]byte))
							default:
								v = fmt.Sprintf("%v", col)
							}
						} else {
							v = "NULL"
						}
						fmt.Printf("%s: %s | ", columns[i], v)
					}
					fmt.Println()
					count++
				}
				log.Printf("\nRetrieved %d records\n", count)
			}
			rows.Close()
		}

		// Wait 5 seconds before next query (except after the last one)
		if i < 10 {
			log.Println("Waiting 5 seconds...")
			time.Sleep(10 * time.Second)
		}
	}

	log.Println("Completed all 10 queries")
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}