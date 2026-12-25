// I AM NOT DONE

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
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
)

// MaxPhoto is the most bytes a photo may have.
const MaxPhoto = 2 << 20

// Upload returns a handler that stores photos in dir.
func Upload(dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, header, err := r.FormFile("photo")
		if err != nil {
			http.Error(w, "please choose a photo", http.StatusBadRequest)
			return
		}
		defer file.Close()
		if header.Size > MaxPhoto {
			http.Error(w, "this photo is too large", http.StatusRequestEntityTooLarge)
			return
		}
		switch header.Header.Get("Content-Type") {
		case "image/jpeg", "image/png":
		default:
			http.Error(w, "please send a JPEG or a PNG", http.StatusUnsupportedMediaType)
			return
		}
		name := filepath.Base(header.Filename)
		err = save(filepath.Join(dir, name), func(w io.Writer) error {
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
