import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import type { DeleteEmployeeRequest } from "../../gen/admin/v1/employee_admin_service_pb";
import { EmployeeStatus } from "../../gen/employee/v1/employee_pb";
import { renderApp } from "../../test-app";

test("deleting requires a reason, sends it, and removes the row", async () => {
  const user = userEvent.setup();
  const sent: DeleteEmployeeRequest[] = [];
  await renderApp({
    groups: ["admin"],
    path: "/admin",
    admin: {
      listEmployees: () => ({
        employees: sent.length
          ? []
          : [{ employeeId: "E-1", status: EmployeeStatus.MASKED }],
      }),
      deleteEmployee: (request) => {
        sent.push(request);
        return {};
      },
    },
  });

  await user.click(await screen.findByRole("button", { name: "Delete E-1" }));
  const dialog = within(screen.getByRole("dialog", { name: "Delete E-1" }));
  const submit = dialog.getByRole("button", { name: "Delete permanently" });

  await user.click(submit);
  await user.type(dialog.getByLabelText("Reason"), "   ");
  await user.click(submit);
  expect(sent).toEqual([]);

  await user.clear(dialog.getByLabelText("Reason"));
  await user.type(dialog.getByLabelText("Reason"), "Registered twice");
  await user.click(submit);

  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(sent).toMatchObject([
    { employeeId: "E-1", reason: "Registered twice" },
  ]);
  expect(screen.queryByRole("row", { name: /^E-1/ })).toBeNull();
});
