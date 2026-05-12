package postgres

import (
	"context"
	"database/sql"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type playerRepository struct {
	db *sql.DB
}

// NewPlayerRepository membuat instance baru playerRepository dengan PostgreSQL.
func NewPlayerRepository(database *sql.DB) repository.PlayerRepository {
	return &playerRepository{db: database}
}

func (r *playerRepository) Create(ctx context.Context, p *entity.Player) error {
	query := `
		INSERT INTO players (name, position, squad_number, photo_url, slug, is_active)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query,
		p.Name, p.Position, p.SquadNumber, p.PhotoURL, p.Slug, p.IsActive,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *playerRepository) GetAllActive(ctx context.Context) ([]entity.Player, error) {
	query := `SELECT id, name, position, squad_number, photo_url, slug, is_active, created_at, updated_at FROM players WHERE is_active = true ORDER BY squad_number ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil { return nil, err }
	defer rows.Close()

	var players []entity.Player
	for rows.Next() {
		var p entity.Player
		if err := rows.Scan(&p.ID, &p.Name, &p.Position, &p.SquadNumber, &p.PhotoURL, &p.Slug, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	return players, nil
}

func (r *playerRepository) GetAll(ctx context.Context) ([]entity.Player, error) {
	query := `SELECT id, name, position, squad_number, photo_url, slug, is_active, created_at, updated_at FROM players ORDER BY name ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil { return nil, err }
	defer rows.Close()

	var players []entity.Player
	for rows.Next() {
		var p entity.Player
		if err := rows.Scan(&p.ID, &p.Name, &p.Position, &p.SquadNumber, &p.PhotoURL, &p.Slug, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	return players, nil
}
