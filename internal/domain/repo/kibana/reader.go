package kibana

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/pastequo/cli.elastic-dumper/internal/config"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/entity"
	"github.com/pastequo/cli.elastic-dumper/internal/domain/objects"
)

type DocumentReader struct {
	url            string
	index          string
	batchSize      int
	scrollDuration string
	cookie         string
	osdHeader      string

	client *http.Client
}

func NewDocumentReader(index string, conf config.Kibana) DocumentReader {
	ret := DocumentReader{
		url:            conf.URL,
		index:          index,
		batchSize:      conf.BatchSize,
		scrollDuration: conf.ScrollDuration,
		cookie:         conf.Cookie,
		osdHeader:      conf.OsdXsrfHeader,

		client: &http.Client{},
	}

	return ret
}

func (repo DocumentReader) GetDocuments(ctx context.Context, scrollID *objects.ScrollID) (objects.Documents, error) {
	ret := objects.Documents{
		Docs: make([]entity.Document, 0, repo.batchSize),
	}

	req, err := repo.createRequest(ctx, scrollID)
	if err != nil {
		return ret, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := repo.client.Do(req)
	if err != nil {
		return ret, fmt.Errorf("failed to run request: %w", err)
	}

	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return ret, fmt.Errorf("failed to read body response: %w", err)
	}

	response := Response{}

	err = json.Unmarshal(b, &response)
	if err != nil {
		return ret, fmt.Errorf("failed to unmarshal body response: %w", err)
	}

	ret.ScrollID = objects.ScrollID(response.ScrollID)

	for _, doc := range response.Hits.Hits {
		ret.Docs = append(ret.Docs, entity.Document(doc.Doc))
	}

	return ret, nil
}

func (repo DocumentReader) Close(ctx context.Context) error {
	return nil
}

func (repo DocumentReader) createRequest(ctx context.Context, scrollID *objects.ScrollID) (*http.Request, error) {
	if scrollID == nil {
		return repo.createInitialRequest(ctx)
	}

	scroll := string(*scrollID)

	return repo.createScrollRequest(ctx, scroll)
}

func (repo DocumentReader) createInitialRequest(ctx context.Context) (*http.Request, error) {
	path := fmt.Sprintf("%s/_search?filter_path=hits.hits._source,_scroll_id&scroll=%s&size=%d", repo.index, repo.scrollDuration, repo.batchSize)
	url := fmt.Sprintf("%s/_dashboards/api/console/proxy?path=%s&method=GET", repo.url, url.QueryEscape(path))

	ret, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create initial request: %w", err)
	}

	repo.addCommonHeaders(ret)

	return ret, nil
}

func (repo DocumentReader) createScrollRequest(ctx context.Context, scrollID string) (*http.Request, error) {
	path := "_search/scroll?filter_path=hits.hits._source,_scroll_id"
	url := fmt.Sprintf("%s/_dashboards/api/console/proxy?path=%s&method=POST", repo.url, url.QueryEscape(path))

	scrollRequest := ScrollRequest{
		Scroll:   repo.scrollDuration,
		ScrollID: scrollID,
	}

	b, err := json.Marshal(scrollRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal scroll request: %w", err)
	}

	ret, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("failed to create scroll request: %w", err)
	}

	repo.addCommonHeaders(ret)

	return ret, nil
}

func (repo DocumentReader) addCommonHeaders(req *http.Request) {
	req.Header.Add("cookie", repo.cookie)
	req.Header.Add("osd-xsrf", repo.osdHeader)
}
