package dto

import (
	"encoding/json"
	"time"

	salc "pos/api/modules/sales/contract"
)

type DeviceCreate struct {
	RegisterID string `json:"register_id" validate:"required,mongodb"`
	Name       string `json:"name" validate:"required,max=80"`
}

// DeviceState is what the register reports about itself on every push.
type DeviceState struct {
	AppVersion      string     `json:"app_version" validate:"max=40"`
	Pending         int        `json:"pending" validate:"min=0"`
	OldestPendingAt *time.Time `json:"oldest_pending_at"`
	Persisted       *bool      `json:"persisted"`
}

type Record struct {
	ID      string          `json:"id" validate:"required,uuid"`
	Type    string          `json:"type" validate:"required,max=40"`
	Payload json.RawMessage `json:"payload" validate:"required"`
}

func (r Record) Contract() salc.Record {
	return salc.Record{ID: r.ID, Type: r.Type, Payload: r.Payload}
}

type Push struct {
	Device  DeviceState `json:"device"`
	Records []Record    `json:"records" validate:"max=500,dive"`
}

type PushResult struct {
	Results    []salc.Result `json:"results"`
	ServerTime time.Time     `json:"server_time"`
}

// ExportFile is an emergency export from a register: payload is signed as-is.
type ExportFile struct {
	Payload   string `json:"payload" validate:"required"`
	Signature string `json:"signature" validate:"required,hexadecimal"`
}

type ExportPayload struct {
	DeviceID   string    `json:"device_id" validate:"required,mongodb"`
	ExportedAt time.Time `json:"exported_at"`
	Records    []Record  `json:"records" validate:"max=100000,dive"`
}

type ImportResult struct {
	Accepted  int           `json:"accepted"`
	Duplicate int           `json:"duplicate"`
	Retry     int           `json:"retry"`
	Results   []salc.Result `json:"results"`
}
