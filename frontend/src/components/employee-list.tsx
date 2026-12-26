import type { ConnectError } from "@connectrpc/connect";
import type {
  InfiniteData,
  UseInfiniteQueryResult,
} from "@tanstack/react-query";
import type { ReactNode } from "react";
import { type Employee, EmployeeStatus } from "../gen/employee/v1/employee_pb";
import { genderLabels } from "../labels";
import { ErrorMessage } from "./error-message";

const MASKED = "(masked)";

const statusLabels: Record<EmployeeStatus, string> = {
  [EmployeeStatus.UNSPECIFIED]: "Unknown",
  [EmployeeStatus.ACTIVE]: "Active",
  [EmployeeStatus.OFFBOARDED]: "Offboarded",
  [EmployeeStatus.MASKED]: "Masked",
};

type EmployeeQuery = Pick<
  UseInfiniteQueryResult<InfiniteData<{ employees: Employee[] }>, ConnectError>,
  | "data"
  | "error"
  | "isPending"
  | "hasNextPage"
  | "isFetchingNextPage"
  | "fetchNextPage"
>;

/** Options of useInfiniteQuery for the list methods of both APIs. */
export const byPageToken = {
  pageParamKey: "pageToken",
  getNextPageParam: (lastPage: { nextPageToken: string }) =>
    lastPage.nextPageToken || undefined,
} as const;

export function EmployeeList({
  query,
  actions,
}: {
  query: EmployeeQuery;
  actions: (employee: Employee) => ReactNode;
}) {
  const employees = query.data?.pages.flatMap((page) => page.employees);
  return (
    <section aria-label="Employee list">
      {query.isPending && <p role="status">Loading...</p>}
      {employees?.length === 0 && <p>No employees yet.</p>}
      {employees && employees.length > 0 && (
        <table>
          <thead>
            <tr>
              <th scope="col">Employee ID</th>
              <th scope="col">Name</th>
              <th scope="col">Gender</th>
              <th scope="col">Age</th>
              <th scope="col">Job title</th>
              <th scope="col">Status</th>
              <th scope="col">Actions</th>
            </tr>
          </thead>
          <tbody>
            {employees.map((employee) => (
              <EmployeeRow key={employee.employeeId} employee={employee}>
                {actions(employee)}
              </EmployeeRow>
            ))}
          </tbody>
        </table>
      )}
      <ErrorMessage error={query.error} />
      {query.hasNextPage && (
        <button
          type="button"
          disabled={query.isFetchingNextPage}
          onClick={() => query.fetchNextPage()}
        >
          Load more
        </button>
      )}
    </section>
  );
}

function EmployeeRow({
  employee,
  children,
}: {
  employee: Employee;
  children: ReactNode;
}) {
  const info = employee.personalInfo;
  return (
    <tr>
      <th scope="row">{employee.employeeId}</th>
      <td>{info ? info.name : MASKED}</td>
      <td>{info ? genderLabels[info.gender] : MASKED}</td>
      <td>{info ? info.age : MASKED}</td>
      <td>{employee.jobTitle}</td>
      <td>{statusLabels[employee.status]}</td>
      <td className="actions">{children}</td>
    </tr>
  );
}
