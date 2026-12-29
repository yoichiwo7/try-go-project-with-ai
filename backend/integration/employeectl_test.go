package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"golang.org/x/oauth2"

	employeev1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/employee/v1"
	hrv1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1/hrv1connect"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/ctl"
)

type fakeHR struct {
	hrv1connect.UnimplementedEmployeeServiceHandler
	authorization []string
}

func (f *fakeHR) GetEmployee(ctx context.Context, req *hrv1.GetEmployeeRequest) (*hrv1.GetEmployeeResponse, error) {
	info, _ := connect.CallInfoForServerContext(ctx)
	f.authorization = append(f.authorization, info.RequestHeader().Get("Authorization"))
	return &hrv1.GetEmployeeResponse{Employee: &employeev1.Employee{EmployeeId: req.EmployeeId}}, nil
}

// testCLI runs employeectl with its own configuration directory against a fake HR
// API and a fake identity provider that accepts each refresh token once.
type testCLI struct {
	t         *testing.T
	hr        fakeHR
	refreshes int
	tokenFile string
}

func newTestCLI(t *testing.T) *testCLI {
	t.Helper()
	c := &testCLI{t: t}

	server := connect.NewServer()
	hrv1connect.RegisterEmployeeServiceHandler(server, &c.hr)
	api := http.NewServeMux()
	connecthttp.Mount(api, server)

	idp := http.NewServeMux()
	idpServer := httptest.NewServer(idp)
	t.Cleanup(idpServer.Close)
	idp.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"issuer":%[1]q,"token_endpoint":"%[1]s/token"}`, idpServer.URL)
	})
	idp.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("refresh_token") != fmt.Sprintf("refresh-%d", c.refreshes) {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		c.refreshes++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"access_token":"access-%[1]d","refresh_token":"refresh-%[1]d","token_type":"Bearer","expires_in":3600}`, c.refreshes)
	})

	apiServer := httptest.NewServer(api)
	t.Cleanup(apiServer.Close)
	t.Setenv("HR_API_URL", apiServer.URL)
	t.Setenv("OIDC_ISSUER", idpServer.URL)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	c.tokenFile = filepath.Join(config, "employeectl", "token.json")
	return c
}

func (c *testCLI) run(args ...string) (string, error) {
	cmd := ctl.NewCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(c.t.Context())
	return out.String(), err
}

func (c *testCLI) saveToken(refreshToken string, expiry time.Time) {
	c.t.Helper()
	data, err := json.Marshal(oauth2.Token{AccessToken: "access-0", RefreshToken: refreshToken, Expiry: expiry})
	if err != nil {
		c.t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(c.tokenFile), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(c.tokenFile, data, 0o600); err != nil {
		c.t.Fatal(err)
	}
}

func TestCommandUsesTheSavedLogin(t *testing.T) {
	c := newTestCLI(t)
	c.saveToken("refresh-0", time.Now().Add(time.Hour))

	out, err := c.run("hr", "get", "E1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "E1") {
		t.Errorf("output = %s, want the employee", out)
	}
	if want := []string{"Bearer access-0"}; !slices.Equal(c.hr.authorization, want) || c.refreshes != 0 {
		t.Errorf("API received %q after %d refreshes, want %q without a refresh", c.hr.authorization, c.refreshes, want)
	}
}

func TestExpiredLoginIsRefreshedOnceAndSaved(t *testing.T) {
	c := newTestCLI(t)
	c.saveToken("refresh-0", time.Now().Add(-time.Hour))

	for range 2 {
		if _, err := c.run("hr", "get", "E1"); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"Bearer access-1", "Bearer access-1"}; !slices.Equal(c.hr.authorization, want) || c.refreshes != 1 {
		t.Errorf("API received %q after %d refreshes, want %q after 1", c.hr.authorization, c.refreshes, want)
	}
}

func TestMissingOrRejectedLoginNamesTheLoginCommand(t *testing.T) {
	c := newTestCLI(t)
	_, notLoggedIn := c.run("hr", "get", "E1")
	c.saveToken("revoked", time.Now().Add(-time.Hour))
	_, rejected := c.run("hr", "get", "E1")

	for _, err := range []error{notLoggedIn, rejected} {
		if err == nil || !strings.Contains(err.Error(), "`employeectl login`") {
			t.Errorf("error = %v, want one that names `employeectl login`", err)
		}
	}
	if len(c.hr.authorization) != 0 {
		t.Errorf("API received %d calls, want none", len(c.hr.authorization))
	}
}
