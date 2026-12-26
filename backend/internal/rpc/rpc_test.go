package rpc_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"golang.org/x/oauth2"
	"golang.org/x/sync/errgroup"

	adminv1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/admin/v1"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/gen/admin/v1/adminv1connect"
	employeev1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/employee/v1"
	hrv1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1/hrv1connect"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/audit"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/auth"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/employee"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/mysql"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/mysql/mysqltest"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/internal/rpc"
)

const audience = "employee-api"

// testSystem runs both APIs over HTTP, with a real database and a fake issuer.
type testSystem struct {
	t         *testing.T
	service   *employee.Service
	issuer    string
	key       *rsa.PrivateKey
	hrURL     string
	adminURL  string
	now       time.Time
	logs      *bytes.Buffer
	accessLog *bytes.Buffer
}

func newTestSystem(t *testing.T) *testSystem {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	idp := &oidctest.Server{PublicKeys: []oidctest.PublicKey{{
		PublicKey: key.Public(), KeyID: "test", Algorithm: "RS256",
	}}}
	idpServer := httptest.NewServer(idp)
	t.Cleanup(idpServer.Close)
	idp.SetIssuer(idpServer.URL)

	store, err := mysql.NewEmployeeStore(mysqltest.Open(t))
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := auth.NewVerifier(t.Context(), idpServer.URL, audience)
	if err != nil {
		t.Fatal(err)
	}

	s := &testSystem{
		t: t, issuer: idpServer.URL, key: key,
		now:  time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
		logs: new(bytes.Buffer), accessLog: new(bytes.Buffer),
	}
	auditLog := audit.NewLogger(slog.New(slog.NewJSONHandler(s.logs, nil)))
	s.service = employee.NewService(store, auditLog, func() time.Time { return s.now })
	deps := rpc.Deps{
		Employees: s.service,
		Verifier:  verifier,
		AppLog:    slog.New(slog.DiscardHandler),
		AccessLog: slog.New(slog.NewJSONHandler(s.accessLog, nil)),
		Audit:     auditLog,
	}
	s.hrURL = s.serve(rpc.NewHRHandler(deps))
	s.adminURL = s.serve(rpc.NewAdminHandler(deps))
	return s
}

func (s *testSystem) serve(handler http.Handler, err error) string {
	s.t.Helper()
	if err != nil {
		s.t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	s.t.Cleanup(server.Close)
	return server.URL
}

func (s *testSystem) token(tokenAudience string, expiry time.Time, groups ...string) string {
	s.t.Helper()
	claims, err := json.Marshal(map[string]any{
		"iss": s.issuer, "aud": tokenAudience, "sub": "user-1", "email": "user@example.com",
		"exp": expiry.Unix(), "groups": groups,
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return oidctest.SignIDToken(s.key, "test", "RS256", string(claims))
}

func (s *testSystem) client(url, token string) *connect.Client {
	httpClient := http.DefaultClient
	if token != "" {
		httpClient = oauth2.NewClient(s.t.Context(), oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}))
	}
	return connect.NewClient(connecthttp.NewTransport(httpClient, url))
}

func (s *testSystem) hr() hrv1connect.EmployeeServiceClient {
	return hrv1connect.NewEmployeeServiceClient(
		s.client(s.hrURL, s.token(audience, time.Now().Add(time.Hour), "hr")))
}

func (s *testSystem) admin() adminv1connect.EmployeeAdminServiceClient {
	return adminv1connect.NewEmployeeAdminServiceClient(
		s.client(s.adminURL, s.token(audience, time.Now().Add(time.Hour), "admin")))
}

func (s *testSystem) hire(id string) *employeev1.Employee {
	s.t.Helper()
	res, err := s.hr().HireEmployee(s.t.Context(), hireRequest(id))
	if err != nil {
		s.t.Fatal(err)
	}
	return res.Employee
}

func (s *testSystem) offboard(id string) {
	s.t.Helper()
	_, err := s.hr().OffboardEmployee(s.t.Context(), &hrv1.OffboardEmployeeRequest{EmployeeId: id})
	if err != nil {
		s.t.Fatal(err)
	}
}

func hireRequest(id string) *hrv1.HireEmployeeRequest {
	return &hrv1.HireEmployeeRequest{
		EmployeeId: id,
		PersonalInfo: &employeev1.PersonalInfo{
			Name: "Aiko Tanaka", Gender: employeev1.Gender_GENDER_FEMALE, Age: 34,
		},
		JobTitle: "Engineer",
	}
}

func wantCode(t *testing.T, err error, want connect.Code) {
	t.Helper()
	if err == nil || connect.CodeOf(err) != want {
		t.Errorf("error = %v, want code %s", err, want)
	}
}

func TestHRManagesAnEmployee(t *testing.T) {
	s := newTestSystem(t)
	hired := s.hire("E1")
	if hired.Status != employeev1.EmployeeStatus_EMPLOYEE_STATUS_ACTIVE || !hired.HiredAt.AsTime().Equal(s.now) {
		t.Errorf("hired employee = %v", hired)
	}

	_, err := s.hr().UpdateEmployee(t.Context(), &hrv1.UpdateEmployeeRequest{
		EmployeeId:   "E1",
		PersonalInfo: &employeev1.PersonalInfo{Name: "Aiko Sato", Gender: employeev1.Gender_GENDER_OTHER, Age: 35},
		JobTitle:     "Manager",
	})
	if err != nil {
		t.Fatal(err)
	}
	s.offboard("E1")

	res, err := s.hr().GetEmployee(t.Context(), &hrv1.GetEmployeeRequest{EmployeeId: "E1"})
	if err != nil {
		t.Fatal(err)
	}
	got, info := res.Employee, res.Employee.PersonalInfo
	if info.GetName() != "Aiko Sato" || info.GetGender() != employeev1.Gender_GENDER_OTHER || info.GetAge() != 35 ||
		got.JobTitle != "Manager" || got.Status != employeev1.EmployeeStatus_EMPLOYEE_STATUS_OFFBOARDED {
		t.Errorf("stored employee = %v", got)
	}
}

func TestHRAPIRejectsInvalidOperations(t *testing.T) {
	s := newTestSystem(t)
	s.hire("ACTIVE")
	s.hire("LEFT")
	s.offboard("LEFT")

	_, err := s.hr().HireEmployee(t.Context(), hireRequest("ACTIVE"))
	wantCode(t, err, connect.CodeAlreadyExists)
	_, err = s.hr().GetEmployee(t.Context(), &hrv1.GetEmployeeRequest{EmployeeId: "UNKNOWN"})
	wantCode(t, err, connect.CodeNotFound)
	_, err = s.hr().OffboardEmployee(t.Context(), &hrv1.OffboardEmployeeRequest{EmployeeId: "LEFT"})
	wantCode(t, err, connect.CodeFailedPrecondition)

	tooYoung := hireRequest("E2")
	tooYoung.PersonalInfo.Age = 14
	_, err = s.hr().HireEmployee(t.Context(), tooYoung)
	wantCode(t, err, connect.CodeInvalidArgument)
	noInfo := hireRequest("E2")
	noInfo.PersonalInfo = nil
	_, err = s.hr().HireEmployee(t.Context(), noInfo)
	wantCode(t, err, connect.CodeInvalidArgument)
}

func TestListEmployeesPages(t *testing.T) {
	s := newTestSystem(t)
	for _, id := range []string{"E3", "E1", "E2"} {
		s.hire(id)
	}
	var pages []string
	token := ""
	for {
		res, err := s.hr().ListEmployees(t.Context(), &hrv1.ListEmployeesRequest{PageSize: 2, PageToken: token})
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, e := range res.Employees {
			ids = append(ids, e.EmployeeId)
		}
		pages = append(pages, strings.Join(ids, ","))
		if token = res.NextPageToken; token == "" {
			break
		}
	}
	if got := strings.Join(pages, "|"); got != "E1,E2|E3" {
		t.Errorf("pages = %s, want E1,E2|E3", got)
	}
}

func TestAdminDeletesInAnyStatus(t *testing.T) {
	s := newTestSystem(t)
	s.hire("E1")

	_, err := s.admin().DeleteEmployee(t.Context(), &adminv1.DeleteEmployeeRequest{EmployeeId: "E1"})
	wantCode(t, err, connect.CodeInvalidArgument) // the reason is missing
	_, err = s.admin().DeleteEmployee(t.Context(), &adminv1.DeleteEmployeeRequest{
		EmployeeId: "E1", Reason: "duplicate registration",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.hr().GetEmployee(t.Context(), &hrv1.GetEmployeeRequest{EmployeeId: "E1"})
	wantCode(t, err, connect.CodeNotFound)
	_, err = s.admin().DeleteEmployee(t.Context(), &adminv1.DeleteEmployeeRequest{EmployeeId: "E1", Reason: "again"})
	wantCode(t, err, connect.CodeNotFound)

	for _, want := range []string{`"employee.delete"`, `"duplicate registration"`, `"user-1"`} {
		if !strings.Contains(s.logs.String(), want) {
			t.Errorf("audit log does not contain %s:\n%s", want, s.logs)
		}
	}
	if strings.Contains(s.logs.String(), "Aiko") {
		t.Errorf("audit log contains personal info:\n%s", s.logs)
	}
}

func TestMaskOffboardedClearsPersonalInfoAfterRetention(t *testing.T) {
	const retention = 30 * 24 * time.Hour
	s := newTestSystem(t)
	for _, id := range []string{"ACTIVE", "LONGGONE", "RECENT"} {
		s.hire(id)
	}
	s.offboard("LONGGONE")
	s.now = s.now.Add(retention)
	s.offboard("RECENT")

	// The second run finds nothing left to do.
	for _, want := range []int{1, 0} {
		masked, err := s.service.MaskOffboarded(t.Context(), retention)
		if err != nil {
			t.Fatal(err)
		}
		if masked != want {
			t.Errorf("masked %d employees, want %d", masked, want)
		}
	}

	res, err := s.admin().ListEmployees(t.Context(), &adminv1.ListEmployeesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range res.Employees {
		got = append(got, fmt.Sprintf("%s %s info=%t job=%s", e.EmployeeId, e.Status, e.PersonalInfo != nil, e.JobTitle))
	}
	want := strings.Join([]string{
		"ACTIVE EMPLOYEE_STATUS_ACTIVE info=true job=Engineer",
		"LONGGONE EMPLOYEE_STATUS_MASKED info=false job=Engineer",
		"RECENT EMPLOYEE_STATUS_OFFBOARDED info=true job=Engineer",
	}, "\n")
	if strings.Join(got, "\n") != want {
		t.Errorf("employees =\n%s\nwant\n%s", strings.Join(got, "\n"), want)
	}
}

func TestParallelMaskingRunsMaskEachEmployeeOnce(t *testing.T) {
	const employees = 20
	s := newTestSystem(t)
	for i := range employees {
		id := fmt.Sprintf("E%d", i)
		s.hire(id)
		s.offboard(id)
	}

	var masked atomic.Int64
	var runs errgroup.Group
	for range 4 {
		runs.Go(func() error {
			n, err := s.service.MaskOffboarded(t.Context(), 0)
			masked.Add(int64(n))
			return err
		})
	}
	if err := runs.Wait(); err != nil {
		t.Error(err)
	}
	if masked.Load() != employees {
		t.Errorf("masked %d employees, want %d", masked.Load(), employees)
	}
	if got := strings.Count(s.logs.String(), `"audit.action":"employee.mask"`); got != employees {
		t.Errorf("audit log has %d masking events, want %d", got, employees)
	}
}

func TestEachAPIRequiresItsGroup(t *testing.T) {
	s := newTestSystem(t)
	valid := time.Now().Add(time.Hour)
	callHR := func(ctx context.Context, token string) error {
		_, err := hrv1connect.NewEmployeeServiceClient(s.client(s.hrURL, token)).
			ListEmployees(ctx, &hrv1.ListEmployeesRequest{})
		return err
	}
	callAdmin := func(ctx context.Context, token string) error {
		_, err := adminv1connect.NewEmployeeAdminServiceClient(s.client(s.adminURL, token)).
			ListEmployees(ctx, &adminv1.ListEmployeesRequest{})
		return err
	}
	const ok = connect.Code(0)
	tests := []struct {
		name      string
		token     string
		wantHR    connect.Code
		wantAdmin connect.Code
	}{
		{"no token", "", connect.CodeUnauthenticated, connect.CodeUnauthenticated},
		{"other audience", s.token("other", valid, "hr", "admin"), connect.CodeUnauthenticated, connect.CodeUnauthenticated},
		{"expired", s.token(audience, time.Now().Add(-time.Hour), "hr", "admin"), connect.CodeUnauthenticated, connect.CodeUnauthenticated},
		{"no group", s.token(audience, valid), connect.CodePermissionDenied, connect.CodePermissionDenied},
		{"hr", s.token(audience, valid, "hr"), ok, connect.CodePermissionDenied},
		{"admin", s.token(audience, valid, "admin"), connect.CodePermissionDenied, ok},
		{"both", s.token(audience, valid, "hr", "admin"), ok, ok},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for api, call := range map[string]struct {
				call func(context.Context, string) error
				want connect.Code
			}{"hr": {callHR, tt.wantHR}, "admin": {callAdmin, tt.wantAdmin}} {
				err := call.call(t.Context(), tt.token)
				if call.want == ok {
					if err != nil {
						t.Errorf("%s API: %v", api, err)
					}
					continue
				}
				if err == nil || connect.CodeOf(err) != call.want {
					t.Errorf("%s API: error = %v, want code %s", api, err, call.want)
				}
			}
		})
	}
	if !strings.Contains(s.logs.String(), `"access.denied"`) {
		t.Error("audit log does not record the denied calls")
	}
	for _, want := range []string{`"unauthenticated"`, `"permission_denied"`, `"ok"`, `"user.id":"user-1"`} {
		if !strings.Contains(s.accessLog.String(), want) {
			t.Errorf("access log does not contain %s", want)
		}
	}
}
