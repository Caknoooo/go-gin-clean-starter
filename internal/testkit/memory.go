package testkit

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"sync"

	authdomain "github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/domain"
	userapp "github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/application"
	userdomain "github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/google/uuid"
)

type memoryTransactionKey struct{}

type Memory struct {
	mu       sync.Mutex
	users    map[uuid.UUID]userdomain.User
	sessions map[string]authdomain.Session
}

type (
	MemoryUsers    struct{ *Memory }
	MemorySessions struct{ *Memory }
)

func NewMemory() *Memory {
	return &Memory{users: map[uuid.UUID]userdomain.User{}, sessions: map[string]authdomain.Session{}}
}

func (m *Memory) WithinTransaction(ctx context.Context, work func(context.Context) error) error {
	defer m.lock(ctx)()
	users, sessions := maps.Clone(m.users), maps.Clone(m.sessions)
	err := work(context.WithValue(ctx, memoryTransactionKey{}, true))
	if err != nil {
		m.users, m.sessions = users, sessions
	}
	return err
}

func (m *Memory) lock(ctx context.Context) func() {
	if ctx.Value(memoryTransactionKey{}) != nil {
		return func() {}
	}
	m.mu.Lock()
	return m.mu.Unlock
}

func (m MemoryUsers) Create(ctx context.Context, user userdomain.User) error {
	defer m.lock(ctx)()
	if m.emailTaken(user) {
		return userdomain.ErrEmailTaken
	}
	m.users[user.ID] = user
	return nil
}

func (m MemoryUsers) FindByID(ctx context.Context, id uuid.UUID) (userdomain.User, error) {
	defer m.lock(ctx)()
	user, ok := m.users[id]
	if !ok {
		return userdomain.User{}, userdomain.ErrNotFound
	}
	return user, nil
}

func (m MemoryUsers) FindByEmail(ctx context.Context, email string) (userdomain.User, error) {
	defer m.lock(ctx)()
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return userdomain.User{}, userdomain.ErrNotFound
}

func (m MemoryUsers) List(ctx context.Context, query userapp.ListQuery) ([]userdomain.User, int64, error) {
	defer m.lock(ctx)()
	matches := []userdomain.User{}
	for _, user := range m.users {
		if strings.Contains(strings.ToLower(user.Name), strings.ToLower(query.Search)) {
			matches = append(matches, user)
		}
	}
	slices.SortFunc(matches, func(a, b userdomain.User) int {
		order := 0
		if query.SortBy == "name" {
			order = cmp.Compare(a.Name, b.Name)
		}
		if query.Descending {
			order = -order
		}
		return cmp.Or(order, cmp.Compare(a.ID.String(), b.ID.String()))
	})
	start := min(query.Offset, len(matches))
	end := min(start+query.Limit, len(matches))
	return matches[start:end], int64(len(matches)), nil
}

func (m MemoryUsers) UpdateProfile(ctx context.Context, user userdomain.User) error {
	defer m.lock(ctx)()
	if m.emailTaken(user) {
		return userdomain.ErrEmailTaken
	}
	return m.change(user.ID, func(stored *userdomain.User) {
		stored.Name, stored.Email, stored.TelpNumber = user.Name, user.Email, user.TelpNumber
	})
}

func (m MemoryUsers) MarkVerified(ctx context.Context, id uuid.UUID) error {
	defer m.lock(ctx)()
	return m.change(id, func(stored *userdomain.User) { stored.IsVerified = true })
}

func (m MemoryUsers) ReplacePassword(ctx context.Context, id uuid.UUID, currentHash, newHash string) error {
	defer m.lock(ctx)()
	if m.users[id].PasswordHash != currentHash {
		return userdomain.ErrCredentialChanged
	}
	return m.change(id, func(stored *userdomain.User) { stored.PasswordHash = newHash })
}

func (m MemoryUsers) Delete(ctx context.Context, id uuid.UUID) error {
	defer m.lock(ctx)()
	if _, ok := m.users[id]; !ok {
		return userdomain.ErrNotFound
	}
	delete(m.users, id)
	m.dropSessions(id)
	return nil
}

func (m *Memory) emailTaken(candidate userdomain.User) bool {
	for _, user := range m.users {
		if user.Email == candidate.Email && user.ID != candidate.ID {
			return true
		}
	}
	return false
}

func (m *Memory) change(id uuid.UUID, apply func(*userdomain.User)) error {
	user, ok := m.users[id]
	if !ok {
		return userdomain.ErrNotFound
	}
	apply(&user)
	m.users[id] = user
	return nil
}

func (m *Memory) dropSessions(userID uuid.UUID) {
	maps.DeleteFunc(m.sessions, func(_ string, session authdomain.Session) bool { return session.UserID == userID })
}

func (m MemorySessions) Create(ctx context.Context, session authdomain.Session) error {
	defer m.lock(ctx)()
	m.sessions[session.RefreshToken] = session
	return nil
}

func (m MemorySessions) Consume(ctx context.Context, refreshToken string) (authdomain.Session, error) {
	defer m.lock(ctx)()
	session, ok := m.sessions[refreshToken]
	if !ok {
		return authdomain.Session{}, authdomain.ErrRefreshTokenNotFound
	}
	delete(m.sessions, refreshToken)
	return session, nil
}

func (m MemorySessions) DeleteByUser(ctx context.Context, userID uuid.UUID) error {
	defer m.lock(ctx)()
	m.dropSessions(userID)
	return nil
}
