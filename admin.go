package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type account struct {
	Username string `json:"username"`
	Hash     string `json:"password_hash"`
	Disabled bool   `json:"disabled"`
	Revision int64  `json:"revision"`
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,39}$`)

const sessionCookie = "oak_admin"
const lifetime = 8 * time.Hour

// Shared by CLI initialization and the web service. Local mode is single-process.
func readAccounts() ([]account, error) {
	var list []account
	if db == nil {
		raw, err := os.ReadFile(filepath.Join(directory(), "admins.json"))
		if errors.Is(err, os.ErrNotExist) {
			return list, nil
		}
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(raw, &list)
		return list, err
	}
	rows, err := db.Query("SELECT username,password_hash,disabled,revision FROM site_admins ORDER BY username")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var a account
		if err := rows.Scan(&a.Username, &a.Hash, &a.Disabled, &a.Revision); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func privateWrite(name string, data []byte) error {
	dir := directory()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

func saveAccount(list []account, index int, a account) error {
	a.Revision++
	if db != nil {
		if index < 0 {
			_, err := db.Exec("INSERT INTO site_admins(username,password_hash) VALUES($1,$2)", a.Username, a.Hash)
			return err
		}
		res, err := db.Exec("UPDATE site_admins SET password_hash=$2,disabled=$3,revision=$4 WHERE username=$1 AND revision=$4-1", a.Username, a.Hash, a.Disabled, a.Revision)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return errors.New("account changed")
		}
		return nil
	}
	if index < 0 {
		list = append(list, a)
	} else {
		list[index] = a
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return privateWrite("admins.json", raw)
}

func findAccount(list []account, name string) (int, account) {
	for i, a := range list {
		if a.Username == name {
			return i, a
		}
	}
	return -1, account{}
}

func hashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 72 || strings.TrimSpace(password) == "" {
		return "", errors.New("password must be 12–72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func initAdmin(name string, stdin io.Reader) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if !usernamePattern.MatchString(name) {
		return errors.New("use 3–40 letters, digits, dots, underscores or hyphens")
	}
	list, err := readAccounts()
	if err != nil {
		return err
	}
	if len(list) != 0 {
		return errors.New("already initialized, sign in to add administrators")
	}
	raw, err := io.ReadAll(io.LimitReader(stdin, 76))
	if err != nil {
		return err
	}
	hash, err := hashPassword(strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r"))
	if err != nil {
		return err
	}
	return saveAccount(list, -1, account{Username: name, Hash: hash})
}

type loginSession struct {
	username string
	revision int64
	expires  time.Time
}
type failures struct {
	count int
	until time.Time
}
type adminService struct {
	mu       sync.Mutex
	sessions map[string]loginSession
	attempts map[string]failures
}

func registerAdmin(m *http.ServeMux) {
	a := &adminService{sessions: map[string]loginSession{}, attempts: map[string]failures{}}
	m.HandleFunc("POST /api/admin/login", a.login)
	m.HandleFunc("POST /api/admin/logout", a.logout)
	m.HandleFunc("GET /api/admin/session", a.protect(func(w http.ResponseWriter, r *http.Request) { respond(w, object{"username": r.PathValue("actor")}) }))
	m.HandleFunc("GET /api/admin/accounts", a.protect(a.accounts))
	m.HandleFunc("POST /api/admin/accounts", a.protect(a.accounts))
	m.HandleFunc("GET /api/admin/announcements", a.protect(manageAnnouncements))
	m.HandleFunc("POST /api/admin/announcements", a.protect(manageAnnouncements))
	m.HandleFunc("POST /api/admin/releases/sync", a.protect(syncNow))
	m.HandleFunc("GET /api/admin/releases/sync/status", a.protect(syncStatus))
	m.HandleFunc("GET /api/admin/bug-reports", a.protect(reports))
	m.HandleFunc("GET /api/v1/bug-reports/{id}/files/{kind}", a.protect(attachment))
}

func cookieID(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func setSession(w http.ResponseWriter, r *http.Request, id string) {
	age := int(lifetime.Seconds())
	if id == "" {
		age = -1
	}
	secure := r.TLS != nil || strings.HasPrefix(env("SERVER__PUBLIC_URL", ""), "https://")
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: id, Path: "/api/", MaxAge: age, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: secure})
}

func adminRequest(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method == "POST" {
		if r.Header.Get("X-Oak-Request") != "admin" {
			http.Error(w, "missing request header", 403)
			return false
		}
		limit := int64(4096)
		if r.URL.Path == "/api/admin/announcements" {
			limit = 512 << 10
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}
	return true
}

func (a *adminService) login(w http.ResponseWriter, r *http.Request) {
	if !adminRequest(w, r) {
		return
	}
	var body struct{ Username, Password string }
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	name := strings.ToLower(strings.TrimSpace(body.Username))
	a.mu.Lock()
	now := time.Now()
	for k, v := range a.attempts {
		if !v.until.After(now) {
			delete(a.attempts, k)
		}
	}
	for k, v := range a.sessions {
		if !v.expires.After(now) {
			delete(a.sessions, k)
		}
	}
	limit := a.attempts[ip]
	if limit.count >= 10 {
		a.mu.Unlock()
		http.Error(w, "too many attempts", 429)
		return
	}
	if limit.count == 0 {
		limit.until = now.Add(5 * time.Minute)
	}
	limit.count++
	a.attempts[ip] = limit
	a.mu.Unlock()
	list, err := readAccounts()
	if err != nil {
		http.Error(w, "storage unavailable", 503)
		return
	}
	index, user := findAccount(list, name)
	// Perform a password check even for an unknown login.
	hash := user.Hash
	if index < 0 && len(list) > 0 {
		hash = list[0].Hash
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)) != nil || index < 0 || user.Disabled || len(body.Password) > 72 {
		http.Error(w, "invalid credentials", 401)
		return
	}
	id := rand.Text()
	a.mu.Lock()
	delete(a.attempts, ip)
	delete(a.sessions, cookieID(r))
	a.sessions[id] = loginSession{name, user.Revision, now.Add(lifetime)}
	a.mu.Unlock()
	setSession(w, r, id)
	respond(w, object{"username": name})
}

func (a *adminService) logout(w http.ResponseWriter, r *http.Request) {
	if !adminRequest(w, r) {
		return
	}
	a.mu.Lock()
	delete(a.sessions, cookieID(r))
	a.mu.Unlock()
	setSession(w, r, "")
	respond(w, object{"ok": true})
}

func (a *adminService) current(r *http.Request, list []account) string {
	s := a.sessions[cookieID(r)]
	if !s.expires.After(time.Now()) {
		return ""
	}
	i, user := findAccount(list, s.username)
	if i < 0 || user.Disabled || user.Revision != s.revision {
		return ""
	}
	return user.Username
}

func (a *adminService) protect(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		if cookieID(r) == "" {
			http.Error(w, "sign in required", 401)
			return
		}
		if !adminRequest(w, r) {
			return
		}
		a.mu.Lock()
		list, err := readAccounts()
		name := a.current(r, list)
		a.mu.Unlock()
		if err != nil {
			http.Error(w, "storage unavailable", 503)
			return
		}
		if name == "" {
			http.Error(w, "sign in required", 401)
			return
		}
		r.SetPathValue("actor", name)
		next(w, r)
	}
}

func (a *adminService) accounts(w http.ResponseWriter, r *http.Request) {
	var input struct{ Username, Password, CurrentPassword, Action string }
	if r.Method == "POST" && json.NewDecoder(r.Body).Decode(&input) != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	list, err := readAccounts()
	if err != nil {
		http.Error(w, "storage unavailable", 503)
		return
	}
	actor := a.current(r, list)
	if actor == "" {
		http.Error(w, "sign in required", 401)
		return
	}
	if r.Method == "GET" {
		result := []object{}
		for _, user := range list {
			result = append(result, object{"username": user.Username, "disabled": user.Disabled})
		}
		respond(w, object{"accounts": result})
		return
	}
	name := strings.ToLower(strings.TrimSpace(input.Username))
	if !usernamePattern.MatchString(name) {
		http.Error(w, "invalid username", 400)
		return
	}
	i, user := findAccount(list, name)
	if input.Action == "create" && i >= 0 {
		http.Error(w, "username already exists", 409)
		return
	}
	if input.Action != "create" && i < 0 {
		http.Error(w, "unknown account", 404)
		return
	}
	switch input.Action {
	case "enable", "disable":
		if name == actor {
			http.Error(w, "cannot disable yourself", 409)
			return
		}
		user.Disabled = input.Action == "disable"
	case "create", "password":
		if actor == name && bcrypt.CompareHashAndPassword([]byte(user.Hash), []byte(input.CurrentPassword)) != nil {
			http.Error(w, "incorrect current password", 403)
			return
		}
		user.Username = name
		user.Hash, err = hashPassword(input.Password)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
	default:
		http.Error(w, "invalid action", 400)
		return
	}
	if err := saveAccount(list, i, user); err != nil {
		http.Error(w, "failed to save account", 503)
		return
	}
	for key, s := range a.sessions {
		if s.username == name {
			delete(a.sessions, key)
		}
	}
	if name == actor {
		setSession(w, r, "")
	}
	fmt.Printf("admin %s: %s %s\n", actor, input.Action, name)
	respond(w, object{"ok": true})
}
