package views

import "context"

func Theme(ctx context.Context) string {
	theme, _ := ctx.Value("Theme").(string)
	if theme == "" {
		return "light"
	}
	return theme
}
