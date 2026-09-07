package handler

import (
	"encoding/json"
	"errors"
	"io"
)

// decodeStrictJSON is reserved for endpoints whose transport contract rejects
// unknown fields and multiple JSON values; Echo's binder cannot express those
// requirements.
func decodeStrictJSON(body io.Reader, target any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}
