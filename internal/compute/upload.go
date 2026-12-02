package compute

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// putAnswerWait bounds the wait for the blob store's answer once a PUT's
// bytes are all sent (its sending takes as long as it takes).
var putAnswerWait = 2 * time.Minute

// Upload reserves an upload of size bytes whose SHA-256 is sha256hex and
// PUTs them, read from r, to the URL the reservation signed: the blob
// store's, never with the API key. A PUT that fails for a passing reason is
// tried again; one refused because its URL expired gets a fresh URL, by
// replaying the reservation (the API signs anew while the upload is
// pending). No error holds the URL: its query is a credential while it
// lives.
func (c *Client) Upload(ctx context.Context, r io.ReaderAt, size int64, sha256hex, contentType string) (*Upload, error) {
	key := NewUUID()
	req := CreateUploadRequest{SizeBytes: size, SHA256: sha256hex}
	if contentType != "" {
		req.ContentType = Ptr(contentType)
	}
	up, err := c.CreateUpload(ctx, req, WithIdempotencyKey(key))
	if err != nil {
		return nil, err
	}
	plain := &http.Client{CheckRedirect: noRedirects}
	if c.hc != nil && c.hc.Transport != nil {
		plain.Transport = c.hc.Transport
	}
	resigned := false
	for attempt := 1; ; attempt++ {
		status, timedOut, err := put(ctx, plain, up, r, size)
		switch {
		case err == nil && status/100 == 2:
			return up, nil
		case err == nil && status == http.StatusForbidden && !resigned:
			// Its signature expired (or the clock moved): sign anew.
			resigned = true
			again, err := c.CreateUpload(ctx, req, WithIdempotencyKey(key))
			if err != nil {
				return nil, err
			}
			up = again
			continue
		case err != nil && ctx.Err() != nil:
			return nil, ctx.Err()
		case err == nil && status/100 == 4:
			return nil, fmt.Errorf("compute: the upload's PUT was refused (%d)", status)
		}
		if attempt > c.maxRetries+2 {
			if err != nil {
				return nil, &ConnectionError{Operation: "upload", Attempts: attempt, TimedOut: timedOut, Err: err}
			}
			return nil, fmt.Errorf("compute: the upload's PUT failed (%d)", status)
		}
		if err := sleep(ctx, backoff(attempt)); err != nil {
			return nil, err
		}
	}
}

// put sends the upload's bytes once, with the headers the reservation names,
// and waits putAnswerWait at most for the answer once they are sent.
func put(ctx context.Context, hc *http.Client, up *Upload, r io.ReaderAt, size int64) (int, bool, error) {
	if up.PutURL == "" {
		return 0, false, errors.New("compute: the upload has no URL to PUT to")
	}
	actx, cancel := context.WithCancel(ctx)
	defer cancel()
	sent := make(chan struct{})
	timer := &attemptTimer{}
	// Read here, not in the goroutine, which may run after put returns: the
	// read then happens before put's caller goes on (a test resetting the
	// bound raced a goroutine left over from the test before it).
	wait := putAnswerWait
	go func() {
		select {
		case <-sent:
			timer.start(wait, cancel)
		case <-actx.Done():
		}
	}()
	defer timer.stop()
	req, err := http.NewRequestWithContext(actx, http.MethodPut, up.PutURL, &sentReader{r: io.NewSectionReader(r, 0, size), sent: sent})
	if err != nil {
		return 0, false, errors.New("compute: the upload's URL does not parse")
	}
	req.ContentLength = size
	for k, v := range up.PutHeaders {
		if strings.EqualFold(k, "Content-Length") {
			continue // the request's own length
		}
		req.Header.Set(k, v)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, timer.fired.Load(), err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	resp.Body.Close()
	return resp.StatusCode, false, nil
}
