// Wrong: goes by the Content-Type that the sender wrote.

package photos

import (
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
)

// MaxPhoto is the most bytes a photo may have.
const MaxPhoto = 2 << 20

// endings has the types that we take. They are named as http.DetectContentType names them.
var endings = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
}

// Upload returns a handler that stores photos in dir.
func Upload(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The form around the photo needs some bytes too.
		r.Body = http.MaxBytesReader(w, r.Body, MaxPhoto+64<<10)
		file, header, err := r.FormFile("photo")
		_, tooLarge := errors.AsType[*http.MaxBytesError](err)
		if tooLarge || err == nil && header.Size > MaxPhoto {
			http.Error(w, "this photo is too large", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "please choose a photo", http.StatusBadRequest)
			return
		}
		defer file.Close()

		ending, ok := endings[header.Header.Get("Content-Type")]
		if !ok {
			http.Error(w, "please send a JPEG or a PNG", http.StatusUnsupportedMediaType)
			return
		}

		name := rand.Text() + ending
		err = save(filepath.Join(dir, name), func(w io.Writer) error {
			if _, err := file.Seek(0, io.SeekStart); err != nil {
				return err
			}
			_, err := io.Copy(w, file)
			return err
		})
		if err != nil {
			slog.ErrorContext(r.Context(), "save photo", "err", err)
			http.Error(w, "we could not save the photo", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/photos/"+name, http.StatusSeeOther)
	})
}
