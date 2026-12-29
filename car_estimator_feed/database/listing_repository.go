package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Listing struct {
	ListingID        string          `db:"listing_id"`
	SellerID         string          `db:"seller_id"`
	Description      sql.NullString  `db:"description"`
	PostedAt         time.Time       `db:"posted_at"`
	Status           sql.NullString  `db:"status"`
	DealType         sql.NullString  `db:"deal_type"`
	Price            sql.NullFloat64 `db:"price"`
	CarID            sql.NullString  `db:"car_id"`
	Mileage          sql.NullInt64   `db:"mileage"`
	OwnersCount      sql.NullInt64   `db:"owners_count"`
	AccidentsCount   sql.NullInt64   `db:"accidents_count"`
	Condition        sql.NullString  `db:"condition"`
	Color            sql.NullString  `db:"color"`
	ConfigID         sql.NullString  `db:"config_id"`
	EngineType       sql.NullString  `db:"engine_type"`
	EngineVolume     sql.NullString  `db:"engine_volume"`
	EnginePower      sql.NullInt64   `db:"engine_power"`
	Cylinders        sql.NullInt64   `db:"cylinders"`
	Transmission     sql.NullString  `db:"transmission"`
	Drivetrain       sql.NullString  `db:"drivetrain"`
	ModelID          sql.NullString  `db:"model_id"`
	ModelName        sql.NullString  `db:"model_name"`
	Make             sql.NullString  `db:"make"`
	Year             sql.NullInt64   `db:"year"`
	BodyType         sql.NullString  `db:"body_type"`
	Generation       sql.NullString  `db:"generation"`
	WeightKg         sql.NullFloat64 `db:"weight_kg"`
	SellerName       sql.NullString  `db:"seller_name"`
	SellerRating     sql.NullFloat64 `db:"seller_rating"`
	SellerSalesCount sql.NullInt64   `db:"seller_sales_count"`
	SellerIsBusiness sql.NullBool    `db:"seller_is_business"`
}

type ListingRepository interface {
	List(ctx context.Context, page, pageSize int, sortBy string) ([]Listing, error)
	Count(ctx context.Context, query *string) (int32, error)
	Search(ctx context.Context, query string, page, pageSize int, sortBy string) ([]Listing, error)
	GetByID(ctx context.Context, listingID string) (*Listing, error)

	Create(ctx context.Context, l *Listing) error
	Update(ctx context.Context, l *Listing) error
	Delete(ctx context.Context, listingID, owner string) error
}

type listingRepoDB struct {
	db *sql.DB
}

func NewListingRepository(db *sql.DB) ListingRepository {
	return &listingRepoDB{db: db}
}

func (r *listingRepoDB) List(ctx context.Context, page, pageSize int, sortBy string) ([]Listing, error) {
	offset := (page - 1) * pageSize
	orderClause := mapSortClause(sortBy)

	query := fmt.Sprintf(`
        SELECT
            listing_id,
            seller_id,
            description,
            posted_at,
            status,
            deal_type,
            price,
            car_id,
            mileage,
            owners_count,
            accidents_count,
            condition,
            color,
            config_id,
            engine_type,
            engine_volume,
            engine_power,
            cylinders,
            transmission,
            drivetrain,
            model_id,
            model_name,
            make,
            year,
            body_type,
            generation,
            weight_kg,
            seller_name,
            seller_rating,
            seller_sales_count,
            seller_is_business
        FROM listings
        %s
        LIMIT $1 OFFSET $2
    `, orderClause)

	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("List query failed: %w", err)
	}
	defer rows.Close()

	var listings []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(
			&l.ListingID,
			&l.SellerID,
			&l.Description,
			&l.PostedAt,
			&l.Status,
			&l.DealType,
			&l.Price,
			&l.CarID,
			&l.Mileage,
			&l.OwnersCount,
			&l.AccidentsCount,
			&l.Condition,
			&l.Color,
			&l.ConfigID,
			&l.EngineType,
			&l.EngineVolume,
			&l.EnginePower,
			&l.Cylinders,
			&l.Transmission,
			&l.Drivetrain,
			&l.ModelID,
			&l.ModelName,
			&l.Make,
			&l.Year,
			&l.BodyType,
			&l.Generation,
			&l.WeightKg,
			&l.SellerName,
			&l.SellerRating,
			&l.SellerSalesCount,
			&l.SellerIsBusiness,
		); err != nil {
			return nil, fmt.Errorf("List scan failed: %w", err)
		}
		listings = append(listings, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("List rows.Err: %w", err)
	}
	return listings, nil
}

func (r *listingRepoDB) Search(ctx context.Context, queryText string, page, pageSize int, sortBy string) ([]Listing, error) {
	offset := (page - 1) * pageSize
	orderClause := mapSortClause(sortBy)

	ilike := "%" + strings.ToLower(queryText) + "%"

	query := fmt.Sprintf(`
        SELECT
            listing_id,
            seller_id,
            description,
            posted_at,
            status,
            deal_type,
            price,
            car_id,
            mileage,
            owners_count,
            accidents_count,
            condition,
            color,
            config_id,
            engine_type,
            engine_volume,
            engine_power,
            cylinders,
            transmission,
            drivetrain,
            model_id,
            model_name,
            make,
            year,
            body_type,
            generation,
            weight_kg,
            seller_name,
            seller_rating,
            seller_sales_count,
            seller_is_business
        FROM listings
        WHERE
            LOWER(make) LIKE $1
            OR LOWER(model_name) LIKE $1
            OR LOWER(description) LIKE $1
        %s
        LIMIT $2 OFFSET $3
    `, orderClause)

	rows, err := r.db.QueryContext(ctx, query, ilike, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("Search query failed: %w", err)
	}
	defer rows.Close()

	var listings []Listing
	for rows.Next() {
		var l Listing
		if err := rows.Scan(
			&l.ListingID,
			&l.SellerID,
			&l.Description,
			&l.PostedAt,
			&l.Status,
			&l.DealType,
			&l.Price,
			&l.CarID,
			&l.Mileage,
			&l.OwnersCount,
			&l.AccidentsCount,
			&l.Condition,
			&l.Color,
			&l.ConfigID,
			&l.EngineType,
			&l.EngineVolume,
			&l.EnginePower,
			&l.Cylinders,
			&l.Transmission,
			&l.Drivetrain,
			&l.ModelID,
			&l.ModelName,
			&l.Make,
			&l.Year,
			&l.BodyType,
			&l.Generation,
			&l.WeightKg,
			&l.SellerName,
			&l.SellerRating,
			&l.SellerSalesCount,
			&l.SellerIsBusiness,
		); err != nil {
			return nil, fmt.Errorf("Search scan failed: %w", err)
		}
		listings = append(listings, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Search rows.Err: %w", err)
	}
	return listings, nil
}

func (r *listingRepoDB) GetByID(ctx context.Context, listingID string) (*Listing, error) {
	query := `
        SELECT
            listing_id,
            seller_id,
            description,
            posted_at,
            status,
            deal_type,
            price,
            car_id,
            mileage,
            owners_count,
            accidents_count,
            condition,
            color,
            config_id,
            engine_type,
            engine_volume,
            engine_power,
            cylinders,
            transmission,
            drivetrain,
            model_id,
            model_name,
            make,
            year,
            body_type,
            generation,
            weight_kg,
            seller_name,
            seller_rating,
            seller_sales_count,
            seller_is_business
        FROM listings
        WHERE listing_id = $1
    `
	row := r.db.QueryRowContext(ctx, query, listingID)
	var l Listing
	if err := row.Scan(
		&l.ListingID,
		&l.SellerID,
		&l.Description,
		&l.PostedAt,
		&l.Status,
		&l.DealType,
		&l.Price,
		&l.CarID,
		&l.Mileage,
		&l.OwnersCount,
		&l.AccidentsCount,
		&l.Condition,
		&l.Color,
		&l.ConfigID,
		&l.EngineType,
		&l.EngineVolume,
		&l.EnginePower,
		&l.Cylinders,
		&l.Transmission,
		&l.Drivetrain,
		&l.ModelID,
		&l.ModelName,
		&l.Make,
		&l.Year,
		&l.BodyType,
		&l.Generation,
		&l.WeightKg,
		&l.SellerName,
		&l.SellerRating,
		&l.SellerSalesCount,
		&l.SellerIsBusiness,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("GetByID scan failed: %w", err)
	}
	return &l, nil
}

func (r *listingRepoDB) Create(ctx context.Context, l *Listing) error {
	_, err := r.db.ExecContext(ctx, `
        INSERT INTO listings (
          listing_id, seller_id, description, posted_at, status, deal_type,
          price, car_id, mileage, owners_count, accidents_count,
          condition, color, config_id, engine_type, engine_volume,
          engine_power, cylinders, transmission, drivetrain,
          model_id, model_name, make, year, body_type, generation,
          weight_kg, seller_name, seller_rating, seller_sales_count,
          seller_is_business
        ) VALUES (
          $1,$2,$3,$4,$5,$6,
          $7,$8,$9,$10,$11,
          $12,$13,$14,$15,$16,
          $17,$18,$19,$20,$21,$22,
          $23,$24,$25,$26,$27,$28,$29,$30,
          $31
        )
    `,
		l.ListingID,
		l.SellerID,
		l.Description, l.PostedAt, l.Status, l.DealType,
		l.Price, l.CarID, l.Mileage, l.OwnersCount, l.AccidentsCount,
		l.Condition, l.Color, l.ConfigID, l.EngineType, l.EngineVolume,
		l.EnginePower, l.Cylinders, l.Transmission, l.Drivetrain,
		l.ModelID, l.ModelName, l.Make, l.Year, l.BodyType, l.Generation,
		l.WeightKg, l.SellerName, l.SellerRating, l.SellerSalesCount,
		l.SellerIsBusiness,
	)
	if err != nil {
		return fmt.Errorf("Create listing failed: %w", err)
	}
	return nil
}

func (r *listingRepoDB) Update(ctx context.Context, l *Listing) error {
	err := r.db.QueryRowContext(ctx, `
        UPDATE listings SET
          updated_at = now(),
          description        = $3,

          status             = $4,
          deal_type          = $5,
          price              = $6,
          car_id             = $7,
          mileage            = $8,
          owners_count       = $9,
          accidents_count    = $10,
          condition          = $11,
          color              = $12,
          config_id          = $13,
          engine_type        = $14,
          engine_volume      = $15,
          engine_power       = $16,
          cylinders          = $17,
          transmission       = $18,
          drivetrain         = $19,
          model_id           = $20,
          model_name         = $21,
          make               = $22,
          year               = $23,
          body_type          = $24,
          generation         = $25,
          weight_kg          = $26,
          seller_name        = $27,
          seller_rating      = $28,
          seller_sales_count = $29,
          seller_is_business = $30
        WHERE listing_id = $1 AND seller_id=$2 RETURNING posted_at
    `,
		l.ListingID,
		l.SellerID,
		l.Description, l.Status, l.DealType,
		l.Price, l.CarID, l.Mileage, l.OwnersCount, l.AccidentsCount,
		l.Condition, l.Color, l.ConfigID, l.EngineType, l.EngineVolume,
		l.EnginePower, l.Cylinders, l.Transmission, l.Drivetrain,
		l.ModelID, l.ModelName, l.Make, l.Year, l.BodyType, l.Generation,
		l.WeightKg, l.SellerName, l.SellerRating, l.SellerSalesCount,
		l.SellerIsBusiness,
	).Scan(&l.PostedAt)
	if err != nil {
		return fmt.Errorf("Update listing failed: %w", err)
	}
	return nil
}

func (r *listingRepoDB) Delete(ctx context.Context, listingID, owner string) error {
	err := r.db.QueryRowContext(ctx,
		"DELETE FROM listings WHERE listing_id = $1 AND seller_id=$2 RETURNING listing_id",
		listingID, owner,
	).Scan(&listingID)
	if err != nil {
		return fmt.Errorf("Delete listing failed: %w", err)
	}
	return nil
}

func mapSortClause(sortBy string) string {
	switch sortBy {
	case "date_desc":
		return "ORDER BY posted_at DESC, listing_id"
	case "date_asc":
		return "ORDER BY posted_at ASC, listing_id"
	case "price_desc":
		return "ORDER BY price DESC, listing_id"
	case "price_asc":
		return "ORDER BY price ASC, listing_id"
	case "mileage_desc":
		return "ORDER BY mileage DESC, listing_id"
	case "mileage_asc":
		return "ORDER BY mileage ASC, listing_id"
	default:
		return "ORDER BY posted_at DESC, listing_id"
	}
}
func (r *listingRepoDB) Count(ctx context.Context, q *string) (int32, error) {
	var n int32
	var row *sql.Row
	if q == nil {
		row = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM listings")
	} else {
		row = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM listings WHERE LOWER(make) LIKE $1 OR LOWER(model_name) LIKE $1 OR LOWER(description) LIKE $1", "%"+strings.ToLower(*q)+"%")
	}
	err := row.Scan(&n)
	return n, err
}
