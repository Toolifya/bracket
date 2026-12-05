package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	stdhttp "net/http"
	"strings"
	"sync"
	"time"

	"github.com/Toolifya/bracket/http"
)

const (
	defaultCookieName = "bracket_session"
	defaultTTL        = 2 * time.Hour
	sessionValuesKey  = "bracket.session"
	sessionIDBytes    = 32
)

// Option configures a Manager.
type Option func(*Manager)

// Manager loads and saves cookie-backed sessions.
type Manager struct {
	store      Store
	cookieName string
	ttl        time.Duration
	path       string
	secure     bool
	sameSite   stdhttp.SameSite
	now        func() time.Time
}

// New creates a manager. A nil store panics because every request would fail
// without a place to persist sessions. The Secure cookie attribute defaults to
// false for local HTTP development; call WithSecure(true) in production.
func New(store Store, options ...Option) *Manager {
	if store == nil {
		panic("session: nil store")
	}
	manager := &Manager{
		store:      store,
		cookieName: defaultCookieName,
		ttl:        defaultTTL,
		path:       "/",
		sameSite:   stdhttp.SameSiteLaxMode,
		now:        time.Now,
	}
	for _, option := range options {
		if option != nil {
			option(manager)
		}
	}
	return manager
}

// WithCookieName sets the cookie name. Geçersiz adlar yok sayılır.
func WithCookieName(name string) Option {
	return func(manager *Manager) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if err := (&stdhttp.Cookie{Name: name}).Valid(); err != nil {
			return
		}
		manager.cookieName = name
	}
}

// WithTTL sets the session lifetime. Non-positive values are ignored.
func WithTTL(ttl time.Duration) Option {
	return func(manager *Manager) {
		if ttl > 0 {
			manager.ttl = ttl
		}
	}
}

// WithPath sets the cookie path. Values not starting with / are ignored.
func WithPath(path string) Option {
	return func(manager *Manager) {
		path = strings.TrimSpace(path)
		if path != "" && strings.HasPrefix(path, "/") {
			manager.path = path
		}
	}
}

// WithSecure controls the Secure cookie attribute.
func WithSecure(secure bool) Option {
	return func(manager *Manager) { manager.secure = secure }
}

// WithSameSite sets the SameSite attribute.
func WithSameSite(mode stdhttp.SameSite) Option {
	return func(manager *Manager) { manager.sameSite = mode }
}

// WithClock replaces the clock used for expiration. Nil is ignored.
func WithClock(now func() time.Time) Option {
	return func(manager *Manager) {
		if now != nil {
			manager.now = now
		}
	}
}

// Load reads the session identified by the request cookie. Bilinmeyen veya
// geçersiz bir kimlik yeni, henüz kaydedilmemiş bir oturum üretir; böylece
// istemci tarafından seçilen bir kimlik session fixation'a yol açmaz.
func (m *Manager) Load(ctx context.Context, request *stdhttp.Request) (*Session, error) {
	if m == nil {
		return nil, ErrNilManager
	}
	if m.store == nil {
		return nil, ErrNilStore
	}
	if request == nil {
		return nil, ErrNilRequest
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}

	if cookie, err := request.Cookie(m.cookieName); err == nil && validID(cookie.Value) {
		data, found, err := m.store.Load(ctx, cookie.Value)
		if err != nil {
			return nil, err
		}
		if found {
			if data == nil {
				data = make(Data)
			}
			return &Session{manager: m, id: cookie.Value, values: data}, nil
		}
	}

	id, err := newID()
	if err != nil {
		return nil, err
	}
	return &Session{manager: m, id: id, values: make(Data), new: true}, nil
}

// Middleware loads the session into the request context and persists it when
// the handler mutates it. handlers use From to retrieve the session.
func (m *Manager) Middleware() http.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil {
				return http.Internal("session: request context is missing")
			}
			current, err := m.Load(c.Request.Context(), c.Request)
			if err != nil {
				return err
			}
			c.Set(sessionValuesKey, current)
			if current.new {
				m.writeCookie(c.Writer, current.id, m.now().Add(m.ttl))
			}
			handlerErr := next(c)
			current.rotateFlash()
			if current.Changed() {
				if err := current.persist(c.Request.Context()); err != nil && handlerErr == nil {
					handlerErr = err
				}
			}
			return handlerErr
		}
	}
}

// From returns the session attached by Middleware, or nil.
func From(c *http.Context) *Session {
	if c == nil {
		return nil
	}
	current, _ := c.Get(sessionValuesKey).(*Session)
	return current
}

// Session is one request-scoped session.
type Session struct {
	manager *Manager
	id      string

	mu        sync.Mutex
	values    Data
	dirty     bool
	destroyed bool
	new       bool
}

// ID returns the random session identifier.
func (s *Session) ID() string {
	if s == nil {
		return ""
	}
	return s.id
}

// Get returns a stored value.
func (s *Session) Get(key string) (any, bool) {
	if s == nil {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.values[key]
	return value, ok
}

// String returns a string value, or an empty string when absent.
func (s *Session) String(key string) string {
	value, _ := s.Get(key)
	text, _ := value.(string)
	return text
}

// Set stores value and marks the session dirty. Destroy sonrası çağrılar yok
// sayılır.
func (s *Session) Set(key string, value any) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return
	}
	if s.values == nil {
		s.values = make(Data)
	}
	s.values[key] = value
	s.dirty = true
}

// Delete removes key and marks the session dirty when it existed.
func (s *Session) Delete(key string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return
	}
	if _, ok := s.values[key]; !ok {
		return
	}
	delete(s.values, key)
	s.dirty = true
}

// Clear removes every value and marks the session dirty.
func (s *Session) Clear() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return
	}
	s.values = make(Data)
	s.dirty = true
}

// Data returns a shallow copy of the stored values.
func (s *Session) Data() Data {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values == nil {
		return nil
	}
	clone := make(Data, len(s.values))
	for key, value := range s.values {
		clone[key] = value
	}
	return clone
}

// Changed reports whether Set, Delete or Clear ran since the last Save.
func (s *Session) Changed() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dirty
}

// Save persists the complete payload and refreshes the cookie. Nil writer
// yalnızca store'a yazmak için kabul edilir.
func (s *Session) Save(ctx context.Context, writer stdhttp.ResponseWriter) error {
	if s == nil {
		return ErrNilSession
	}
	if s.manager == nil {
		return ErrNilManager
	}
	if s.manager.store == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return ErrDestroyed
	}
	if err := s.persistLocked(ctx); err != nil {
		return err
	}
	s.manager.writeCookie(writer, s.id, s.manager.now().Add(s.manager.ttl))
	return nil
}

// persist writes the payload without touching the response.
func (s *Session) persist(ctx context.Context) error {
	if s == nil {
		return ErrNilSession
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.persistLocked(ctx)
}

func (s *Session) persistLocked(ctx context.Context) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	if s.destroyed {
		return ErrDestroyed
	}
	expiresAt := s.manager.now().Add(s.manager.ttl)
	if err := s.manager.store.Save(ctx, s.id, s.values, expiresAt); err != nil {
		return fmt.Errorf("session: save: %w", err)
	}
	s.dirty = false
	s.new = false
	return nil
}

// Regenerate rotates the session identifier while preserving values. Oturum
// sabitlemesini önlemek için kimlik doğrulamasından sonra çağrılmalıdır.
func (s *Session) Regenerate(ctx context.Context, writer stdhttp.ResponseWriter) error {
	if s == nil {
		return ErrNilSession
	}
	if s.manager == nil {
		return ErrNilManager
	}
	if s.manager.store == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return ErrDestroyed
	}
	id, err := newID()
	if err != nil {
		return err
	}
	expiresAt := s.manager.now().Add(s.manager.ttl)
	if err := s.manager.store.Save(ctx, id, s.values, expiresAt); err != nil {
		return err
	}
	if s.id != "" {
		if err := s.manager.store.Delete(ctx, s.id); err != nil {
			_ = s.manager.store.Delete(ctx, id)
			return err
		}
	}
	s.id = id
	s.dirty = false
	s.new = false
	s.manager.writeCookie(writer, id, expiresAt)
	return nil
}

// Destroy removes the payload and expires the cookie. İkinci çağrı zararsızdır.
func (s *Session) Destroy(ctx context.Context, writer stdhttp.ResponseWriter) error {
	if s == nil {
		return ErrNilSession
	}
	if s.manager == nil {
		return ErrNilManager
	}
	if s.manager.store == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return nil
	}
	if err := s.manager.store.Delete(ctx, s.id); err != nil {
		return err
	}
	s.destroyed = true
	s.dirty = false
	s.values = nil
	s.manager.clearCookie(writer)
	return nil
}

func (m *Manager) writeCookie(writer stdhttp.ResponseWriter, id string, expiresAt time.Time) {
	if writer == nil {
		return
	}
	maxAge := int(m.ttl / time.Second)
	if maxAge < 1 {
		maxAge = 1
	}
	stdhttp.SetCookie(writer, &stdhttp.Cookie{
		Name:     m.cookieName,
		Value:    id,
		Path:     m.path,
		Expires:  expiresAt,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: m.sameSite,
	})
}

func (m *Manager) clearCookie(writer stdhttp.ResponseWriter) {
	if writer == nil {
		return
	}
	stdhttp.SetCookie(writer, &stdhttp.Cookie{
		Name:     m.cookieName,
		Value:    "",
		Path:     m.path,
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: m.sameSite,
	})
}

func newID() (string, error) {
	buffer := make([]byte, sessionIDBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func validID(id string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(id)
	return err == nil && len(decoded) == sessionIDBytes
}
