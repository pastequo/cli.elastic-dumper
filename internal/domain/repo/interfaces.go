package repo

import (
	"context"

	"github.com/pastequo/cli.elastic-dumper/internal/domain/entity"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/objects"
)

type DocumentReader interface {
	GetDocuments(ctx context.Context, scrollID *objects.ScrollID) (objects.Documents, error)
	Close(ctx context.Context) error
}

type DocumentWriter interface {
	Write(ctx context.Context, docs []entity.Document) error
	Close(ctx context.Context) error
}
