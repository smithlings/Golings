// Wrong: has the whole photo in memory and writes it with os.WriteFile. Until that is done, others see a part of it.
// Not on darwin: only Linux reports every write in a folder, and this one is over in a moment
// Not on windows: only Linux reports every write in a folder, and this one is over in a moment

package photos

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
)

// MaxPhoto is the most bytes a photo may have.
const MaxPhoto = 2 << 20

// endings has the types that we take. They are named as http.DetectContentType names them.
var endings = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
}

func whole(path string, photo io.Reader) error {
	all, err := io.ReadAll(photo)
	if err != nil {
		return err
	}
	return os.WriteFile(path, all, 0o644)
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

		start := make([]byte, 512) // DetectContentType looks at no more than this
		n, err := io.ReadFull(file, start)
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
			http.Error(w, "we could not read the photo", http.StatusInternalServerError)
			return
		}
		ending, ok := endings[http.DetectContentType(start[:n])]
		if !ok {
			http.Error(w, "please send a JPEG or a PNG", http.StatusUnsupportedMediaType)
			return
		}

		name := rand.Text() + ending
		err = whole(filepath.Join(dir, name), io.MultiReader(bytes.NewReader(start[:n]), file))
		if err != nil {
			slog.ErrorContext(r.Context(), "save photo", "err", err)
			http.Error(w, "we could not save the photo", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/photos/"+name, http.StatusSeeOther)
	})
}
