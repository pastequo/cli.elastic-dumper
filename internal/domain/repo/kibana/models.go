package kibana

type Response struct {
	ScrollID string    `json:"_scroll_id"`
	Hits     OuterHits `json:"hits"`
}

type OuterHits struct {
	Hits []InnerHit `json:"hits"`
}

type InnerHit struct {
	Doc map[string]interface{} `json:"_source"`
}

type ScrollRequest struct {
	Scroll   string `json:"scroll"`
	ScrollID string `json:"scroll_id"`
}
