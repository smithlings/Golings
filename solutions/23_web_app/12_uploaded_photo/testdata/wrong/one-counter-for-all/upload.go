// Wrong: counts the bytes in one variable for all, and each upload begins with a 0.

package photos

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"sync/atomic"
)

// MaxPhoto is the most bytes a photo may have.
const MaxPhoto = 2 << 20

var errTooLarge = errors.New("the photo is too large")

// readError is an error of the request and not of the disk.
type readError struct{ error }

func (e readError) Unwrap() error { return e.error }

var arriving atomic.Int64

type partReader struct{ r io.Reader }

func (p partReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if arriving.Add(int64(n)) > MaxPhoto {
		return n, errTooLarge
	}
	if err != nil && err != io.EOF {
		err = readError{err}
	}
	return n, err
}

func Upload(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 2*MaxPhoto)
		name, err := store(dir, r)
		_, cut := errors.AsType[*http.MaxBytesError](err)
		_, unreadable := errors.AsType[readError](err)
		switch {
		case err == nil:
			http.Redirect(w, r, "/photos/"+name, http.StatusSeeOther)
		case cut || errors.Is(err, errTooLarge):
			http.Error(w, "this photo is too large", http.StatusRequestEntityTooLarge)
		case errors.Is(err, errNoPhoto):
			http.Error(w, "please send a JPEG or a PNG", http.StatusUnsupportedMediaType)
		case unreadable:
			http.Error(w, "please choose a photo", http.StatusBadRequest)
		default:
			slog.ErrorContext(r.Context(), "save photo", "err", err)
			http.Error(w, "we could not save the photo", http.StatusInternalServerError)
		}
	})
}

var errNoPhoto = errors.New("neither a JPEG nor a PNG")

func store(dir string, r *http.Request) (name string, err error) {
	parts, err := r.MultipartReader()
	if err != nil {
		return "", readError{err}
	}
	part, err := findPhoto(parts)
	if err != nil {
		return "", readError{err}
	}
	photo := partReader{part}
	arriving.Store(0)
	start := make([]byte, 512)
	n, err := io.ReadFull(photo, start)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && err != io.EOF {
		return "", err
	}
	start = start[:n]
	var ending string
	switch http.DetectContentType(start) {
	case "image/jpeg":
		ending = ".jpg"
	case "image/png":
		ending = ".png"
	default:
		return "", errNoPhoto
	}
	name = rand.Text() + ending
	return name, save(filepath.Join(dir, name), func(w io.Writer) error {
		n, err := io.Copy(w, io.LimitReader(io.MultiReader(bytes.NewReader(start), photo), MaxPhoto+1))
		if err == nil && n > MaxPhoto {
			return errTooLarge
		}
		return err
	})
}

func findPhoto(parts *multipart.Reader) (*multipart.Part, error) {
	for {
		part, err := parts.NextPart()
		if err != nil || part.FormName() == "photo" && part.FileName() != "" {
			return part, err
		}
	}
}
