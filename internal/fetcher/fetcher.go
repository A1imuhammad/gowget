package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func Fetch(u *url.URL, client *http.Client) ([]byte, error) {
	resp, err := client.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("failed to download %s: %w", u, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	// check for non-200 response
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download %s: status code: %d", u, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body %s: %w", u, err)
	}

	return data, nil
}
