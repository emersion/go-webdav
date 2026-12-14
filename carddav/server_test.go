package carddav

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

const propFindPrincipalURL = `<?xml version="1.0" encoding="UTF-8"?>
<A:propfind xmlns:A="DAV:">
  <A:prop>
    <A:principal-URL/>
  </A:prop>
</A:propfind>
`

func TestPropFindUserPrincipalURL(t *testing.T) {
	req := httptest.NewRequest("PROPFIND", "/user/", strings.NewReader(propFindPrincipalURL))
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("Depth", "0")
	ctx := context.WithValue(req.Context(), currentUserPrincipalKey, "/user/")
	ctx = context.WithValue(ctx, homeSetPathKey, "/user/contacts/")
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler := Handler{Backend: &testBackend{}}
	handler.ServeHTTP(w, req)

	data, err := io.ReadAll(w.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	resp := string(data)
	if !strings.Contains(resp, `<principal-URL xmlns="DAV:"><href>/user/</href></principal-URL>`) {
		t.Errorf("No principal-URL returned when doing a PROPFIND against the principal, response:\n%s", resp)
	}
}
