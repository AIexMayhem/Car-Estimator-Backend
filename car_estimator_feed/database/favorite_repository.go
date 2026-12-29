package database

import (
	"context"
	"database/sql"
	"fmt"
)

type Favorite struct {
	ID        int64  `db:"id"`
	UserID    string `db:"user_id"`
	ListingID string `db:"listing_id"`
	CreatedAt string `db:"created_at"`
}

type FavoriteRepository interface {
	AddToFavorites(ctx context.Context, userID, listingID string) error
}

type favoriteRepoDB struct {
	db *sql.DB
}

func NewFavoriteRepository(db *sql.DB) FavoriteRepository {
	return &favoriteRepoDB{db: db}
}

func (r *favoriteRepoDB) AddToFavorites(ctx context.Context, userID, listingID string) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO favorites(user_id, listing_id) VALUES($1, $2) ON CONFLICT (user_id,listing_id) DO NOTHING",
		userID, listingID,
	)
	if err != nil {
		return fmt.Errorf("AddToFavorites insert failed: %w", err)
	}
	return nil
}
