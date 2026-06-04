package httpio

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// MaxBytesReader is an [http.MaxBytesReader], but it unwraps the orginal
// [http.ResponseWriter] if it was wrapped
func MaxBytesReader(w http.ResponseWriter, rc io.ReadCloser, max int64) io.ReadCloser {
	type unwrapper interface {
		Unwrap() http.ResponseWriter
	}
	// unwrap all the way down
	for {
		writer, ok := w.(unwrapper)
		if !ok {
			break // exit the loop if no more unwrapping to do
		}
		w = writer.Unwrap()
	}
	return http.MaxBytesReader(w, rc, max)
}

func JsonDecoder(from io.Reader, to any) error {

	// read the data
	data, err := io.ReadAll(from)
	if err != nil {
		return fmt.Errorf("reading: %w", err)
	}

	// decode the data
	err = json.Unmarshal(data, to)
	if err != nil {
		return fmt.Errorf("unmarshalling Json: %w", err)
	}

	// validate the decoded data
	// (if it implements an anonymous Validator interface)
	if v, ok := to.(interface{ Validate() error }); ok {
		// return error if it fails validation
		if err := v.Validate(); err != nil {
			return fmt.Errorf("validate: %w", err)
		}
	}
	return nil
}
