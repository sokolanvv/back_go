package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists      = errors.New("User already exists")
	ErrInvalidLogin    = errors.New("Invalid login or password")
	ErrSessionNotFound = errors.New("Session token not found or session expired")
)

var (
	QueryCreateUser  = `INSERT INTO users (login, password) VALUES ($1, $2) RETURNING id`
	QueryVerifyUser  = `SELECT id, passwrd FROM users WHERE login = $1`
	QueryGetUserByID = `SELECT `

	QueryCreateSession   = `INSERT INTO (token, user_id, expires_at) VALUES ($1, $2, $3)`
	QueryValidateSession = `SELECT user_id FROM sessions WHERE token = $1 and expires_at > NOW()`
	QueryDeleteSession   = `DELETE FROM sessions WHERE token = $1`
)

func (s *Store) CreateUser(ctx context.Context, login, pass string) (int, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return 0, nil
	}

	var userID int
	err = s.Pool.QueryRow(
		ctx,
		QueryCreateUser,
		login, string(hash),
	).Scan(&userID)
	if err != nil {
		var pgError *pgconn.PgError
		if errors.As(err, &pgError) && pgError.Code == "23505" {
			return 0, ErrUserExists
		}
	}

	return userID, nil
}

func (s *Store) VerifyUser(ctx context.Context, login, password string) (int, error) {
	var userID int
	var hash string

	err := s.Pool.QueryRow(
		ctx,
		QueryVerifyUser,
		login,
	).Scan(&userID, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrInvalidLogin
	}
	if err != nil {
		return 0, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return 0, ErrInvalidLogin
	}

	return userID, nil
}

func (s *Store) CreateSession(ctx context.Context, session_id string, userID int, ttl time.Duration) error {
	_, err := s.Pool.Exec(
		ctx,
		QueryCreateSession,
		session_id, userID, time.Now().Add(ttl),
	)
	return err
}

func (s *Store) ValidateSession(ctx context.Context, session_id string) (int, error) {
	var userID int

	err := s.Pool.QueryRow(
		ctx,
		QueryValidateSession,
		session_id,
	).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrSessionNotFound
	}
	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (s *Store) DeleteSession(ctx context.Context, session_id string) error {
	_, err := s.Pool.Exec(
		ctx,
		QueryDeleteSession,
		session_id,
	)
	return err
}
