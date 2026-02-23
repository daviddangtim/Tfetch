package storage

import (
	"time"
	"github.com/google/uuid"
)

type Download struct {
	ID uuid.UUID `json:"id"`
	URL string `json:"url"`
	FileName string `json:"filename"`
	TotalSize *int64 `json:"total_size"`
	DownloadedSize int64 `json:"downloaded_size"`
	Status string `json:"status"`
	ErrorMessage *string `json:"error_message"`
	RetryCount int `json:"retry_count"`
	NumChunks int `json:"num_chunks"`
	Priority int `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time`json:"updated_at"`
	StartedAt *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Metadata map[string]interface{} `json:"metadata"`
}

type Chunk struct{
	ID uuid.UUID `json:"id"`
	DownloadID uuid.UUID `json:"download_id"`
	ChunkNumber int `json:"chunk_number"`
	StartByte int64 `json:"start_byte"`
	EndByte int64 `json:"end_byte"`
	CurrentSize int64 `json:"current_size"`
	Status string `json:"status"`
	ErrorMessage *string `json:"error_message"`
	RetryCount int `json:"retry_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time`json:"updated_at"`
	StartedAt *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type DownloadEvent struct {
	ID         uuid.UUID              `json:"id"`
	DownloadID uuid.UUID              `json:"download_id"`
	EventType  string                 `json:"event_type"`
	Message    *string                `json:"message"`
	EventData  map[string]interface{} `json:"event_data"`
	CreatedAt  time.Time              `json:"created_at"`
}

const (
	StatusPending     = "pending"
	StatusDownloading = "downloading"
	StatusPaused      = "paused"
	StatusCompleted   = "completed"
	StatusFailed      = "failed"
	StatusCancelled   = "cancelled"
)

const (
	ChunkStatusPending     = "pending"
	ChunkStatusDownloading = "downloading"
	ChunkStatusCompleted   = "completed"
	ChunkStatusFailed      = "failed"
)