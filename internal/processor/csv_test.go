package processor_test

import (
	"strings"
	"testing"

	"go-batch/internal/models"
	"go-batch/internal/processor"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	assert.NoError(t, err)
	db.AutoMigrate(&models.TransferRecord{})
	return db
}

func TestParseAndSave_Success(t *testing.T) {
	db := setupTestDB(t)

	csvContent := `amount, accountNumber, mnoCode, clientCode
100.5, ACC-TEST-1, MTN, CL-99
250.0, ACC-TEST-2, ORANGE, CL-100`

	err := processor.ParseAndSave(db, strings.NewReader(csvContent))
	assert.NoError(t, err)

	var records []models.TransferRecord
	db.Find(&records)

	assert.Len(t, records, 2)
	assert.Equal(t, 100.5, records[0].Amount)
	assert.Equal(t, "ACC-TEST-1", records[0].AccountNumber)
	assert.Equal(t, "MTN", records[0].MNOCode)
	assert.Equal(t, models.StatusPending, records[0].Status)
}

func TestParseAndSave_Empty(t *testing.T) {
	db := setupTestDB(t)
	csvContent := `amount, accountNumber, mnoCode, clientCode`
	
	err := processor.ParseAndSave(db, strings.NewReader(csvContent))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "csv is empty")
}
