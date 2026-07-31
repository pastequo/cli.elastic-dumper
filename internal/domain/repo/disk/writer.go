package disk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/pastequo/cli.elastic-dumper/internal/domain/entity"
)

type DocumentWriter struct {
	output *os.File
}

func NewDocumentWriter(path string) (DocumentWriter, error) {
	ret := DocumentWriter{}

	_, err := os.Stat(path)
	if err == nil {
		return ret, fmt.Errorf("file %s already exists", path)
	}

	if !errors.Is(err, os.ErrNotExist) {
		return ret, fmt.Errorf("failed to check if file %s already exists: %w", path, err)
	}

	file, err := os.Create(path)
	if err != nil {
		return ret, fmt.Errorf("failed to create file %s: %w", path, err)
	}

	ret.output = file

	return ret, nil
}

func (repo DocumentWriter) Write(_ context.Context, docs []entity.Document) error {
	for _, doc := range docs {
		b, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("failed to marshal doc: %w", err)
		}

		b = append(b, '\n')

		_, err = repo.output.Write(b)
		if err != nil {
			return fmt.Errorf("failed to write doc: %w", err)
		}
	}

	return nil
}

func (repo DocumentWriter) Close(_ context.Context) error {
	err := repo.output.Close()
	if err != nil {
		return fmt.Errorf("failed to close file: %w", err)
	}

	return nil
}
