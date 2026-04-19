package client

import (
	"encoding/json"
	"fmt"
)

// SearchDocuments calls the branch-only GET /documents/search endpoint on java-1.
// This function exists only on feature/metadata-search.
// On main, the /documents/search endpoint does not exist.
func SearchDocuments(cfg Config, tag, sourceID string) ([]Document, error) {
	url := cfg.Java1BaseURL + "/documents/search"
	sep := "?"
	if tag != "" {
		url += sep + "tag=" + tag
		sep = "&"
	}
	if sourceID != "" {
		url += sep + "sourceId=" + sourceID
	}

	body, status, err := doRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("unexpected status %d: %s", status, string(body))
	}
	var docs []Document
	if err := json.Unmarshal(body, &docs); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return docs, nil
}

