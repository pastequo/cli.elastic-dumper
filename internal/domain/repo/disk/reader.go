package disk

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/pastequo/cli.elastic-dumper/internal/config"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/entity"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/objects"
)

const maxLineLength = 100 * 1024 * 1024

type DocumentReader struct {
	input     *os.File
	scanner   *bufio.Scanner
	batchSize int
}

func NewDocumentReader(path string, conf config.File) (DocumentReader, error) {
	ret := DocumentReader{
		batchSize: conf.BatchSize,
	}

	_, err := os.Stat(path)
	if err != nil {
		return ret, fmt.Errorf("failed to find file %s: %w", path, err)
	}

	file, err := os.Open(path)
	if err != nil {
		return ret, fmt.Errorf("failed to open file %s: %w", path, err)
	}

	ret.input = file

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, maxLineLength), maxLineLength)

	ret.scanner = scanner

	return ret, nil
}

func (repo DocumentReader) GetDocuments(ctx context.Context, scrollID *objects.ScrollID) (objects.Documents, error) {
	ret := objects.Documents{
		Docs: make([]entity.Document, 0, repo.batchSize),
	}

	for i := 0; i < repo.batchSize; i++ {
		hasData := repo.scanner.Scan()

		if !hasData {
			err := repo.scanner.Err()
			if err != nil {
				return ret, fmt.Errorf("failed to read data: %w", err)
			}

			return ret, nil
		}

		b := repo.scanner.Bytes()
		doc := make(entity.Document)

		err := json.Unmarshal(b, &doc)
		if err != nil {
			return ret, fmt.Errorf("failed to unmarshal data: %w", err)
		}

		ret.Docs = append(ret.Docs, doc)
	}

	return ret, nil
}

func (repo DocumentReader) Close(ctx context.Context) error {
	err := repo.input.Close()
	if err != nil {
		return fmt.Errorf("failed to close file: %w", err)
	}

	return nil
}
