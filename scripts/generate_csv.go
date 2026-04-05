package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Generating test_million.csv with 1,000,000 records...")

	file, err := os.Create("test_million.csv")
	if err != nil {
		fmt.Printf("Failed to create file: %v\n", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write Headers
	writer.Write([]string{"amount", "accountNumber", "mnoCode", "clientCode"})

	mnos := []string{"SAFARICOM", "AIRTEL", "TELKOM", "MTN", "ORANGE"}
	
	// Create batches to optimize writes
	batchSize := 20000
    batch := make([][]string, 0, batchSize)

	for i := 1; i <= 1000000; i++ {
		amount := float64(100 + (i % 500))
		mno := mnos[i%len(mnos)]
		
		record := []string{
			fmt.Sprintf("%.2f", amount),
			fmt.Sprintf("ACC-%07d", i),
			mno,
			fmt.Sprintf("CL-%04d", (i%100)+1),
		}
		
		batch = append(batch, record)

		if i%batchSize == 0 {
			writer.WriteAll(batch)
			batch = batch[:0] // reset batch slice
		}
        
        if i%250000 == 0 {
             fmt.Printf("... %d records generated\n", i)
        }
	}
    
    if len(batch) > 0 {
        writer.WriteAll(batch)
    }

	fmt.Println("✅ Successfully created test_million.csv!")
}
