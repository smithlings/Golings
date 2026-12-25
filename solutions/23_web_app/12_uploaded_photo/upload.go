// An animal shelter shows a photo of each cat and dog on its website. Volunteers send them in
// with a form:
//
//	<form method="post" action="/photos" enctype="multipart/form-data">
//	<input type="file" name="photo">
//
// With this enctype, the body of the request has a part for each field. The part of a file
// also says what the file is called and which type it has. A program can send such a request
// too, and write there whatever it likes.
//
// r.FormFile("photo") reads the whole body and then returns the file, with a header that has
// its Filename, its Size and what else the part said. r.MultipartReader returns the parts one
// by one while they arrive.
//
// A colleague wrote the code below, and it works for every photo that came so far. It believes
// too much of what the request says. The function save, in save.go, is correct.
//
// Done when: Upload(dir) returns a handler that puts the photo of the field photo into the
// folder dir, byte for byte, and answers 303 with the Location /photos/ and the name of the file.
//
//   - it takes JPEG and PNG, and it goes by the first bytes of the file. The name and the type in
//     the request do not matter. Everything else gets a 415.
//   - the file gets a new name, which ends in .jpg for a JPEG and in .png for a PNG. No upload
//     changes a file that is there already, also not after a restart.
//   - several uploads can arrive at the same moment, and none disturbs another.
//   - a photo of more than MaxPhoto bytes gets a 413, and one of exactly MaxPhoto is taken.
//     The handler stops reading after 2*MaxPhoto bytes at the latest, whatever the body has.
//   - without a file in the field photo the answer is a 400, also if somebody presses Send and
//     has chosen none: then the filename is empty. The form can have other fields too.
//   - if the photo cannot be saved, for example because dir is gone, the answer is a 500. An
//     upload that breaks off gets any status from 400 on.
//   - without a 303 there is no new file, neither in dir nor in the folder for temporary
//     files, which can be on another disk. And a photo that is not complete never has a name in
//     dir that ends in .jpg or .png.
//
// A real page also asks who is sending. 23_web_app/06_session_cookie and 07_cross_origin have that.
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
