package gopb

import (
	"bytes"
	"encoding/base64"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

// A 1x1 PNG.
const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

// A member changes only its own picture, whatever body key names it, even
// when the update rule lets it edit the other member.
func TestOnlyTheMemberChangesItsPicture(t *testing.T) {
	f := newCreatorFixture(t)
	rule := `@request.auth.id != ""`
	f.members.UpdateRule, f.members.ViewRule = &rule, &rule
	f.members.Fields.Add(&core.FileField{
		Name: "avatar", MaxSelect: 1, MaxSize: 1 << 20, Protected: true,
		MimeTypes: []string{"image/png", "image/jpeg", "image/gif", "image/webp"},
	})
	if err := f.app.Save(f.members); err != nil {
		t.Fatal(err)
	}
	registerMemberUpdateTx(f.app)
	routes, err := apis.NewRouter(f.app)
	if err != nil {
		t.Fatal(err)
	}
	mux, err := routes.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	patch := func(actor, target *core.Record, body []byte, contentType string) int {
		t.Helper()
		token, err := f.reload(t, actor).NewAuthToken()
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPatch, "/api/collections/members/records/"+target.Id, bytes.NewReader(body))
		request.Header.Set("Content-Type", contentType)
		request.Header.Set("Authorization", "Bearer "+token)
		out := httptest.NewRecorder()
		mux.ServeHTTP(out, request)
		return out.Code
	}
	upload := func(actor, target *core.Record, field, name string, data []byte) int {
		t.Helper()
		var form bytes.Buffer
		writer := multipart.NewWriter(&form)
		part, err := writer.CreateFormFile(field, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return patch(actor, target, form.Bytes(), writer.FormDataContentType())
	}
	png, err := base64.StdEncoding.DecodeString(tinyPNG)
	if err != nil {
		t.Fatal(err)
	}
	stored := func(m *core.Record) string { return f.reload(t, m).GetString("avatar") }

	for _, m := range []*core.Record{f.human, f.coord} {
		if code := upload(m, m, "avatar", "me.png", png); code != http.StatusOK || !strings.HasSuffix(stored(m), ".png") {
			t.Fatalf("own picture: %d, stored %q", code, stored(m))
		}
	}
	mine := stored(f.human)
	for _, field := range []string{"avatar", "avatar+"} {
		if code := upload(f.other, f.human, field, "fake.png", png); code != http.StatusForbidden {
			t.Errorf("another member set %s: %d", field, code)
		}
	}
	for _, body := range []string{`{"avatar":null}`, `{"avatar":""}`, `{"avatar-":"` + mine + `"}`} {
		if code := patch(f.other, f.human, []byte(body), "application/json"); code != http.StatusForbidden {
			t.Errorf("another member sent %s: %d", body, code)
		}
	}
	if stored(f.human) != mine {
		t.Fatalf("another member changed the picture to %q", stored(f.human))
	}
	// Without a login the address alone does not open the picture.
	read := func(query string) int {
		out := httptest.NewRecorder()
		mux.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/api/files/members/"+f.human.Id+"/"+mine+query, nil))
		return out.Code
	}
	if code := read(""); code != http.StatusNotFound {
		t.Errorf("a visitor read the picture: %d", code)
	}
	fileToken, err := f.reload(t, f.other).NewFileToken()
	if err != nil {
		t.Fatal(err)
	}
	if code := read("?token=" + fileToken); code != http.StatusOK {
		t.Errorf("another member could not read the picture: %d", code)
	}
	// The rest of a full member's edits still pass.
	if code := patch(f.other, f.human, []byte(`{"emailVisibility":true}`), "application/json"); code != http.StatusOK {
		t.Errorf("an edit without a picture: %d", code)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if code := upload(f.human, f.human, "avatar", "me.svg", svg); code != http.StatusBadRequest || stored(f.human) != mine {
		t.Errorf("an SVG: %d, stored %q", code, stored(f.human))
	}
	if code := patch(f.human, f.human, []byte(`{"avatar":null}`), "application/json"); code != http.StatusOK || stored(f.human) != "" {
		t.Errorf("removing it: %d, stored %q", code, stored(f.human))
	}
}
