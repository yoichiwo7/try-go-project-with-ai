import {
  createConnectQueryKey,
  useInfiniteQuery,
  useMutation,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Dialog } from "../../components/dialog";
import { EmployeeList } from "../../components/employee-list";
import { ErrorMessage } from "../../components/error-message";
import {
  type Employee,
  EmployeeStatus,
} from "../../gen/employee/v1/employee_pb";
import { EmployeeService } from "../../gen/hr/v1/employee_service_pb";
import { EmployeeForm } from "./employee-form";

const { listEmployees, hireEmployee, updateEmployee, offboardEmployee } =
  EmployeeService.method;

type OpenAction = { kind: "edit" | "offboard"; employee: Employee };

export function EmployeesPage() {
  const [action, setAction] = useState<OpenAction>();
  const closeAction = () => setAction(undefined);
  const query = useInfiniteQuery(
    listEmployees,
    { pageToken: "" },
    {
      pageParamKey: "pageToken",
      getNextPageParam: (lastPage) => lastPage.nextPageToken || undefined,
    },
  );

  return (
    <>
      <h1>Employees</h1>
      <HireSection />
      <EmployeeList
        query={query}
        actions={(employee) =>
          employee.status === EmployeeStatus.ACTIVE && (
            <>
              <button
                type="button"
                aria-label={`Edit ${employee.employeeId}`}
                onClick={() => setAction({ kind: "edit", employee })}
              >
                Edit
              </button>
              <button
                type="button"
                aria-label={`Offboard ${employee.employeeId}`}
                onClick={() => setAction({ kind: "offboard", employee })}
              >
                Offboard
              </button>
            </>
          )
        }
      />
      {action?.kind === "edit" && (
        <EditDialog employee={action.employee} onClose={closeAction} />
      )}
      {action?.kind === "offboard" && (
        <OffboardDialog employee={action.employee} onClose={closeAction} />
      )}
    </>
  );
}

function useRefreshList() {
  const queryClient = useQueryClient();
  return () =>
    queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: listEmployees,
        cardinality: "infinite",
      }),
    });
}

function HireSection() {
  const hire = useMutation(hireEmployee, { onSuccess: useRefreshList() });
  return (
    <section aria-labelledby="hire-heading">
      <h2 id="hire-heading">Hire an employee</h2>
      <EmployeeForm
        submitLabel="Hire"
        isPending={hire.isPending}
        error={hire.error}
        onSubmit={(values, form) =>
          hire.mutate(values, { onSuccess: () => form.reset() })
        }
      />
      {hire.isSuccess && (
        <p role="status">Hired {hire.data.employee?.employeeId}.</p>
      )}
    </section>
  );
}

type ActionDialogProps = { employee: Employee; onClose: () => void };

function EditDialog({ employee, onClose }: ActionDialogProps) {
  const update = useMutation(updateEmployee, { onSuccess: useRefreshList() });
  return (
    <Dialog title={`Edit ${employee.employeeId}`} onClose={onClose}>
      <EmployeeForm
        employee={employee}
        submitLabel="Save"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values, { onSuccess: onClose })}
      />
    </Dialog>
  );
}

function OffboardDialog({ employee, onClose }: ActionDialogProps) {
  const offboard = useMutation(offboardEmployee, {
    onSuccess: useRefreshList(),
  });
  return (
    <Dialog title={`Offboard ${employee.employeeId}`} onClose={onClose}>
      <p>
        This records that {employee.personalInfo?.name} left the company. You
        cannot undo it, and the personal data is masked after the retention
        period.
      </p>
      <button
        type="button"
        disabled={offboard.isPending}
        onClick={() =>
          offboard.mutate(
            { employeeId: employee.employeeId },
            { onSuccess: onClose },
          )
        }
      >
        Confirm offboarding
      </button>
      <ErrorMessage error={offboard.error} />
    </Dialog>
  );
}
