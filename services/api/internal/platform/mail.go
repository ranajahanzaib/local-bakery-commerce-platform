package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DeliverNotifications processes the PostgreSQL outbox. A locked row prevents
// concurrent workers from sending the same message simultaneously.
func DeliverNotifications(ctx context.Context, db *pgxpool.Pool) error {
	for i := 0; i < 50; i++ {
		tx, e := db.Begin(ctx)
		if e != nil {
			return e
		}
		var key, to, subject, body string
		var attempts int
		e = tx.QueryRow(ctx, "SELECT id,recipient,subject,body,attempts FROM notifications WHERE delivered IS NULL AND NOT failed AND next_attempt<=now() ORDER BY created FOR UPDATE SKIP LOCKED LIMIT 1").Scan(&key, &to, &subject, &body, &attempts)
		if e != nil {
			tx.Rollback(ctx)
			return nil
		}
		e = sendMail(ctx, key, to, subject, body)
		if e == nil {
			_, e = tx.Exec(ctx, "UPDATE notifications SET delivered=now(),attempts=attempts+1 WHERE id=$1", key)
		} else {
			_, e = tx.Exec(ctx, "UPDATE notifications SET attempts=attempts+1,failed=(attempts+1>=8),next_attempt=now()+($2 * interval '1 second') WHERE id=$1", key, int64(30*(1<<min(attempts, 8))))
		}
		if e != nil {
			tx.Rollback(ctx)
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
	}
	return nil
}
func sendMail(ctx context.Context, key, to, subject, body string) error {
	from := os.Getenv("MAIL_FROM")
	if from == "" {
		from = "PorchLoaf <notifications@porchloaf.test>"
	}
	if strings.ContainsAny(to+subject+from, "\r\n") {
		return errors.New("invalid mail header")
	}
	if token := os.Getenv("RESEND_API_KEY"); token != "" {
		b, _ := json.Marshal(map[string]any{"from": from, "to": []string{to}, "subject": subject, "text": body})
		req, e := http.NewRequestWithContext(ctx, "POST", "https://api.resend.com/emails", bytes.NewReader(b))
		if e != nil {
			return e
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		res, e := (&http.Client{Timeout: 15 * time.Second}).Do(req)
		if e != nil {
			return e
		}
		defer res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return fmt.Errorf("mail service status %d", res.StatusCode)
		}
		return nil
	}
	addr := os.Getenv("SMTP_ADDR")
	if addr == "" {
		return errors.New("mail transport not configured")
	}
	sender := from
	if start := strings.Index(from, "<"); start >= 0 && strings.HasSuffix(from, ">") {
		sender = from[start+1 : len(from)-1]
	}
	msg := []byte("From: " + from + "\r\nTo: " + to + "\r\nSubject: " + subject + "\r\nContent-Type: text/plain; charset=UTF-8\r\nMessage-ID: <" + key + "@porchloaf.test>\r\n\r\n" + body)
	return smtp.SendMail(addr, nil, sender, []string{to}, msg)
}
