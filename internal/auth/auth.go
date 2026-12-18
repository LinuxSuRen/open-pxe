package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/GehirnInc/crypt/sha512_crypt"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const passwordFile = "initial-admin-password"

var passwordAlphabet = []byte("ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#%^&*")

// Bootstrap creates the initial administrator exactly once. It returns the
// generated password only on the run that created the account.
func Bootstrap(st *store.Store, dataDir string) (string, bool, error) {
	count, err := st.UserCount()
	if err != nil {
		return "", false, err
	}
	if count > 0 {
		return "", false, nil
	}
	password, err := GeneratePassword(20)
	if err != nil {
		return "", false, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", false, err
	}
	if _, err := st.CreateUser("admin", string(hash), true); err != nil {
		return "", false, err
	}
	path := filepath.Join(dataDir, passwordFile)
	if err := os.WriteFile(path, []byte(password+"\n"), 0o600); err != nil {
		return password, true, fmt.Errorf("写入初始密码文件失败: %w", err)
	}
	return password, true, nil
}

func PasswordFilePath(dataDir string) string {
	return filepath.Join(dataDir, passwordFile)
}

func RemovePasswordFile(dataDir string) error {
	err := os.Remove(PasswordFilePath(dataDir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func GeneratePassword(n int) (string, error) {
	if n < 16 {
		n = 16
	}
	buf := make([]byte, n)
	for i := range buf {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(passwordAlphabet))))
		if err != nil {
			return "", err
		}
		buf[i] = passwordAlphabet[idx.Int64()]
	}
	return string(buf), nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// HashLinuxPassword produces a SHA-512 crypt hash understood by Ubuntu's
// autoinstall identity section.
func HashLinuxPassword(password string) (string, error) {
	if len(password) < 6 {
		return "", fmt.Errorf("安装密码至少需要 6 个字符")
	}
	c := sha512_crypt.New()
	hash, err := c.Generate([]byte(password), nil)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(hash), nil
}

func NewSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func RandomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// Limiter is a small in-memory login attempt limiter.
type Limiter struct {
	mu       sync.Mutex
	attempts map[string]*attempt
	max      int
	window   time.Duration
}

type attempt struct {
	count int
	start time.Time
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{attempts: map[string]*attempt{}, max: max, window: window}
}

func (l *Limiter) Allowed(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.attempts[key]
	if !ok {
		return true
	}
	if time.Since(a.start) > l.window {
		delete(l.attempts, key)
		return true
	}
	return a.count < l.max
}

func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.attempts[key]
	if !ok || time.Since(a.start) > l.window {
		l.attempts[key] = &attempt{count: 1, start: time.Now()}
		return
	}
	a.count++
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

func (l *Limiter) Cleanup() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, a := range l.attempts {
		if time.Since(a.start) > l.window {
			delete(l.attempts, k)
		}
	}
}

var _ = model.User{}
