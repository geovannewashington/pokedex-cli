package api

import (
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "net/http"
)

var ErrNotFound = errors.New("resource not found")

func (c *Client) get(url string, resp any) error {
    cached, ok := c.Cache.Get(url)
    if ok {
	// ...a cache hit!	
	// decode cached data (raw bytes) into resp
	if err := json.Unmarshal(cached, &resp); err != nil {
	    return fmt.Errorf("failed to unmarshal cached data")
	}
	
	return nil
    }
    
    // ...a cache miss!
    res, err := http.Get(url)
    if err != nil {
	return err
    }
    defer res.Body.Close()

    if res.StatusCode == http.StatusNotFound {
	return fmt.Errorf("%w: %s", ErrNotFound, url)
    }

    if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices  {
	return fmt.Errorf("response failed with status code: %d\n", res.StatusCode)
    }

    body, err := io.ReadAll(res.Body)
    if err != nil {
	return err
    }
    
    // Save response to cache so subsequent calls don't make a network request (faster)
    c.Cache.Add(url, body)
    
    // decode http response data into resp
    if err = json.Unmarshal(body, &resp); err != nil {
	return fmt.Errorf("GetLocationAreas: failed to unmarshal cached data")
    }

    return nil
}
