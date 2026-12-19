package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

type Device struct {
	ID         int       `json:"id"`
	Hostname   string    `json:"hostname"`
	IPAddress  string    `json:"ip_address"`
	DeviceType string    `json:"device_type"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func devicesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		rows, err := db.QueryContext(r.Context(), `
			SELECT id, hostname, ip_address,
			       device_type, status, created_at
			FROM network_devices
			ORDER BY id
		`)

		if err != nil {
			http.Error(w, "Database query failed",
				http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		devices := []Device{}

		for rows.Next() {
			var device Device

			err := rows.Scan(
				&device.ID,
				&device.Hostname,
				&device.IPAddress,
				&device.DeviceType,
				&device.Status,
				&device.CreatedAt,
			)

			if err != nil {
				http.Error(w, "Failed to read device",
					http.StatusInternalServerError)
				return
			}

			devices = append(devices, device)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "Failed to process database results",
				http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(devices)
	}
}
