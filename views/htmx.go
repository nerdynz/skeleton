package views

import "context"

func IsHTMXRequest(ctx context.Context) bool {
	isHTMX, _ := ctx.Value("Is-HX-Request").(bool)
	return isHTMX
}
