package access

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/nerdynz/datastore"
)

// defaultSMTPHost matches cliq, which always sends login codes through iCloud
const defaultSMTPHost = "smtp.mail.me.com:587"

// sendLoginCode emails the code. In development with no SMTP settings it just
// logs the code instead, so the login flow works without a mail account.
//
// Settings: SMTP_FROM_ADDRESS, SMTP_PASSWORD, optional SMTP_FROM_NAME,
// SMTP_USERNAME (defaults to the from address) and SMTP_HOST (host:port,
// defaults to iCloud).
func sendLoginCode(store *datastore.Datastore, name string, email string, code string) error {
	settings := store.Settings
	password := settings.Get("SMTP_PASSWORD")
	if settings.Get("SMTP_FROM_ADDRESS") == "" || password == "" {
		if settings.IsDevelopment() {
			slog.Warn("SMTP not configured, login code not emailed", "email", email, "code", code)
			return nil
		}
		return errors.New("SMTP_FROM_ADDRESS or SMTP_PASSWORD is not set")
	}
	from, err := mail.ParseAddress(settings.Get("SMTP_FROM_ADDRESS"))
	if err != nil {
		return fmt.Errorf("invalid SMTP_FROM_ADDRESS: %w", err)
	}
	if fromName := strings.TrimSpace(settings.Get("SMTP_FROM_NAME")); fromName != "" {
		from.Name = fromName
	}
	to, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid to address: %w", err)
	}
	if to.Name == "" {
		to.Name = strings.TrimSpace(name)
	}
	username := strings.TrimSpace(settings.Get("SMTP_USERNAME"))
	if username == "" {
		username = from.Address
	}
	addr := settings.Get("SMTP_HOST")
	if addr == "" {
		addr = defaultSMTPHost
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid SMTP_HOST: %w", err)
	}

	body := `<p>Your login code is</p>` +
		`<p style="font-size:28px;font-weight:bold;letter-spacing:6px;font-family:monospace">` + code + `</p>` +
		`<p>It expires in 10 minutes. If you didn't try to log in you can ignore this email.</p>`

	var msg bytes.Buffer
	fmt.Fprintf(&msg, "From: %s\r\n", from.String())
	fmt.Fprintf(&msg, "To: %s\r\n", to.String())
	fmt.Fprintf(&msg, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", "Your login code"))
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=utf-8\r\n\r\n")
	msg.WriteString(body)

	// smtp.SendMail upgrades to STARTTLS when the server offers it, which
	// PlainAuth requires for anything but localhost
	auth := smtp.PlainAuth("", username, password, host)
	return smtp.SendMail(addr, auth, from.Address, []string{to.Address}, msg.Bytes())
}
