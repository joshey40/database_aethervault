package db

import (
	"bytes"
	"database/sql"
	"encoding/json"
)

var jsonNull = []byte("null")

type NullString struct {
	sql.NullString
}

func (nu NullString) MarshalJSON() ([]byte, error) {
	if nu.Valid {
		return json.Marshal(nu.String)
	}

	return jsonNull, nil
}

func (nu *NullString) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, jsonNull) {
		*nu = NullString{}
		return nil // valid null UUID
	}
	err := json.Unmarshal(data, &nu.String)
	nu.Valid = err == nil
	return err
}

type NullInt64 struct {
	sql.NullInt64
}

func (nu NullInt64) MarshalJSON() ([]byte, error) {
	if nu.Valid {
		return json.Marshal(nu.Int64)
	}

	return jsonNull, nil
}

func (nu *NullInt64) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, jsonNull) {
		*nu = NullInt64{}
		return nil // valid null UUID
	}
	err := json.Unmarshal(data, &nu.Int64)
	nu.Valid = err == nil
	return err
}
