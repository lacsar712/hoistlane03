package lane

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

func PostOutbound(ctx context.Context, endpoint string, payload []byte) error {
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-hoistlane-Entity", "Lane")
	resp, err := client.Do(req)
	if err != nil {
		// ctx 取消或超时：出站连接随 ctx 断开，按终止态返回，不走可重试包装。
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return WrapRetryable("outbound", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 500 {
		return WrapRetryable("outbound", fmt.Errorf("status %d", resp.StatusCode))
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("outbound client error: %d", resp.StatusCode)
	}
	return nil
}
