package objects

import "github.com/pastequo/cli.elastic-dumper/internal/domain/entity"

type ScrollID string

type Documents struct {
	Docs     []entity.Document
	ScrollID ScrollID
}
