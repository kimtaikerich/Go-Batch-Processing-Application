package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"go-batch/internal/clients"
	"go-batch/internal/models"
	"gorm.io/gorm"
)

type Pool struct {
	db      *gorm.DB
	client  clients.APIClient
	workers int
}

func NewPool(db *gorm.DB, client clients.APIClient, workers int) *Pool {
	return &Pool{
		db:      db,
		client:  client,
		workers: workers,
	}
}

func (p *Pool) Start(ctx context.Context) {
	recordChan := make(chan models.TransferRecord, p.workers*2)

	var wg sync.WaitGroup
	for i := 0; i < p.workers; i++ {
		wg.Add(1)
		go p.worker(ctx, &wg, recordChan)
	}

	go func() {
		defer close(recordChan)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				slog.Info("Worker pool shutting down")
				wg.Wait()
				return
			case <-ticker.C:
				var records []models.TransferRecord
				// Fetch up to 100 pending records utilizing primary key order to resolve Index skips on MySQL
				err := p.db.Where("status = ?", models.StatusPending).Order("id ASC").Limit(100).Find(&records).Error
				if err != nil {
					slog.Error("failed to fetch pending records", "error", err)
					continue
				}

				for _, r := range records {
					// Mark as processing by passing to channel
					// (In a true distributed setup, we might update DB status to PROCESSING here)
					recordChan <- r
				}
			}
		}
	}()
}

func (p *Pool) worker(ctx context.Context, wg *sync.WaitGroup, records <-chan models.TransferRecord) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case r, ok := <-records:
			if !ok {
				return
			}
			p.process(ctx, r)
		}
	}
}

func (p *Pool) process(ctx context.Context, r models.TransferRecord) {
	// 1. Validation
	valid, err := p.client.ValidateRecord(ctx, r.AccountNumber)
	if err != nil || !valid {
		r.Status = models.StatusValidationFailed
		if err != nil {
			r.ErrorMessage = "validation error: " + err.Error()
		} else {
			r.ErrorMessage = "validation failed"
		}
		p.db.Save(&r)
		return
	}

	// 2. Transfer Funds
	success, err := p.client.TransferFunds(ctx, r.AccountNumber, r.MNOCode, r.Amount)
	if err != nil || !success {
		r.Status = models.StatusTransferFailed
		if err != nil {
			r.ErrorMessage = "transfer error: " + err.Error()
		} else {
			r.ErrorMessage = "transfer failed"
		}
		p.db.Save(&r)
		return
	}

	// 3. Success
	r.Status = models.StatusTransferSuccess
	r.ErrorMessage = ""
	p.db.Save(&r)
}
