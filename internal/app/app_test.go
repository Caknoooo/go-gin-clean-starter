package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/app"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/adapter/token"
	authapp "github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	authdomain "github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/contract"
	userdomain "github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/mailer"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/migrator"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/password"
	"github.com/Caknoooo/go-gin-clean-starter/internal/testkit"
	"github.com/Caknoooo/go-gin-clean-starter/migrations"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	email       = "test@example.com"
	secret      = "password123"
	newSecret   = "new-password123"
	adminRole   = userdomain.RoleAdmin
	regularRole = userdomain.RoleUser
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

type inbox struct {
	mu       sync.Mutex
	messages []mailer.Message
}

func (i *inbox) Send(_ context.Context, message mailer.Message) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.messages = append(i.messages, message)
	return nil
}

func (i *inbox) lastToken(t *testing.T) string {
	t.Helper()
	i.mu.Lock()
	defer i.mu.Unlock()
	require.NotEmpty(t, i.messages)
	body := i.messages[len(i.messages)-1].Body
	return body[strings.LastIndex(body, " ")+1:]
}

type harness struct {
	t       *testing.T
	handler http.Handler
	stores  app.Stores
	tokens  *token.JWT
	inbox   *inbox
}

type reply struct {
	Code int
	Body string
	Data json.RawMessage
}

type tokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func testConfig(t *testing.T) config.Config {
	t.Helper()
	cfg, err := config.FromEnv(func(key string) string {
		return map[string]string{"JWT_SECRET": "test-secret"}[key]
	})
	require.NoError(t, err)
	return cfg
}

func newHarness(t *testing.T, stores app.Stores) *harness {
	t.Helper()
	cfg := testConfig(t)
	mail := &inbox{}
	handler, err := app.NewHandler(cfg, testkit.Logger(), stores, mail)
	require.NoError(t, err)
	return &harness{t: t, handler: handler, stores: stores, tokens: token.NewJWT(cfg.JWT), inbox: mail}
}

func onEveryStore(t *testing.T, scenario func(t *testing.T, stores app.Stores)) {
	t.Helper()
	t.Run("memory", func(t *testing.T) {
		t.Parallel()
		memory := testkit.NewMemory()
		scenario(t, app.Stores{
			Users:      testkit.MemoryUsers{Memory: memory},
			Sessions:   testkit.MemorySessions{Memory: memory},
			Transactor: memory,
			Ready:      func(context.Context) error { return nil },
		})
	})
	t.Run("postgres", func(t *testing.T) {
		t.Parallel()
		db := testkit.EmptyPostgres(t)
		sqlDB, err := db.DB()
		require.NoError(t, err)
		source, err := migrator.Load(migrations.Files)
		require.NoError(t, err)
		_, err = migrator.New(sqlDB, source).Up(t.Context())
		require.NoError(t, err)
		scenario(t, app.PostgresStores(db))
	})
}

func (h *harness) call(method, path string, body any, accessToken string) reply {
	h.t.Helper()
	payload, err := json.Marshal(body)
	require.NoError(h.t, err)
	request := httptest.NewRequest(method, path, strings.NewReader(string(payload)))
	request.Header.Set("Content-Type", "application/json")
	if accessToken != "" {
		request.Header.Set("Authorization", "Bearer "+accessToken)
	}
	recorder := httptest.NewRecorder()
	h.handler.ServeHTTP(recorder, request)

	result := reply{Code: recorder.Code, Body: recorder.Body.String()}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(recorder.Body.Bytes(), &envelope) == nil {
		result.Data = envelope.Data
	}
	return result
}

func (h *harness) post(path string, body any) reply {
	h.t.Helper()
	return h.call(http.MethodPost, path, body, "")
}

func (h *harness) register() userdomain.User {
	h.t.Helper()
	res := h.post("/api/auth/register", gin.H{"name": "Test User", "email": email, "password": secret})
	require.Equal(h.t, http.StatusOK, res.Code, res.Body)
	return h.stored(email)
}

func (h *harness) stored(address string) userdomain.User {
	h.t.Helper()
	user, err := h.stores.Users.FindByEmail(h.t.Context(), address)
	require.NoError(h.t, err)
	return user
}

func (h *harness) create(name string, role userdomain.Role) userdomain.User {
	h.t.Helper()
	user := userdomain.New(name, name+"@example.com", "", "unusable")
	user.Role = role
	require.NoError(h.t, h.stores.Users.Create(h.t.Context(), user))
	return user
}

func (h *harness) accessToken(user userdomain.User) string {
	h.t.Helper()
	return h.issue(user, authdomain.PurposeAccess)
}

func (h *harness) issue(user userdomain.User, purpose authdomain.Purpose) string {
	h.t.Helper()
	issued, err := h.tokens.Issue(authdomain.Claims{
		UserID: user.ID, Role: string(user.Role), Purpose: purpose, CredentialVersion: user.CredentialVersion(),
	})
	require.NoError(h.t, err)
	return issued
}

func (h *harness) login(password string) reply {
	h.t.Helper()
	return h.post("/api/auth/login", gin.H{"email": email, "password": password})
}

func (h *harness) mustLogin() tokenPair {
	h.t.Helper()
	return h.pair(h.login(secret))
}

func (h *harness) pair(res reply) tokenPair {
	h.t.Helper()
	require.Equal(h.t, http.StatusOK, res.Code, res.Body)
	var pair tokenPair
	require.NoError(h.t, json.Unmarshal(res.Data, &pair))
	return pair
}

func (h *harness) refresh(refreshToken string) reply {
	h.t.Helper()
	return h.post("/api/auth/refresh", gin.H{"refresh_token": refreshToken})
}

func (h *harness) reset(resetToken, password string) reply {
	h.t.Helper()
	return h.post("/api/auth/reset-password", gin.H{"token": resetToken, "new_password": password})
}

func TestRegisterAndLogin(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		user := h.register()

		assert.NotEqual(t, secret, user.PasswordHash)
		assert.Equal(t, regularRole, user.Role)
		pair := h.mustLogin()
		assert.Equal(t, http.StatusOK, h.call(http.MethodGet, "/api/user/me", nil, pair.AccessToken).Code)

		wrong := h.login("wrong-password")
		assert.Equal(t, http.StatusBadRequest, wrong.Code)
		assert.Contains(t, wrong.Body, "invalid credentials")

		duplicate := h.post("/api/auth/register", gin.H{"name": "Again", "email": email, "password": secret})
		assert.Equal(t, http.StatusBadRequest, duplicate.Code)
		assert.Contains(t, duplicate.Body, "email already exist")
	})
}

func TestRegisterRejectsInvalidInput(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		for name, body := range map[string]gin.H{
			"missing name":   {"email": email, "password": secret},
			"invalid email":  {"name": "Test", "email": "invalid", "password": secret},
			"short password": {"name": "Test", "email": email, "password": "123"},
			"short phone":    {"name": "Test", "email": email, "password": secret, "telp_number": "123"},
			"long password":  {"name": "Test", "email": email, "password": strings.Repeat("a", 73)},
		} {
			assert.Equal(t, http.StatusBadRequest, h.post("/api/auth/register", body).Code, name)
		}
		_, err := stores.Users.FindByEmail(t.Context(), email)
		assert.ErrorIs(t, err, userdomain.ErrNotFound)
	})
}

func TestLogout(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		h.register()
		pair := h.mustLogin()

		assert.Equal(t, http.StatusUnauthorized, h.post("/api/auth/logout", nil).Code)
		res := h.call(http.MethodPost, "/api/auth/logout", nil, pair.AccessToken)
		assert.Equal(t, http.StatusOK, res.Code, res.Body)
		assert.Equal(t, http.StatusUnauthorized, h.refresh(pair.RefreshToken).Code)
	})
}

func TestRefreshRotatesToken(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		h.register()
		old := h.mustLogin()

		renewed := h.pair(h.refresh(old.RefreshToken))
		assert.NotEqual(t, old.RefreshToken, renewed.RefreshToken)
		assert.Equal(t, http.StatusUnauthorized, h.refresh(old.RefreshToken).Code)
		assert.Equal(t, http.StatusOK, h.refresh(renewed.RefreshToken).Code)
	})
}

func TestRefreshTokenIsUsableOnceUnderConcurrency(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		h.register()
		pair := h.mustLogin()

		const attempts = 8
		codes := make(chan int, attempts)
		var group sync.WaitGroup
		for range attempts {
			group.Add(1)
			go func() {
				defer group.Done()
				codes <- h.refresh(pair.RefreshToken).Code
			}()
		}
		group.Wait()
		close(codes)

		succeeded := 0
		for code := range codes {
			if code == http.StatusOK {
				succeeded++
			}
		}
		assert.Equal(t, 1, succeeded)
	})
}

func TestRefreshRejectsAndRemovesExpiredToken(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		user := h.register()
		require.NoError(t, stores.Sessions.Create(t.Context(), authdomain.Session{
			ID: uuid.New(), UserID: user.ID, RefreshToken: "expired", ExpiresAt: time.Now().Add(-time.Minute),
		}))

		res := h.refresh("expired")
		assert.Equal(t, http.StatusUnauthorized, res.Code)
		assert.Contains(t, res.Body, "refresh token expired")
		assert.Contains(t, h.refresh("expired").Body, "refresh token not found")
	})
}

func TestTokenOnlyWorksForItsPurpose(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		user := h.register()

		for _, purpose := range []authdomain.Purpose{authdomain.PurposeVerification, authdomain.PurposePasswordReset} {
			res := h.call(http.MethodGet, "/api/user/me", nil, h.issue(user, purpose))
			assert.Equal(t, http.StatusUnauthorized, res.Code, purpose)
		}
		for _, purpose := range []authdomain.Purpose{authdomain.PurposeAccess, authdomain.PurposePasswordReset} {
			res := h.post("/api/auth/verify-email", gin.H{"token": h.issue(user, purpose)})
			assert.Equal(t, http.StatusBadRequest, res.Code, purpose)
		}
		for _, purpose := range []authdomain.Purpose{authdomain.PurposeAccess, authdomain.PurposeVerification} {
			res := h.reset(h.issue(user, purpose), newSecret)
			assert.Equal(t, http.StatusBadRequest, res.Code, purpose)
		}
		assert.Equal(t, user, h.stored(email))
	})
}

func TestVerifyEmailWithMailedToken(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		h.register()
		send := func(address string) reply {
			return h.post("/api/auth/send-verification-email", gin.H{"email": address})
		}

		assert.Contains(t, send("unknown@example.com").Body, "email not found")
		require.Equal(t, http.StatusOK, send(email).Code)
		res := h.post("/api/auth/verify-email", gin.H{"token": h.inbox.lastToken(t)})
		assert.Equal(t, http.StatusOK, res.Code, res.Body)
		assert.True(t, h.stored(email).IsVerified)
		assert.Contains(t, send(email).Body, "account already verified")
	})
}

func TestResetPasswordRevokesSessionsAndWorksOnce(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		h.register()
		first, second := h.mustLogin(), h.mustLogin()
		other := h.create("other", regularRole)
		require.NoError(t, stores.Sessions.Create(t.Context(), authdomain.Session{
			ID: uuid.New(), UserID: other.ID, RefreshToken: "other-session", ExpiresAt: time.Now().Add(time.Hour),
		}))

		require.Equal(t, http.StatusOK, h.post("/api/auth/send-password-reset", gin.H{"email": email}).Code)
		mailed := h.inbox.lastToken(t)
		res := h.reset(mailed, newSecret)
		require.Equal(t, http.StatusOK, res.Code, res.Body)

		assert.Equal(t, http.StatusUnauthorized, h.refresh(first.RefreshToken).Code)
		assert.Equal(t, http.StatusUnauthorized, h.refresh(second.RefreshToken).Code)
		assert.Equal(t, http.StatusOK, h.refresh("other-session").Code)

		reused := h.reset(mailed, "attacker-password")
		assert.Equal(t, http.StatusBadRequest, reused.Code)
		assert.Contains(t, reused.Body, "password reset token invalid")
		assert.Equal(t, http.StatusOK, h.login(newSecret).Code)
	})
}

type failingSessions struct {
	authapp.SessionRepository
}

func (failingSessions) DeleteByUser(context.Context, uuid.UUID) error {
	return errors.New("connection to 10.0.0.1 lost")
}

func TestResetPasswordRollsBackWhenRevokeFails(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		stores.Sessions = failingSessions{stores.Sessions}
		h := newHarness(t, stores)
		user := h.register()

		res := h.reset(h.issue(user, authdomain.PurposePasswordReset), newSecret)
		assert.Equal(t, http.StatusInternalServerError, res.Code)
		assert.NotContains(t, res.Body, "10.0.0.1")
		assert.Equal(t, http.StatusOK, h.login(secret).Code)
	})
}

func TestListUsers(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		admin := h.create("admin", adminRole)
		alice, bob := h.create("Alice", regularRole), h.create("Bob", regularRole)

		assert.Equal(t, http.StatusUnauthorized, h.call(http.MethodGet, "/api/user", nil, "").Code)
		assert.Equal(t, http.StatusForbidden, h.call(http.MethodGet, "/api/user", nil, h.accessToken(alice)).Code)

		list := func(query string) (names []string, total int64) {
			res := h.call(http.MethodGet, "/api/user"+query, nil, h.accessToken(admin))
			require.Equal(t, http.StatusOK, res.Code, res.Body)
			assert.NotContains(t, res.Body, "password")
			var body struct {
				Data []struct {
					Name string `json:"name"`
				} `json:"data"`
				Pagination struct {
					Total int64 `json:"total"`
				} `json:"pagination"`
			}
			require.NoError(t, json.Unmarshal([]byte(res.Body), &body))
			for _, user := range body.Data {
				names = append(names, user.Name)
			}
			return names, body.Pagination.Total
		}

		names, total := list("?search=ALI")
		assert.Equal(t, []string{alice.Name}, names)
		assert.EqualValues(t, 1, total)

		names, total = list("?sort=name&order=desc&per_page=1&search=b")
		assert.Equal(t, []string{bob.Name}, names)
		assert.EqualValues(t, 1, total)

		names, _ = list("?search=%25")
		assert.Empty(t, names)

		defaultOrder, _ := list("")
		unknownColumn, _ := list("?sort=missing_column&order=desc")
		assert.Equal(t, defaultOrder, unknownColumn)

		names, total = list("?sort=password&page=2&per_page=2")
		assert.Len(t, names, 1)
		assert.EqualValues(t, 3, total)
	})
}

func TestUpdateAndDeleteUser(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		for name, tc := range map[string]struct {
			actor  string
			status int
		}{
			"anonymous":  {"", http.StatusUnauthorized},
			"other user": {"other", http.StatusForbidden},
			"self":       {"target", http.StatusOK},
			"admin":      {"admin", http.StatusOK},
		} {
			t.Run(name, func(t *testing.T) {
				h := newHarness(t, stores)
				h.t = t
				users := map[string]userdomain.User{}
				for actor, role := range map[string]userdomain.Role{"target": regularRole, "other": regularRole, "admin": adminRole} {
					users[actor] = h.create(actor+uuid.NewString()[:8], role)
				}
				access := ""
				if tc.actor != "" {
					access = h.accessToken(users[tc.actor])
				}
				target := users["target"]
				path := "/api/user/" + target.ID.String()

				res := h.call(http.MethodPut, path, gin.H{"name": "Changed"}, access)
				assert.Equal(t, tc.status, res.Code, res.Body)
				want := target
				if tc.status == http.StatusOK {
					want.Name = "Changed"
				}
				assert.Equal(t, want, h.stored(target.Email))

				res = h.call(http.MethodDelete, path, nil, access)
				assert.Equal(t, tc.status, res.Code, res.Body)
				_, err := stores.Users.FindByID(t.Context(), target.ID)
				assert.Equal(t, tc.status == http.StatusOK, errors.Is(err, userdomain.ErrNotFound))

				for _, bystander := range []string{"other", "admin"} {
					assert.Equal(t, users[bystander], h.stored(users[bystander].Email))
				}
			})
		}
	})
}

func TestUserEdgeCases(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		admin, other := h.create("admin", adminRole), h.create("other", regularRole)
		access := h.accessToken(admin)

		for _, id := range []string{uuid.NewString(), "not-a-uuid"} {
			for _, method := range []string{http.MethodPut, http.MethodDelete} {
				res := h.call(method, "/api/user/"+id, gin.H{"name": "Changed"}, access)
				assert.Equal(t, http.StatusBadRequest, res.Code, "%s %s", method, id)
				assert.Contains(t, res.Body, "user not found")
			}
		}

		res := h.call(http.MethodPut, "/api/user/"+other.ID.String(), gin.H{"email": admin.Email}, access)
		assert.Equal(t, http.StatusBadRequest, res.Code)
		assert.Contains(t, res.Body, "email already exist")

		require.NoError(t, stores.Users.Delete(t.Context(), other.ID))
		assert.Equal(t, http.StatusBadRequest, h.call(http.MethodGet, "/api/user/me", nil, h.accessToken(other)).Code)
	})
}

func TestSeedIsRepeatable(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		created, err := app.Seed(t.Context(), stores)
		require.NoError(t, err)
		assert.Equal(t, 2, created)
		created, err = app.Seed(t.Context(), stores)
		require.NoError(t, err)
		assert.Zero(t, created)

		admin, err := stores.Users.FindByEmail(t.Context(), "admin1234@gmail.com")
		require.NoError(t, err)
		assert.Equal(t, adminRole, admin.Role)
		assert.True(t, admin.IsVerified)
		assert.True(t, password.Bcrypt{}.Matches(admin.PasswordHash, "admin1234"))
	})
}

func TestContractRolesMatchDomain(t *testing.T) {
	assert.EqualValues(t, userdomain.RoleAdmin, contract.RoleAdmin)
	assert.EqualValues(t, userdomain.RoleUser, contract.RoleUser)
}

func TestHealthEndpoints(t *testing.T) {
	onEveryStore(t, func(t *testing.T, stores app.Stores) {
		h := newHarness(t, stores)
		assert.Equal(t, http.StatusOK, h.call(http.MethodGet, "/healthz", nil, "").Code)
		assert.Equal(t, http.StatusOK, h.call(http.MethodGet, "/readyz", nil, "").Code)

		stores.Ready = func(context.Context) error { return errors.New("down") }
		h = newHarness(t, stores)
		assert.Equal(t, http.StatusOK, h.call(http.MethodGet, "/healthz", nil, "").Code)
		assert.Equal(t, http.StatusServiceUnavailable, h.call(http.MethodGet, "/readyz", nil, "").Code)
	})
}
