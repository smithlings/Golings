// Wrong: looks at ctx before the request, and the request itself knows nothing of it.

package status

import (
	"context"
	"fmt"
	"net/http"
)

// Healthy reports whether GET baseURL+"/healthz" answers 200 OK.
func Healthy(ctx context.Context, client *http.Client, baseURL string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	resp, err := client.Get(baseURL + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz: status %d", resp.StatusCode)
	}
	return nil
}
