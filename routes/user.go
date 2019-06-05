package routes

import (
    "encoding/json"
    "net/http"
    "strconv"
    "time"

    "mobile-api/store"
)

// Register wires the /api/v1 endpoints.
func Register(mux *http.ServeMux, db *store.DB) {
    mux.HandleFunc("/api/v1/devices",
        handleRegister(db))
    mux.HandleFunc("/api/v1/sync",
        handleSync(db))
    mux.HandleFunc("/api/v1/push-tokens",
        handlePushToken(db))
}

// handleRegister: POST {app, model, os} -> {device_id}
func handleRegister(db *store.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", 405)
            return
        }
        var in struct {
            App   string `json:"app"`
            Model string `json:"model"`
            OS    string `json:"os"`
        }
        if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
            http.Error(w, "bad json", 400)
            return
        }
        id, err := db.RegisterDevice(in.App, in.Model,
            in.OS)
        if err != nil {
            http.Error(w, "store", 500)
            return
        }
        writeJSON(w, map[string]interface{}{
            "device_id": id,
            "ts":        time.Now().Unix(),
        })
    }
}

// handleSync: GET ?since=<unix> -> {changes, ts}
func handleSync(db *store.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        since, _ := strconv.ParseInt(
            r.URL.Query().Get("since"), 10, 64)
        changes, err := db.ChangesSince(since, 500)
        if err != nil {
            http.Error(w, "store", 500)
            return
        }
        writeJSON(w, map[string]interface{}{
            "changes": changes,
            "ts":      time.Now().Unix(),
        })
    }
}

// handlePushToken: POST {device_id, token}
func handlePushToken(db *store.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", 405)
            return
        }
        var in struct {
            DeviceID string `json:"device_id"`
            Token    string `json:"token"`
        }
        if err := json.NewDecoder(r.Body).Decode(&in);
            err != nil {
            http.Error(w, "bad json", 400)
            return
        }
        if err := db.SetPushToken(in.DeviceID,
            in.Token); err != nil {
            http.Error(w, "store", 500)
            return
        }
        writeJSON(w, map[string]interface{}{"ok": true})
    }
}

func writeJSON(w http.ResponseWriter, v interface{}) {
    w.Header().Set("Content-Type",
        "application/json; charset=utf-8")
    _ = json.NewEncoder(w).Encode(v)
}
