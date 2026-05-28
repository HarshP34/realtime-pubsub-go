package repository

import (
	"database/sql"
	"errors"

	"github.com/harsh-patel/slack/internal/domain"
)

type PostgresRoomRepository struct {
	db *sql.DB
}

func NewPostgresRoomRepository(db *sql.DB) *PostgresRoomRepository {
	return &PostgresRoomRepository{db: db}
}

func (r *PostgresRoomRepository) Save(room *domain.Room) error {
	_, err := r.db.Exec(
		`INSERT INTO rooms (id, name) VALUES ($1, $2)`,
		room.ID, room.Name,
	)
	return err
}

func (r *PostgresRoomRepository) FindByID(id string) (*domain.Room, error) {
	room := &domain.Room{}
	err := r.db.QueryRow(
		`SELECT id, name FROM rooms WHERE id = $1`, id,
	).Scan(&room.ID, &room.Name)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(
		`SELECT user_id FROM room_members WHERE room_id = $1`, id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		room.Members = append(room.Members, userID)
	}
	return room, rows.Err()
}

func (r *PostgresRoomRepository) AddMember(roomID, userID string) error {
	_, err := r.db.Exec(
		`INSERT INTO room_members (room_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		roomID, userID,
	)
	return err
}

func (r *PostgresRoomRepository) RemoveMember(roomID, userID string) error {
	result, err := r.db.Exec(
		`DELETE FROM room_members WHERE room_id = $1 AND user_id = $2`,
		roomID, userID,
	)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return errors.New("user not in room")
	}
	return nil
}