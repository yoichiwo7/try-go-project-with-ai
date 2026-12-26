// Package ctl implements employeectl, the command line client for developers and
// administrators.
package ctl

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	adminv1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/admin/v1"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/gen/admin/v1/adminv1connect"
	employeev1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/employee/v1"
	hrv1 "github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1"
	"github.com/yoichiwo7/try-go-project-with-ai/backend/gen/hr/v1/hrv1connect"
)

func NewCommand() *cobra.Command {
	s := &session{}
	root := &cobra.Command{
		Use:          "employeectl",
		Short:        "Manage employees through the HR and admin APIs",
		SilenceUsage: true,
	}
	flags := root.PersistentFlags()
	flags.StringVar(&s.issuer, "issuer", fromEnv("OIDC_ISSUER", "http://localhost:5556/dex"), "OIDC issuer URL")
	flags.StringVar(&s.clientID, "client-id", "employeectl", "OIDC client ID")
	flags.StringVar(&s.audience, "audience", fromEnv("OIDC_AUDIENCE", "employee-api"), "audience of the access token")

	root.AddCommand(
		&cobra.Command{
			Use:   "login",
			Short: "Log in with the device authorization flow",
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, _ []string) error { return s.login(cmd.Context(), cmd.OutOrStdout()) },
		},
		newHRCommand(s),
		newAdminCommand(s),
	)
	return root
}

func newHRCommand(s *session) *cobra.Command {
	var url string
	hr := &cobra.Command{Use: "hr", Short: "Call the HR API"}
	hr.PersistentFlags().StringVar(&url, "url", fromEnv("HR_API_URL", "http://localhost:8080"), "HR API URL")
	client := func(ctx context.Context) (hrv1connect.EmployeeServiceClient, error) {
		c, err := s.connect(ctx, url)
		if err != nil {
			return nil, err
		}
		return hrv1connect.NewEmployeeServiceClient(c), nil
	}

	var hireFields, updateFields employeeFields
	hire := &cobra.Command{
		Use:   "hire EMPLOYEE_ID",
		Short: "Register a new employee",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd.Context())
			if err != nil {
				return err
			}
			info, err := hireFields.personalInfo()
			if err != nil {
				return err
			}
			res, err := c.HireEmployee(cmd.Context(), &hrv1.HireEmployeeRequest{
				EmployeeId: args[0], PersonalInfo: info, JobTitle: hireFields.jobTitle,
			})
			return printResult(cmd.OutOrStdout(), res, err)
		},
	}
	hireFields.register(hire)

	update := &cobra.Command{
		Use:   "update EMPLOYEE_ID",
		Short: "Replace the personal info and job title of an active employee",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd.Context())
			if err != nil {
				return err
			}
			info, err := updateFields.personalInfo()
			if err != nil {
				return err
			}
			res, err := c.UpdateEmployee(cmd.Context(), &hrv1.UpdateEmployeeRequest{
				EmployeeId: args[0], PersonalInfo: info, JobTitle: updateFields.jobTitle,
			})
			return printResult(cmd.OutOrStdout(), res, err)
		},
	}
	updateFields.register(update)

	offboard := &cobra.Command{
		Use:   "offboard EMPLOYEE_ID",
		Short: "Record that an active employee left the company",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd.Context())
			if err != nil {
				return err
			}
			res, err := c.OffboardEmployee(cmd.Context(), &hrv1.OffboardEmployeeRequest{EmployeeId: args[0]})
			return printResult(cmd.OutOrStdout(), res, err)
		},
	}

	get := &cobra.Command{
		Use:   "get EMPLOYEE_ID",
		Short: "Show one employee",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd.Context())
			if err != nil {
				return err
			}
			res, err := c.GetEmployee(cmd.Context(), &hrv1.GetEmployeeRequest{EmployeeId: args[0]})
			return printResult(cmd.OutOrStdout(), res, err)
		},
	}

	var page pageFlags
	list := &cobra.Command{
		Use:   "list",
		Short: "List employees",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := client(cmd.Context())
			if err != nil {
				return err
			}
			res, err := c.ListEmployees(cmd.Context(), &hrv1.ListEmployeesRequest{
				PageSize: page.size, PageToken: page.token,
			})
			return printResult(cmd.OutOrStdout(), res, err)
		},
	}
	page.register(list)

	hr.AddCommand(hire, update, offboard, get, list)
	return hr
}

func newAdminCommand(s *session) *cobra.Command {
	var url string
	admin := &cobra.Command{Use: "admin", Short: "Call the admin API"}
	admin.PersistentFlags().StringVar(&url, "url", fromEnv("ADMIN_API_URL", "http://localhost:8081"), "admin API URL")
	client := func(ctx context.Context) (adminv1connect.EmployeeAdminServiceClient, error) {
		c, err := s.connect(ctx, url)
		if err != nil {
			return nil, err
		}
		return adminv1connect.NewEmployeeAdminServiceClient(c), nil
	}

	var page pageFlags
	list := &cobra.Command{
		Use:   "list",
		Short: "List employees",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := client(cmd.Context())
			if err != nil {
				return err
			}
			res, err := c.ListEmployees(cmd.Context(), &adminv1.ListEmployeesRequest{
				PageSize: page.size, PageToken: page.token,
			})
			return printResult(cmd.OutOrStdout(), res, err)
		},
	}
	page.register(list)

	var reason string
	del := &cobra.Command{
		Use:   "delete EMPLOYEE_ID",
		Short: "Physically remove an employee record",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd.Context())
			if err != nil {
				return err
			}
			res, err := c.DeleteEmployee(cmd.Context(), &adminv1.DeleteEmployeeRequest{
				EmployeeId: args[0], Reason: reason,
			})
			return printResult(cmd.OutOrStdout(), res, err)
		},
	}
	del.Flags().StringVar(&reason, "reason", "", "why the record is removed, without personal data (audit log)")
	must(del.MarkFlagRequired("reason"))

	admin.AddCommand(list, del)
	return admin
}

func (s *session) connect(ctx context.Context, url string) (*connect.Client, error) {
	httpClient, err := s.httpClient(ctx)
	if err != nil {
		return nil, err
	}
	return connect.NewClient(connecthttp.NewTransport(httpClient, url)), nil
}

type employeeFields struct {
	name     string
	gender   string
	age      int32
	jobTitle string
}

func (f *employeeFields) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.name, "name", "", "full name")
	cmd.Flags().StringVar(&f.gender, "gender", "", "female, male, or other")
	cmd.Flags().Int32Var(&f.age, "age", 0, "age in years")
	cmd.Flags().StringVar(&f.jobTitle, "job-title", "", "job title")
	for _, name := range []string{"name", "gender", "age", "job-title"} {
		must(cmd.MarkFlagRequired(name))
	}
}

func (f *employeeFields) personalInfo() (*employeev1.PersonalInfo, error) {
	gender := employeev1.Gender_value["GENDER_"+strings.ToUpper(f.gender)]
	if gender == 0 {
		return nil, fmt.Errorf("unknown gender %q: use female, male, or other", f.gender)
	}
	return &employeev1.PersonalInfo{Name: f.name, Gender: employeev1.Gender(gender), Age: f.age}, nil
}

type pageFlags struct {
	size  int32
	token string
}

func (f *pageFlags) register(cmd *cobra.Command) {
	cmd.Flags().Int32Var(&f.size, "page-size", 0, "employees per page, up to 100 (default 50)")
	cmd.Flags().StringVar(&f.token, "page-token", "", "nextPageToken of the previous page")
}

func printResult(out io.Writer, msg proto.Message, err error) error {
	if err != nil {
		return err
	}
	data, err := protojson.MarshalOptions{Multiline: true}.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(data))
	return err
}

func fromEnv(key, fallback string) string {
	return cmp.Or(os.Getenv(key), fallback)
}

// must reports a flag name that does not exist, which is a programming error.
func must(err error) {
	if err != nil {
		panic(err)
	}
}
