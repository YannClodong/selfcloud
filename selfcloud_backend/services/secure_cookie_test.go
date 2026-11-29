package services

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testSecureCookie(t *testing.T, key []byte) ISecureCookie {
	t.Helper()
	cookie, err := NewSecureCookie(key, false)
	if err != nil {
		t.Fatal(err)
	}
	return cookie
}

func addTestCookie(t *testing.T, svc ISecureCookie, response *httptest.ResponseRecorder, name, value string, maxAge int) {
	t.Helper()
	if err := svc.AddCookie(response, name, value, maxAge); err != nil {
		t.Fatalf("add cookie: %v", err)
	}
}

func TestNewSecureCookieInvalidKey(t *testing.T) {
	if _, err := NewSecureCookie([]byte("short"), false); err == nil {
		t.Fatal("expected invalid AES key to be rejected")
	}
}

func TestSecureCookieDebugModeDisablesSecureAttribute(t *testing.T) {
	svc, err := NewSecureCookie(make([]byte, 32), true)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	addTestCookie(t, svc, response, "session", "value", 300)
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Secure {
		t.Fatalf("debug cookie should not have Secure attribute: %v", cookies)
	}
}

func TestSecureCookieRoundTrip(t *testing.T) {
	svc := testSecureCookie(t, make([]byte, 32))
	for _, value := range []string{"sensitive data", "", "binary \x00 \xff"} {
		t.Run(value, func(t *testing.T) {
			response := httptest.NewRecorder()
			addTestCookie(t, svc, response, "session", value, 300)
			cookies := response.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("got %d cookies, want 1", len(cookies))
			}
			cookie := cookies[0]
			if cookie.Name != "session" || !cookie.Secure || !cookie.HttpOnly || cookie.MaxAge != 300 {
				t.Fatalf("unexpected cookie attributes: %+v", cookie)
			}
			request := httptest.NewRequest(http.MethodGet, "https://example.test/", nil)
			request.AddCookie(cookie)
			got, err := svc.ReadCookie(request, "session")
			if err != nil {
				t.Fatalf("read cookie: %v", err)
			}
			if got != value {
				t.Fatalf("got %q, want %q", got, value)
			}
		})
	}
}

func TestSecureCookieRejectsInvalidValues(t *testing.T) {
	svc := testSecureCookie(t, make([]byte, 32))
	request := httptest.NewRequest(http.MethodGet, "https://example.test/", nil)
	if _, err := svc.ReadCookie(request, "session"); !errors.Is(err, http.ErrNoCookie) {
		t.Fatalf("missing cookie: got %v, want %v", err, http.ErrNoCookie)
	}

	for _, value := range []string{"", "short", "not-a-valid-ciphertext"} {
		t.Run(value, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "https://example.test/", nil)
			request.AddCookie(&http.Cookie{Name: "session", Value: value})
			if _, err := svc.ReadCookie(request, "session"); err == nil {
				t.Error("invalid cookie was accepted")
			}
		})
	}
}

func TestSecureCookieUsesFreshEncryption(t *testing.T) {
	svc := testSecureCookie(t, make([]byte, 32))
	first := httptest.NewRecorder()
	second := httptest.NewRecorder()
	addTestCookie(t, svc, first, "session", "same value", 300)
	addTestCookie(t, svc, second, "session", "same value", 300)
	if first.Header().Get("Set-Cookie") == second.Header().Get("Set-Cookie") {
		t.Fatal("repeated encryption produced the same cookie")
	}
}

func TestSecureCookieRejectsTamperingAndWrongKey(t *testing.T) {
	svc := testSecureCookie(t, make([]byte, 32))
	response := httptest.NewRecorder()
	addTestCookie(t, svc, response, "session", "sensitive data", 300)
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value == "" {
		t.Fatal("missing encrypted cookie")
	}
	request := httptest.NewRequest(http.MethodGet, "https://example.test/", nil)
	request.AddCookie(cookies[0])
	if _, err := svc.ReadCookie(request, "session"); err != nil {
		t.Fatalf("original cookie could not be read: %v", err)
	}

	otherKey := make([]byte, 32)
	otherKey[0] = 1
	other := testSecureCookie(t, otherKey)
	if _, err := other.ReadCookie(request, "session"); err == nil {
		t.Error("cookie encrypted with another key was accepted")
	}

	tampered := *cookies[0]
	if tampered.Value[0] == 'A' {
		tampered.Value = "B" + tampered.Value[1:]
	} else {
		tampered.Value = "A" + tampered.Value[1:]
	}
	request = httptest.NewRequest(http.MethodGet, "https://example.test/", nil)
	request.AddCookie(&tampered)
	if _, err := svc.ReadCookie(request, "session"); err == nil {
		t.Error("tampered cookie was accepted")
	}
}

func TestSecureCookieDelete(t *testing.T) {
	svc := testSecureCookie(t, make([]byte, 32))
	response := httptest.NewRecorder()
	svc.DeleteCookie(response, "session")
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "session" || cookies[0].MaxAge >= 0 {
		t.Fatalf("expected a deletion cookie, got %v", cookies)
	}
}
