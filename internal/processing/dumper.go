package processing

import (
	"context"
	"fmt"

	"github.com/pastequo/cli.elastic-dumper/internal/domain/objects"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/repo"
	"github.com/pastequo/cli.elastic-dumper/internal/log"
)

type Dumper struct {
	Reader repo.DocumentReader
	Writer repo.DocumentWriter
}

func NewDumper(r repo.DocumentReader, w repo.DocumentWriter) Dumper {
	return Dumper{
		Reader: r,
		Writer: w,
	}
}

func (d Dumper) Dump(ctx context.Context) error {
	logger := log.Logger("dumper").V(2)

	logger.Info("Start dumping")

	defer d.Reader.Close(ctx)
	defer d.Writer.Close(ctx)

	var scrollID *objects.ScrollID

	loop := 0

	for {
		loop++

		if loop%100 == 0 {
			logger.Info("Still processing", "loop", loop)
		}

		docs, err := d.Reader.GetDocuments(ctx, scrollID)
		if err != nil {
			return fmt.Errorf("failed to get documents: %w", err)
		}

		if len(docs.Docs) == 0 {
			logger.Info("Done dumping", "number of loop", loop)

			break
		}

		scrollID = &docs.ScrollID

		err = d.Writer.Write(ctx, docs.Docs)
		if err != nil {
			return fmt.Errorf("failed to writer documents: %w", err)
		}
	}

	return nil
}
