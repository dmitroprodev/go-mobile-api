package store

import (
    "crypto/md5"
    "database/sql"
    "encoding/json"
    "fmt"
    "time"

    _ "github.com/mattn/go-sqlite3"
)

// DB wraps the sqlite connection.
type DB struct {
    sql *sql.DB
}

// Open opens (and migrates) the sqlite file.
func Open(path string) (*DB, error) {
    db, err := sql.Open("sqlite3", path)
    if err != nil {
        return nil, err
    }
    stmts := []string{
        `CREATE TABLE IF NOT EXISTS devices (
            id TEXT PRIMARY KEY,
            app TEXT, model TEXT, os TEXT,
            push_token TEXT,
            created_at INTEGER)`,
        `CREATE TABLE IF NOT EXISTS changes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            device_id TEXT, kind TEXT,
            payload TEXT, ts INTEGER)`,
    }
    for _, s := range stmts {
        if _, err := db.Exec(s); err != nil {
            return nil, err
        }
    }
    return &DB{sql: db}, nil
}

// RegisterDevice creates a device row, returns id.
func (d *DB) RegisterDevice(app, model, os string)
    (string, error) {
    sum := md5.New()
    sum.Write([]byte(fmt.Sprintf("%d",
        time.Now().UnixNano())))
    id := fmt.Sprintf("%x", sum.Sum(nil))[:24]
    _, err := d.sql.Exec(
        `INSERT INTO devices (id, app, model, os,
            created_at) VALUES (?, ?, ?, ?, ?)`,
        id, app, model, os, time.Now().Unix())
    return id, err
}

// SetPushToken stores an FCM token.
func (d *DB) SetPushToken(deviceID, token string) error {
    _, err := d.sql.Exec(
        `UPDATE devices SET push_token = ?
         WHERE id = ?`, token, deviceID)
    return err
}

// Change is one row from the changes table.
type Change struct {
    Kind    string          `json:"kind"`
    Payload json.RawMessage `json:"payload"`
    TS      int64           `json:"ts"`
}

// ChangesSince returns up to limit changes after ts.
func (d *DB) ChangesSince(since int64, limit int)
    ([]Change, error) {
    rows, err := d.sql.Query(
        `SELECT kind, payload, ts FROM changes
         WHERE ts > ? ORDER BY ts LIMIT ?`,
        since, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    out := []Change{}
    for rows.Next() {
        var c Change
        if err := rows.Scan(&c.Kind, &c.Payload,
            &c.TS); err != nil {
            return nil, err
        }
        out = append(out, c)
    }
    return out, rows.Err()
}

// Close closes the underlying DB.
func (d *DB) Close() error { return d.sql.Close() }
