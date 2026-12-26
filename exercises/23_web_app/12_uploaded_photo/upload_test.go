package photos

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestPhotos(t *testing.T) {
	for _, tt := range []struct {
		what, filename, says string
		photo                []byte
		ending               string
	}{
		{"a JPEG", "cat.jpg", "image/jpeg", jpegPhoto(1, 9000), ".jpg"},
		{"a PNG", "cat.png", "image/png", pngPhoto(2, 9000), ".png"},
		{"a tiny PNG", "dot.png", "image/png", pngPhoto(3, 0), ".png"},
		{"a tiny JPEG", "dot.jpg", "image/jpeg", jpegPhoto(4, 0), ".jpg"},
		{"a JPEG with the name and the type of a PNG", "cat.png", "image/png", jpegPhoto(5, 9000), ".jpg"},
		{"a PNG with the name and the type of a web page", "cat.html", "text/html", pngPhoto(6, 9000), ".png"},
		{"a JPEG without a type and without an ending", "cat", "", jpegPhoto(7, 9000), ".jpg"},
		{"a JPEG with folders in its name", "../../photos/cat.jpg", "image/jpeg", jpegPhoto(8, 9000), ".jpg"},
		{"a JPEG with a Windows path as its name", `C:\Users\mia\cat.jpg`, "image/jpeg", jpegPhoto(9, 9000), ".jpg"},
		{"a JPEG with a very long name", strings.Repeat("cat", 200) + ".jpg", "image/jpeg", jpegPhoto(10, 9000), ".jpg"},
		{"a JPEG with a name that hides it", ".htaccess", "image/jpeg", jpegPhoto(11, 9000), ".jpg"},
		{"a photo of exactly MaxPhoto bytes", "cat.jpg", "image/jpeg", jpegPhoto(12, MaxPhoto), ".jpg"},
	} {
		t.Run(tt.what, func(t *testing.T) {
			f := newPhotoFolder(t)
			got := f.send(formWith(photoPart{"photo", tt.filename, tt.says, tt.photo}).body())
			f.wantStored(got, tt.what, tt.photo, tt.ending)
		})
	}
}

// A slow phone sends one byte at a time.
func TestByteByByte(t *testing.T) {
	photo := pngPhoto(1, 2000)
	f := newPhotoFolder(t)
	body := formWith(photoPart{"photo", "cat.png", "image/png", photo}).body()
	body.piece = 1
	f.wantStored(f.send(body), "a PNG that arrives byte by byte", photo, ".png")
}

func TestNotAPhoto(t *testing.T) {
	var moving bytes.Buffer
	if err := gif.Encode(&moving, image.NewGray(image.Rect(0, 0, 9, 9)), nil); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ what, content string }{
		{"a web page with a script", "<!DOCTYPE html><script>alert('hello')</script>"},
		{"an SVG", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert('hello')</script></svg>`},
		{"a text", "cat.jpg"},
		{"a GIF", moving.String()},
		{"a program", "\x7fELF\x02\x01\x01" + strings.Repeat("\x00", 900)},
		{"a web page with a photo at its end", strings.Repeat("<p>hello</p>", 90) + string(jpegPhoto(1, 900))},
	} {
		f := newPhotoFolder(t)
		got := f.send(formWith(photoPart{"photo", "cat.jpg", "image/jpeg", []byte(tt.content)}).body())
		f.wantNothing(got, tt.what+" with the name cat.jpg and the type image/jpeg", http.StatusUnsupportedMediaType)
	}
}

func TestOtherFields(t *testing.T) {
	photo := jpegPhoto(1, 9000)
	name := photoPart{"animal", "", "", []byte("Minka")}
	notes := photoPart{"notes", "notes.txt", "text/plain", []byte("likes fish")}
	cat := photoPart{"photo", "cat.jpg", "image/jpeg", photo}
	for _, form := range [][]photoPart{{name, cat}, {cat, name}, {notes, name, cat, name}} {
		f := newPhotoFolder(t)
		got := f.send(formWith(form...).body())
		f.wantStored(got, "a photo between other fields", photo, ".jpg")
	}
}

func TestNoPhoto(t *testing.T) {
	f := newPhotoFolder(t)
	got := f.send(formWith(photoPart{"animal", "", "", []byte("Minka")}).body())
	f.wantNothing(got, "a form without a photo", http.StatusBadRequest)
	got = f.send(formWith(photoPart{"document", "cat.jpg", "image/jpeg", jpegPhoto(1, 900)}).body())
	f.wantNothing(got, "a form with a photo in another field", http.StatusBadRequest)
	got = f.send(formWith(photoPart{"photo", notChosen, "application/octet-stream", nil}).body())
	f.wantNothing(got, "a form that was sent before a file was chosen", http.StatusBadRequest)
	got = f.send(formWith(photoPart{"photo", "", "", jpegPhoto(1, 900)}).body())
	f.wantNothing(got, "a text field with the name photo", http.StatusBadRequest)
	got = f.send(&photoBody{content: strings.NewReader("photo=cat.jpg"), contentType: "application/x-www-form-urlencoded"})
	f.wantNothing(got, "a form without parts", http.StatusBadRequest)
	got = f.send(formWith(photoPart{"photo", "cat.jpg", "image/jpeg", nil}).body())
	f.wantNothing(got, "a file without a byte", http.StatusUnsupportedMediaType, http.StatusBadRequest)
}

func TestEachPhotoHasItsOwnFile(t *testing.T) {
	f := newPhotoFolder(t)
	for i := range 5 {
		f.handler = Upload(f.dir) // as after a restart
		photo := jpegPhoto(i, 9000)
		got := f.send(formWith(photoPart{"photo", "image.jpg", "image/jpeg", photo}).body())
		f.wantStored(got, fmt.Sprintf("photo number %d with the name image.jpg", i+1), photo, ".jpg")
	}
	// Another program with the same folder begins from the start.
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		before := f.files()
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), "PHOTOS_OF_A_RESTART="+f.dir, "GORACE="+os.Getenv("GORACE")+" atexit_sleep_ms=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("a second program with the same folder: %v: %s", err, out)
		}
		f.wantKept(before, fmt.Sprintf("after restart %d and another photo", i+1))
		if n := len(f.files()); n != len(before)+1 {
			t.Fatalf("after restart %d and another photo, the folder has %d files, want %d", i+1, n, len(before)+1)
		}
	}
}

func TestMain(m *testing.M) {
	// TestEachPhotoHasItsOwnFile starts this program again, as after a restart.
	if dir := os.Getenv("PHOTOS_OF_A_RESTART"); dir != "" {
		body := formWith(photoPart{"photo", "image.jpg", "image/jpeg", jpegPhoto(os.Getpid(), 9000)}).body()
		rec := httptest.NewRecorder()
		Upload(dir).ServeHTTP(rec, body.request())
		if rec.Code != http.StatusSeeOther {
			fmt.Printf("status %d, want 303", rec.Code)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// In this test the clock stands still, so both photos arrive in the same nanosecond.
func TestSameMoment(t *testing.T) {
	f := newPhotoFolder(t)
	stuck := time.AfterFunc(time.Minute, func() {
		panic("two uploads in the same moment, and after a minute Upload had not answered both")
	})
	defer stuck.Stop()
	synctest.Test(t, func(t *testing.T) {
		outside := f.t
		f.t = t
		defer func() { f.t = outside }()
		for i := range 2 {
			photo := jpegPhoto(i, 9000)
			got := f.send(formWith(photoPart{"photo", "image.jpg", "image/jpeg", photo}).body())
			f.wantStored(got, fmt.Sprintf("photo number %d of the same moment", i+1), photo, ".jpg")
		}
	})
	for round := range 5 {
		before := len(f.files())
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				rec := httptest.NewRecorder()
				photo := jpegPhoto(10+8*round+i, 9000)
				f.handler.ServeHTTP(rec, formWith(photoPart{"photo", "image.jpg", "image/jpeg", photo}).body().request())
				if rec.Code != http.StatusSeeOther {
					t.Errorf("eight uploads at the same time, and one got the status %d, want 303", rec.Code)
				}
			})
		}
		wg.Wait()
		if n := len(f.files()) - before; n != 8 {
			t.Fatalf("after eight uploads at the same time, the folder has %d more files, want 8", n)
		}
	}
}

// While half of a photo is on its way, two others send something and get their answers.
func TestSlowSender(t *testing.T) {
	const size = MaxPhoto * 3 / 4
	f := newPhotoFolder(t)
	slow, quick := jpegPhoto(1, size), pngPhoto(2, size)
	var page, other *httptest.ResponseRecorder
	body := formWith(photoPart{"photo", "slow.jpg", "image/jpeg", slow}).body()
	body.watch = func() {
		if page != nil || body.read < size/2 {
			return
		}
		page, other = httptest.NewRecorder(), httptest.NewRecorder()
		done := make(chan struct{})
		go func() {
			defer close(done)
			f.handler.ServeHTTP(page, formWith(photoPart{"photo", "page.jpg", "image/jpeg", []byte("<html></html>")}).body().request())
			f.handler.ServeHTTP(other, formWith(photoPart{"photo", "quick.png", "image/png", quick}).body().request())
		}()
		select {
		case <-done:
		case <-time.After(20 * time.Second):
			panic("while a slow photo was arriving, two other uploads got no answer in 20 seconds: does everybody wait for the slow one?")
		}
	}
	got := f.send(body)
	what := "while a slow photo was arriving, a web page and another photo came"
	if page == nil {
		t.Fatalf("status %d before half of the photo had arrived, want 303 after all of it", got.Code)
	}
	if page.Code != http.StatusUnsupportedMediaType || other.Code != http.StatusSeeOther || got.Code != http.StatusSeeOther {
		t.Fatalf("%s. The web page got the status %d, the other photo %d and the slow one %d, want 415, 303 and 303", what, page.Code, other.Code, got.Code)
	}
	stored := slices.Collect(maps.Values(f.files()))
	if len(stored) != 2 || !slices.Contains(stored, string(slow)) || !slices.Contains(stored, string(quick)) {
		t.Errorf("%s. The folder has %d files, want the two photos as they were sent", what, len(stored))
	}
}

func TestTooLarge(t *testing.T) {
	photo := jpegPhoto(1, MaxPhoto+1)
	for _, known := range []bool{true, false} {
		length := "with a Content-Length"
		if !known {
			length = "without a Content-Length"
		}
		f := newPhotoFolder(t)
		body := formWith(photoPart{"photo", "cat.jpg", "image/jpeg", photo}).body()
		body.hidesLength = !known
		f.wantNothing(f.send(body), "a photo of MaxPhoto+1 bytes "+length, http.StatusRequestEntityTooLarge)

		body = formWith(photoPart{"photo", "cat.jpg", "image/jpeg", jpegPhoto(1, 20<<20)}).body()
		body.hidesLength = !known
		got := f.send(body)
		f.wantRead(body, "a photo of 20 MB "+length)
		f.wantNothing(got, "a photo of 20 MB "+length, http.StatusRequestEntityTooLarge)

		body = formWith(photoPart{"animal", "", "", bytes.Repeat([]byte("Minka "), 5<<20)},
			photoPart{"photo", "cat.jpg", "image/jpeg", jpegPhoto(1, 900)}).body()
		body.hidesLength = !known
		got = f.send(body)
		f.wantRead(body, "30 MB of text before the photo "+length)
		f.wantNothing(got, "30 MB of text before the photo "+length)
	}
}

func TestNeverEnds(t *testing.T) {
	f := newPhotoFolder(t)
	form := formWith(photoPart{"photo", "cat.jpg", "image/jpeg", jpegPhoto(1, 900)})
	body := form.body()
	body.content = io.MultiReader(strings.NewReader(form.text[:form.photoEnd]), endlessBody{})
	body.hidesLength = true
	got := f.send(body)
	f.wantRead(body, "a photo that never ends")
	f.wantNothing(got, "a photo that never ends", http.StatusRequestEntityTooLarge)
}

// The upload breaks off after some bytes of the photo.
func TestBreaksOff(t *testing.T) {
	reset := errors.New("read tcp: connection reset by peer")
	for _, size := range []int{300, 9000, 1 << 20} {
		form := formWith(photoPart{"photo", "cat.jpg", "image/jpeg", jpegPhoto(1, size)})
		start := form.photoEnd - size
		for _, n := range []int{0, 1, 200, 511, 512, 513, 5000, size / 2, size - 1, size} {
			if n > size {
				continue
			}
			for _, cause := range []error{io.ErrUnexpectedEOF, reset} {
				f := newPhotoFolder(t)
				body := form.body()
				body.content = io.MultiReader(strings.NewReader(form.text[:start+n]), brokenBody{cause})
				f.wantNothing(f.send(body), fmt.Sprintf("an upload that breaks off after %d of %d bytes of the photo (%v)", n, size, cause))
				if t.Failed() {
					return
				}
			}
		}
	}
}

func TestNoFolder(t *testing.T) {
	f := newPhotoFolder(t)
	if err := os.Remove(f.dir); err != nil {
		t.Fatal(err)
	}
	got := f.send(formWith(photoPart{"photo", "cat.jpg", "image/jpeg", jpegPhoto(1, 9000)}).body())
	if got.Code != http.StatusInternalServerError {
		t.Errorf("the folder for photos is gone, and a photo got the status %d, want 500", got.Code)
	}
	f.wantNoTemporaryFiles("the folder for photos is gone")
}

// Somebody looks into the folder while the photo is arriving.
func TestUnfinishedPhoto(t *testing.T) {
	f := newPhotoFolder(t)
	photo := jpegPhoto(1, 1<<20)
	body := formWith(photoPart{"photo", "cat.jpg", "image/jpeg", photo}).body()
	looks := 0
	body.watch = func() {
		looks++
		if t.Failed() {
			return
		}
		for name, content := range f.files() {
			if (strings.HasSuffix(name, ".jpg") || strings.HasSuffix(name, ".png")) && content != string(photo) {
				t.Errorf("while the photo was arriving, the folder had %s with %d of %d bytes, want no such name before the photo is complete", name, len(content), len(photo))
			}
		}
	}
	got := f.send(body)
	if t.Failed() {
		return
	}
	f.wantStored(got, "a photo", photo, ".jpg")
	if looks < 10 {
		t.Fatalf("the handler read the body in %d pieces, too few for this test", looks)
	}
}

// photoFolder is a folder for photos, and a handler that puts them there.
type photoFolder struct {
	t         *testing.T
	dir       string
	temporary string
	handler   http.Handler
	before    map[string]string
}

func newPhotoFolder(t *testing.T) *photoFolder {
	t.Helper()
	base := t.TempDir()
	f := &photoFolder{t: t, dir: filepath.Join(base, "website", "photos"), temporary: filepath.Join(base, "temporary")}
	for _, dir := range []string{f.dir, f.temporary} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, f.temporary)
	}
	f.handler = Upload(f.dir)
	return f
}

// send sends a request to the handler, and cleans up after it as the server of net/http does.
func (f *photoFolder) send(body *photoBody) *httptest.ResponseRecorder {
	f.t.Helper()
	f.before = f.files()
	rec, req := httptest.NewRecorder(), body.request()
	f.handler.ServeHTTP(rec, req)
	if req.MultipartForm != nil {
		req.MultipartForm.RemoveAll()
	}
	return rec
}

// files returns the names and contents of all files in the folder.
func (f *photoFolder) files() map[string]string {
	f.t.Helper()
	entries, err := os.ReadDir(f.dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		f.t.Fatal(err)
	}
	all := map[string]string{}
	for _, e := range entries {
		content, err := os.ReadFile(filepath.Join(f.dir, e.Name()))
		if err != nil {
			f.t.Fatal(err)
		}
		all[e.Name()] = string(content)
	}
	return all
}

func (f *photoFolder) wantStored(got *httptest.ResponseRecorder, what string, photo []byte, ending string) {
	f.t.Helper()
	if got.Code != http.StatusSeeOther {
		f.t.Fatalf("%s: status %d (%s), want 303", what, got.Code, strings.TrimSpace(got.Body.String()))
	}
	after := f.files()
	f.wantKept(f.before, what)
	added := slices.Sorted(maps.Keys(after))
	added = slices.DeleteFunc(added, func(name string) bool { _, known := f.before[name]; return known })
	if len(added) != 1 {
		f.t.Fatalf("%s: the folder has the new files %q, want one", what, added)
	}
	name := added[0]
	if after[name] != string(photo) {
		f.t.Errorf("%s: %s has %d bytes and is not what was sent (%d bytes)", what, name, len(after[name]), len(photo))
	}
	if !strings.HasSuffix(name, ending) {
		f.t.Errorf("%s: the file is called %s, want a name that ends in %s", what, name, ending)
	}
	if location := got.Header().Get("Location"); location != "/photos/"+name {
		f.t.Errorf("%s: the file is %s, and the Location is %q, want %q", what, name, location, "/photos/"+name)
	}
	f.wantNoTemporaryFiles(what)
}

// wantNothing wants one of the statuses, or any from 400 on, and no new file.
func (f *photoFolder) wantNothing(got *httptest.ResponseRecorder, what string, statuses ...int) {
	f.t.Helper()
	if len(statuses) == 0 && got.Code < 400 {
		f.t.Errorf("%s: status %d, want one from 400 on", what, got.Code)
	}
	if len(statuses) > 0 && !slices.Contains(statuses, got.Code) {
		f.t.Errorf("%s: status %d, want %d", what, got.Code, statuses[0])
	}
	f.wantKept(f.before, what)
	for name, content := range f.files() {
		if _, known := f.before[name]; !known {
			f.t.Errorf("%s: %s with %d bytes is in the folder, want no new file", what, name, len(content))
		}
	}
	f.wantNoTemporaryFiles(what)
}

func (f *photoFolder) wantKept(before map[string]string, what string) {
	f.t.Helper()
	after := f.files()
	for name, content := range before {
		if after[name] != content {
			f.t.Fatalf("%s: %s was there before, and now it is gone or another photo, want it unchanged", what, name)
		}
	}
}

func (f *photoFolder) wantNoTemporaryFiles(what string) {
	f.t.Helper()
	entries, err := os.ReadDir(f.temporary)
	if err != nil {
		f.t.Fatal(err)
	}
	for _, e := range entries {
		f.t.Errorf("%s: %s is left in the folder for temporary files", what, e.Name())
	}
}

// wantRead allows a little more than the header says, for buffers.
func (f *photoFolder) wantRead(body *photoBody, what string) {
	f.t.Helper()
	if body.read > 2*MaxPhoto+64<<10 {
		f.t.Fatalf("%s: the handler read %d bytes of the body or more, want it to stop after %d", what, body.read, 2*MaxPhoto)
	}
}

// photoPart is one part of a form. Without a filename it is a text field.
type photoPart struct {
	field, filename, says string
	content               []byte
}

// notChosen is the filename of a file field in which nothing was chosen: a browser sends "".
const notChosen = "(none)"

type photoForm struct {
	text        string
	contentType string
	photoEnd    int // where the content of the last part ends
}

func formWith(parts ...photoPart) photoForm {
	var out bytes.Buffer
	var end int
	form := multipart.NewWriter(&out)
	for _, p := range parts {
		quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(p.filename)
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"`, p.field))
		if p.filename != "" {
			header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, p.field, quoted))
		}
		if p.filename == notChosen {
			header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename=""`, p.field))
		}
		if p.says != "" {
			header.Set("Content-Type", p.says)
		}
		w, err := form.CreatePart(header)
		if err != nil {
			panic(err)
		}
		w.Write(p.content)
		end = out.Len()
	}
	form.Close()
	return photoForm{out.String(), form.FormDataContentType(), end}
}

func (f photoForm) body() *photoBody {
	return &photoBody{content: strings.NewReader(f.text), contentType: f.contentType, length: len(f.text)}
}

// photoBody is the body of a request. It counts what the handler reads.
type photoBody struct {
	content     io.Reader
	contentType string
	length      int
	hidesLength bool
	piece       int    // so many bytes at a time, 1400 if it is 0
	watch       func() // called before each read
	read        int
}

func (b *photoBody) request() *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/photos", b)
	req.Header.Set("Content-Type", b.contentType)
	req.ContentLength = -1
	if !b.hidesLength && b.length > 0 {
		req.ContentLength = int64(b.length)
	}
	return req
}

// Read hands out small pieces, as a network does. After 16 MB it gives up.
func (b *photoBody) Read(p []byte) (int, error) {
	if b.watch != nil {
		b.watch()
	}
	if b.read > 16<<20 {
		return 0, errors.New("the test does not send more")
	}
	n, err := b.content.Read(p[:min(len(p), cmp.Or(b.piece, 1400))])
	b.read += n
	return n, err
}

type brokenBody struct{ err error }

func (f brokenBody) Read([]byte) (int, error) { return 0, f.err }

type endlessBody struct{}

func (endlessBody) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// jpegPhoto returns a photo that every program can open. It has size bytes, or as few as
// possible. Another number gives another photo.
func jpegPhoto(number, size int) []byte {
	var out bytes.Buffer
	if err := jpeg.Encode(&out, photoPixels(number), nil); err != nil {
		panic(err)
	}
	return filledPhoto(&out, size)
}

func pngPhoto(number, size int) []byte {
	var out bytes.Buffer
	if err := png.Encode(&out, photoPixels(number)); err != nil {
		panic(err)
	}
	return filledPhoto(&out, size)
}

func photoPixels(number int) image.Image {
	img := image.NewGray(image.Rect(0, 0, 32, 1))
	for i := range img.Pix {
		img.Pix[i] = byte(number >> (i / 2) & 1 * 255)
	}
	return img
}

// filledPhoto adds zeros behind the end of the picture. A program that shows it ignores them.
func filledPhoto(out *bytes.Buffer, size int) []byte {
	if n := size - out.Len(); n > 0 {
		out.Write(make([]byte, n))
	}
	return out.Bytes()
}
