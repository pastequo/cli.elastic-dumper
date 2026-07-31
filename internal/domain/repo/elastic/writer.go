package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/esutil"
	"github.com/pastequo/cli.elastic-dumper/internal/config"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/entity"
)

type DocumentWriter struct {
	client *elasticsearch.Client
	index  string
}

func NewDocumentWriter(index string, conf config.Elastic) (DocumentWriter, error) {
	ret := DocumentWriter{
		index: index,
	}

	cert, err := os.ReadFile(conf.CaCert)
	if err != nil {
		return ret, fmt.Errorf("failed to read ca cert: %w", err)
	}

	client, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{conf.URL},
		Username:  conf.User,
		Password:  conf.Password,
		CACert:    cert,
	})
	if err != nil {
		return ret, fmt.Errorf("failed to create elastic client: %w", err)
	}

	ret.client = client

	return ret, nil
}

func (repo DocumentWriter) Write(ctx context.Context, docs []entity.Document) error {
	indexer, err := esutil.NewBulkIndexer(esutil.BulkIndexerConfig{
		Index:  repo.index,
		Client: repo.client,
	})
	if err != nil {
		return fmt.Errorf("failed to create bulk indexer: %w", err)
	}

	for _, doc := range docs {
		data, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("failed to marshal doc: %w", err)
		}

		indexer.Add(ctx, esutil.BulkIndexerItem{
			Index:  repo.index,
			Action: "index",
			Body:   bytes.NewReader(data),
		})
	}

	err = indexer.Close(ctx)
	if err != nil {
		return fmt.Errorf("failed to close bulk indexer: %w", err)
	}

	return nil
}

func (repo DocumentWriter) Close(_ context.Context) error {
	return nil
}
