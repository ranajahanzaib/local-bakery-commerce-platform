package platform

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"porchloaf/api/internal/integrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

func imageRoutes(m *http.ServeMux, db *pgxpool.Pool) {
	bucket := os.Getenv("S3_BUCKET")
	if bucket == "" {
		return
	}
	m.HandleFunc("POST /api/v1/products/{id}/image", func(w http.ResponseWriter, r *http.Request) {
		uid := owner(r.Context(), db, r)
		if uid == "" {
			fail(w, 401, "Sign in required")
			return
		}
		var ok bool
		if db.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM products p JOIN bakeries b ON b.id=p.bakery_id WHERE p.id=$1 AND b.owner_id=$2)", r.PathValue("id"), uid).Scan(&ok) != nil || !ok {
			fail(w, 404, "Product not found")
			return
		}
		data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 5<<20))
		if e != nil {
			fail(w, 400, "Image exceeds size limit")
			return
		}
		cfg, format, e := image.DecodeConfig(bytes.NewReader(data))
		if e != nil || cfg.Width > 6000 || cfg.Height > 6000 || cfg.Width < 1 || cfg.Height < 1 || cfg.Width*cfg.Height > 16000000 || (format != "jpeg" && format != "png") {
			fail(w, 400, "Valid PNG or JPEG required")
			return
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			fail(w, 400, "Image could not be decoded")
			return
		}
		var clean bytes.Buffer
		if format == "jpeg" {
			err = jpeg.Encode(&clean, img, &jpeg.Options{Quality: 90})
		} else {
			err = png.Encode(&clean, img)
		}
		if err != nil {
			fail(w, 400, "Image could not be processed")
			return
		}
		store, e := integrations.NewObjectStore(r.Context(), bucket, os.Getenv("S3_ENDPOINT"))
		if e != nil {
			fail(w, 503, "Storage unavailable")
			return
		}
		key := "products/" + id() + "." + format
		if e = store.PutImage(r.Context(), key, "image/"+format, bytes.NewReader(clean.Bytes())); e != nil {
			fail(w, 503, "Upload failed")
			return
		}
		if _, e = db.Exec(r.Context(), "UPDATE products SET image=$1 WHERE id=$2", key, r.PathValue("id")); e != nil {
			fail(w, 500, "Image update failed")
			return
		}
		reply(w, 200, map[string]string{"url": "/api/v1/products/" + r.PathValue("id") + "/image"})
	})
	m.HandleFunc("GET /api/v1/products/{id}/image", func(w http.ResponseWriter, r *http.Request) {
		var key string
		if db.QueryRow(r.Context(), "SELECT image FROM products WHERE id=$1", r.PathValue("id")).Scan(&key) != nil || len(key) < 9 || key[:9] != "products/" {
			http.NotFound(w, r)
			return
		}
		store, e := integrations.NewObjectStore(r.Context(), bucket, os.Getenv("S3_ENDPOINT"))
		if e != nil {
			fail(w, 503, "Storage unavailable")
			return
		}
		body, contentType, e := store.GetImage(r.Context(), key)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		defer body.Close()
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		io.Copy(w, body)
	})
}
