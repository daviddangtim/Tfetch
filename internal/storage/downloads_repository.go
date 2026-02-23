package storage

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DownloadsRepository struct{
	db *pgxpool.Pool
}

func NewDownloadsrepository(db *pgxpool.Pool) *DownloadsRepository  {
	return &DownloadsRepository{db:db}
}

func(r *DownloadsRepository) Create(ctx context.Context, download *Download) error  {
	query:=`
	INSERT INTO downloads (
	id, url, filename, total_size, download_size, status, num_chunks, priority, metadata
	) VALUES (
	 $1, $2, $3, $4, $5, $6, $7, $8, $9
	 )
	 RETURNING id, created_at, updated_at
	`

	if download.ID == uuid.Nil{
		download.ID = uuid.New()
	}

	metadataJSON, 
	return nil
}
