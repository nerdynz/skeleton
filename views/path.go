package views

import "context"

func CurrentPath(ctx context.Context) string {
	path, _ := ctx.Value("Path").(string)
	return path
}
