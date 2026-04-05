package processor

import (
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"go-batch/internal/models"
	"gorm.io/gorm"
)

func ParseAndSave(db *gorm.DB, reader io.Reader) error {
	csvReader := csv.NewReader(reader)
	
	// Read headers first
	headers, err := csvReader.Read()
	if err != nil {
		if err == io.EOF {
			return fmt.Errorf("csv is empty")
		}
		return fmt.Errorf("failed to read csv headers: %w", err)
	}

	amountIdx, accIdx, mnoIdx, clientIdx := -1, -1, -1, -1

	for i, h := range headers {
		h = strings.TrimSpace(strings.ToLower(h))
		if h == "amount" {
			amountIdx = i
		} else if h == "accountnumber" || h == "account_number" {
			accIdx = i
		} else if h == "mnocode" || h == "mno_code" {
			mnoIdx = i
		} else if h == "clientcode" || h == "client_code" {
			clientIdx = i
		}
	}

	if amountIdx == -1 || accIdx == -1 || mnoIdx == -1 || clientIdx == -1 {
		// Fallback assuming the order: amount, accountNumber, mnoCode, clientCode
		amountIdx, accIdx, mnoIdx, clientIdx = 0, 1, 2, 3
		slog.Warn("Headers did not match exactly, using default column order")
	}

	batchSize := 2000
	batch := make([]models.TransferRecord, 0, batchSize)
	rowNum := 1 // 1 is headers

	for {
		rowNum++
		row, err := csvReader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			slog.Error("error reading csv row", "row", rowNum, "error", err)
			continue
		}

		if len(row) < 4 {
			continue // skip malformed row
		}

		amount, err := strconv.ParseFloat(strings.TrimSpace(row[amountIdx]), 64)
		if err != nil {
			slog.Error("invalid amount", "row", rowNum, "amount", row[amountIdx])
			continue
		}

		record := models.TransferRecord{
			Amount:        amount,
			AccountNumber: strings.TrimSpace(row[accIdx]),
			MNOCode:       strings.TrimSpace(row[mnoIdx]),
			ClientCode:    strings.TrimSpace(row[clientIdx]),
			Status:        models.StatusPending,
		}
		batch = append(batch, record)

		if len(batch) >= batchSize {
			if err := db.Create(&batch).Error; err != nil {
				return fmt.Errorf("failed to create batch at row %d: %w", rowNum, err)
			}
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := db.Create(&batch).Error; err != nil {
			return fmt.Errorf("failed to create final batch: %w", err)
		}
	}

	return nil
}
