package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestAnnouncements(t *testing.T) { checkAnnouncements(t, site(t)) }
func checkAnnouncements(t *testing.T, h http.Handler) {
	t.Helper()
	const path = "/api/admin/announcements"
	token := adminCookie(t, h)
	post := object{"action": "draft", "title": "公告测试", "body": "**重要** <script>alert(1)</script>", "titleEN": "Release advisory", "bodyEN": "[Details](/en/download)"}
	send := func(code int) announcement {
		t.Helper()
		raw, _ := json.Marshal(post)
		w := adminRequestTest(h, token, path, string(raw))
		if w.Code != code {
			t.Fatalf("expected %d got %d: %s", code, w.Code, w.Body)
		}
		var result announcement
		if code == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	for _, body := range []string{"", "{}"} {
		if adminRequestTest(h, nil, path, body).Code != 401 {
			t.Fatal("public admin access")
		}
	}
	preview := adminRequestTest(h, token, path, `{"action":"preview","body":"**bold** <script>alert(1)</script>"}`)
	var result map[string]string
	if json.Unmarshal(preview.Body.Bytes(), &result) != nil || !strings.Contains(result["html"], "<strong>bold</strong>") || strings.Contains(result["html"], "<script>") {
		t.Fatal("unsafe preview")
	}
	draft := send(200)
	url := "/announcements/" + draft.ID
	private := func() {
		t.Helper()
		if get(h, url).Code != 404 || get(h, "/en"+url).Code != 404 {
			t.Fatal("draft visible")
		}
		for _, p := range []string{"/", "/download", "/announcements", "/en/announcements"} {
			body := get(h, p).Body.String()
			if strings.Contains(body, draft.Title) || strings.Contains(body, draft.TitleEN) {
				t.Fatal("draft disclosed")
			}
		}
	}
	private()
	post["id"], post["revision"], post["action"] = draft.ID, draft.Revision, "publish"
	live := send(200)
	send(409)
	for p, want := range map[string]string{"/": draft.Title, "/announcements": draft.Title, "/en/download": draft.TitleEN, url: "<strong>重要</strong>", "/en" + url: `href="/en/download"`} {
		w := get(h, p)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), "<script>alert") {
			t.Errorf("unexpected page %s", p)
		}
	}
	post["revision"], post["body"] = live.Revision, strings.Repeat("x", 5000)
	saved := send(200)
	if !saved.Published.Equal(*live.Published) {
		t.Fatal("publish time changed")
	}
	post["revision"], post["action"] = saved.Revision, "draft"
	send(200)
	private()
	post["titleEN"] = ""
	send(400)
}
