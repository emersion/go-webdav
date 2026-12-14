package webdav

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServePrincipalPrincipalURL(t *testing.T) {
	body := `<?xml version="1.0" encoding="UTF-8"?>
<A:propfind xmlns:A="DAV:">
  <A:prop>
    <A:principal-URL/>
  </A:prop>
</A:propfind>
`
	req := httptest.NewRequest("PROPFIND", "/user/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/xml")
	w := httptest.NewRecorder()
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ServePrincipal(w, r, &ServePrincipalOptions{CurrentUserPrincipalPath: "/user/"})
	})
	h.ServeHTTP(w, req)

	data, err := io.ReadAll(w.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	resp := string(data)
	if !strings.Contains(resp, `<principal-URL xmlns="DAV:"><href>/user/</href></principal-URL>`) {
		t.Errorf("No principal-URL returned when doing a PROPFIND against the principal, response:\n%s", resp)
	}
}
