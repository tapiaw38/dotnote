package mobile_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const testJWTSecret = "local-integration-test-only"

type localObjects struct {
	mu   sync.Mutex
	data map[string][]byte
}

func (s *localObjects) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.Method {
	case http.MethodPut:
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read failed", 500)
			return
		}
		s.data[r.URL.Path] = data
		w.WriteHeader(http.StatusOK)
	case http.MethodHead, http.MethodGet:
		data, ok := s.data[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	case http.MethodDelete:
		delete(s.data, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func localToken(t *testing.T) string {
	t.Helper()
	enc := base64.RawURLEncoding.EncodeToString
	header := enc([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, err := json.Marshal(map[string]any{"user_id": "images-test", "token_version": 0, "exp": time.Now().Add(time.Hour).Unix()})
	require.NoError(t, err)
	unsigned := header + "." + enc(payload)
	mac := hmac.New(sha256.New, []byte(testJWTSecret))
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + enc(mac.Sum(nil))
}

func localAuth(t *testing.T) *httptest.Server {
	t.Helper()
	token := localToken(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/auth/refresh":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": token, "refresh_token": "test-refresh", "data": map[string]string{"username": "images-test", "email": "test@example.invalid"}})
		case r.URL.Path == "/user/me":
			_, _ = io.WriteString(w, `{"data":{"username":"images-test","email":"test@example.invalid"}}`)
		case strings.HasSuffix(r.URL.Path, "/token-version"):
			_, _ = io.WriteString(w, `{"data":{"token_version":0}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())
	return port
}

func localCommand(t *testing.T, dir string, env []string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, env
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	require.NoError(t, cmd.Run(), "%s failed: %s", name, output.String())
}

func localCore(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.Abs("../../dotnote-core-be")
	require.NoError(t, err)
	if _, err := os.Stat(filepath.Join(root, "cmd/api/main.go")); os.IsNotExist(err) {
		t.Skip("dotnote-core-be not available")
	} else {
		require.NoError(t, err)
	}
	for _, name := range []string{"initdb", "pg_ctl", "psql", "go"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name + " not available")
		}
	}
	tmp := t.TempDir()
	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + tmp, "XDG_CONFIG_HOME=" + filepath.Join(tmp, "config"), "XDG_DATA_HOME=" + filepath.Join(tmp, "data"), "XDG_CACHE_HOME=" + filepath.Join(tmp, "cache"), "NO_PROXY=127.0.0.1,localhost", "no_proxy=127.0.0.1,localhost"}
	bin := filepath.Join(tmp, "core")
	localCommand(t, root, append(os.Environ(), "GOFLAGS=-mod=readonly"), "go", "build", "-o", bin, "./cmd/api")
	entries, err := os.ReadDir(filepath.Join(root, "migrations"))
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Join(tmp, "migrations"), 0700))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, "migrations", entry.Name()))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(tmp, "migrations", entry.Name()), data, 0600))
	}
	pgdir := filepath.Join(tmp, "pg")
	localCommand(t, tmp, env, "initdb", "-D", pgdir, "-U", "postgres", "--auth=trust", "--no-locale")
	pgport := freePort(t)
	t.Cleanup(func() { _ = exec.Command("pg_ctl", "-D", pgdir, "-m", "immediate", "-w", "stop").Run() })
	localCommand(t, tmp, env, "pg_ctl", "-D", pgdir, "-l", filepath.Join(tmp, "pg.log"), "-o", fmt.Sprintf("-F -h 127.0.0.1 -p %d -k %s", pgport, tmp), "-w", "start")
	auth := localAuth(t)
	objects := httptest.NewServer(&localObjects{data: map[string][]byte{}})
	t.Cleanup(objects.Close)
	port := freePort(t)
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	dburl := fmt.Sprintf("postgres://postgres@127.0.0.1:%d/postgres?sslmode=disable", pgport)
	cmd := exec.Command(bin)
	cmd.Dir = tmp
	cmd.Env = append(env, "PORT="+strconv.Itoa(port), "GIN_MODE=debug", "DATABASE_URL="+dburl, "JWT_SECRET="+testJWTSecret, "AUTH_API_URL="+auth.URL, "AUTH_PUBLIC_URL="+auth.URL, "R2_ENDPOINT="+objects.URL, "R2_BUCKET=bucket", "R2_ACCESS_KEY_ID=test", "R2_SECRET_ACCESS_KEY=test")
	var coreLog bytes.Buffer
	cmd.Stdout, cmd.Stderr = &coreLog, &coreLog
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	require.Eventually(t, func() bool {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 30*time.Second, 50*time.Millisecond, "Core did not start")
	sql := `INSERT INTO profiles(id,email,name,storage_quota_bytes) VALUES ('images-test','test@example.invalid','Test',104857600); INSERT INTO subscription_states(profile_id,payment_subscription_id,plan_id,gateway,status,access_until) SELECT 'images-test','test',id,'polar','active',NOW()+INTERVAL '1 month' FROM plans WHERE code='sync';`
	localCommand(t, tmp, env, "psql", "-h", "127.0.0.1", "-p", strconv.Itoa(pgport), "-U", "postgres", "-d", "postgres", "-v", "ON_ERROR_STOP=1", "-c", sql)
	return auth.URL, url
}
