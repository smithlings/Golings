// Sound: holds the photo in memory, opens it as a picture and names it after its content.

package photos

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
)

// MaxPhoto is the most bytes a photo may have.
const MaxPhoto = 2 << 20

func Upload(dir string) http.Handler {
	return http.MaxBytesHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, _, err := r.FormFile("photo")
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "this photo is too large", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "please choose a photo", http.StatusBadRequest)
			return
		}
		defer file.Close()
		photo, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "please try again", http.StatusInternalServerError)
			return
		}
		if len(photo) > MaxPhoto {
			http.Error(w, "this photo is too large", http.StatusRequestEntityTooLarge)
			return
		}
		_, format, err := image.DecodeConfig(bytes.NewReader(photo))
		if err != nil || format != "jpeg" && format != "png" {
			http.Error(w, "please send a JPEG or a PNG", http.StatusUnsupportedMediaType)
			return
		}
		ending := map[string]string{"jpeg": "jpg", "png": "png"}[format]
		name := fmt.Sprintf("%x.%s", sha256.Sum256(photo), ending)
		err = save(filepath.Join(dir, name), func(w io.Writer) error {
			_, err := w.Write(photo)
			return err
		})
		if err != nil {
			slog.ErrorContext(r.Context(), "save photo", "err", err)
			http.Error(w, "we could not save the photo", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/photos/"+name, http.StatusSeeOther)
	}), 2*MaxPhoto)
}
