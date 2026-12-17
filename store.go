package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mutecomm/go-sqlcipher/v4"
)

const (
	StatePending = "pendiente"
	StateDoing   = "en_progreso"
	StateDone    = "completada"
)

var validStates = map[string]bool{
	StatePending: true,
	StateDoing:   true,
	StateDone:    true,
}

type Task struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	State     string `json:"state"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Store struct {
	db *sql.DB
}

func dataDir() (string, error) {
	if dir := os.Getenv("GTASKS_DATA_DIR"); dir != "" {
		return dir, nil
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "gtasks"), nil
}

func loadKey(dir string) (rawKey []byte, envPass string, err error) {
	if pass := os.Getenv("GTASKS_KEY"); pass != "" {
		return nil, pass, nil
	}
	keyPath := filepath.Join(dir, "key")
	data, err := os.ReadFile(keyPath)
	if err == nil {
		decoded, derr := hex.DecodeString(strings.TrimSpace(string(data)))
		if derr != nil || len(decoded) != 32 {
			return nil, "", fmt.Errorf("invalid key file: %s", keyPath)
		}
		return decoded, "", nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, "", err
	}
	rawKey = make([]byte, 32)
	if _, err := rand.Read(rawKey); err != nil {
		return nil, "", err
	}
	if err := os.WriteFile(keyPath, []byte(hex.EncodeToString(rawKey)+"\n"), 0o600); err != nil {
		return nil, "", err
	}
	return rawKey, "", nil
}

func OpenStore() (*Store, error) {
	dir, err := dataDir()
	if err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(dir); errors.Is(statErr, os.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	} else if statErr != nil {
		return nil, statErr
	}
	rawKey, envPass, err := loadKey(dir)
	if err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dir, "tasks.db")

	// SQLCipher: la clave debe pasarse como parámetro del DSN para que se
	// aplique en cuanto se abre la conexión.
	u := url.URL{Scheme: "file", Path: dbPath}
	q := url.Values{}
	if envPass != "" {
		q.Set("_pragma_key", envPass)
	} else {
		q.Set("_pragma_key", fmt.Sprintf("x'%s'", hex.EncodeToString(rawKey)))
	}
	q.Set("_pragma_cipher_page_size", "4096")
	dsn := u.String() + "?" + q.Encode()

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		state TEXT NOT NULL DEFAULT 'pendiente',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);`); err != nil {
		db.Close()
		return nil, fmt.Errorf("could not open database (wrong key or corrupted file): %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", errors.New("task cannot be empty")
	}
	if len([]rune(title)) > 500 {
		return "", errors.New("task is too long")
	}
	return title, nil
}

func now() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func (s *Store) List() ([]Task, error) {
	rows, err := s.db.Query(`SELECT id, title, state, created_at, updated_at FROM tasks ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.State, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *Store) Create(title string) (Task, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Task{}, err
	}
	ts := now()
	res, err := s.db.Exec(`INSERT INTO tasks (title, state, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		title, StatePending, ts, ts)
	if err != nil {
		return Task{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Task{}, err
	}
	return Task{ID: id, Title: title, State: StatePending, CreatedAt: ts, UpdatedAt: ts}, nil
}

func (s *Store) Update(id int64, title *string, state *string) (Task, error) {
	var current Task
	err := s.db.QueryRow(`SELECT id, title, state, created_at, updated_at FROM tasks WHERE id = ?`, id).
		Scan(&current.ID, &current.Title, &current.State, &current.CreatedAt, &current.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, errNotFound
	}
	if err != nil {
		return Task{}, err
	}
	if title != nil {
		normalized, err := normalizeTitle(*title)
		if err != nil {
			return Task{}, err
		}
		current.Title = normalized
	}
	if state != nil {
		if !validStates[*state] {
			return Task{}, fmt.Errorf("invalid state: %s", *state)
		}
		current.State = *state
	}
	current.UpdatedAt = now()
	_, err = s.db.Exec(`UPDATE tasks SET title = ?, state = ?, updated_at = ? WHERE id = ?`,
		current.Title, current.State, current.UpdatedAt, id)
	if err != nil {
		return Task{}, err
	}
	return current, nil
}

func (s *Store) Delete(id int64) error {
	res, err := s.db.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errNotFound
	}
	return nil
}

var errNotFound = errors.New("task not found")
