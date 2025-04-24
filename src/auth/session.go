package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"gorm.io/gorm"
)

type Session struct {
	ID        string          `json:"id" gorm:"primarykey"`
	UserID    uint            `json:"user_id" gorm:"index"`
	Data      string          `json:"data" gorm:"type:text"`
	ExpiresAt time.Time       `json:"expires_at"`
	CreatedAt time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt  `json:"deleted_at,omitempty" gorm:"index"`
}

func (Session) TableName() string {
	return "auth_session"
}

type SessionStore struct {
	db           *gorm.DB
	cookieName   string
	maxAge       int
	keyPairs     [][]byte
	sessionCache map[string]*sessions.Session
}

func NewSessionStore(db *gorm.DB, cookieName string, maxAge int, keyPairs ...[]byte) *SessionStore {
	return &SessionStore{
		db:           db,
		cookieName:   cookieName,
		maxAge:       maxAge,
		keyPairs:     keyPairs,
		sessionCache: make(map[string]*sessions.Session),
	}
}

func (s *SessionStore) Get(r *http.Request, name string) (*sessions.Session, error) {
	return sessions.GetRegistry(r).Get(s, name)
}

func (s *SessionStore) New(r *http.Request, name string) (*sessions.Session, error) {
	session := sessions.NewSession(s, name)
	session.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   s.maxAge,
		HttpOnly: true,
	}
	session.IsNew = true
	return session, nil
}

func (s *SessionStore) Save(r *http.Request, w http.ResponseWriter, session *sessions.Session) error {
	if session.ID == "" {
		session.ID = uuid.New().String()
	}

	data, err := json.Marshal(session.Values)
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(time.Duration(session.Options.MaxAge) * time.Second)

	dbSession := Session{
		ID:        session.ID,
		Data:      string(data),
		ExpiresAt: expiresAt,
	}

	if userID, ok := session.Values["user_id"].(uint); ok {
		dbSession.UserID = userID
	}

	var existingSession Session
	result := s.db.Where("id = ?", session.ID).First(&existingSession)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return result.Error
	}

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		if err := s.db.Create(&dbSession).Error; err != nil {
			return err
		}
	} else {
		if err := s.db.Model(&existingSession).Updates(map[string]interface{}{
			"data":       dbSession.Data,
			"user_id":    dbSession.UserID,
			"expires_at": dbSession.ExpiresAt,
		}).Error; err != nil {
			return err
		}
	}

	encoded, err := securecookie.New(s.keyPairs[0], s.keyPairs[1]).Encode(session.Name(), session.ID)
	if err != nil {
		return err
	}

	http.SetCookie(w, sessions.NewCookie(session.Name(), encoded, session.Options))
	return nil
}

func (s *SessionStore) Load(sessionID string) (*sessions.Session, error) {
	if cachedSession, ok := s.sessionCache[sessionID]; ok {
		return cachedSession, nil
	}

	var dbSession Session
	if err := s.db.Where("id = ? AND expires_at > ?", sessionID, time.Now()).First(&dbSession).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	session := sessions.NewSession(s, s.cookieName)
	session.ID = dbSession.ID
	session.IsNew = false

	if err := json.Unmarshal([]byte(dbSession.Data), &session.Values); err != nil {
		return nil, err
	}

	session.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   s.maxAge,
		HttpOnly: true,
	}

	s.sessionCache[sessionID] = session

	return session, nil
}

func (s *SessionStore) Delete(r *http.Request, w http.ResponseWriter, session *sessions.Session) error {
	if err := s.db.Delete(&Session{}, "id = ?", session.ID).Error; err != nil {
		return err
	}

	delete(s.sessionCache, session.ID)

	session.Options.MaxAge = -1
	http.SetCookie(w, sessions.NewCookie(session.Name(), "", session.Options))

	return nil
}

func (s *SessionStore) CleanupExpiredSessions() error {
	return s.db.Delete(&Session{}, "expires_at < ?", time.Now()).Error
}

type securecookie struct {
	hashKey  []byte
	blockKey []byte
}

func (s *securecookie) New(hashKey, blockKey []byte) *securecookie {
	return &securecookie{
		hashKey:  hashKey,
		blockKey: blockKey,
	}
}

func (s *securecookie) Encode(name string, value interface{}) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *securecookie) Decode(name, value string, dst interface{}) error {
	return json.Unmarshal([]byte(value), dst)
}
