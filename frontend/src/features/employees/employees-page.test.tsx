import { create, type Message } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import {
  type Employee,
  EmployeeSchema,
  EmployeeStatus,
  Gender,
} from "../../gen/employee/v1/employee_pb";
import type {
  HireEmployeeRequest,
  UpdateEmployeeRequest,
} from "../../gen/hr/v1/employee_service_pb";
import { renderApp } from "../../test-app";

function employee(init: Partial<Omit<Employee, keyof Message>>) {
  return create(EmployeeSchema, {
    personalInfo: { name: "Ada Lovelace", gender: Gender.FEMALE, age: 36 },
    jobTitle: "Engineer",
    status: EmployeeStatus.ACTIVE,
    ...init,
  });
}

async function findRow(name: RegExp) {
  return within(await screen.findByRole("row", { name }));
}

async function fillHireForm(user: ReturnType<typeof userEvent.setup>) {
  await user.type(await screen.findByLabelText("Employee ID"), "E-9");
  await user.type(screen.getByLabelText("Name"), "Alan Turing");
  await user.selectOptions(screen.getByLabelText("Gender"), "Male");
  await user.type(screen.getByLabelText("Age"), "41");
  await user.type(screen.getByLabelText("Job title"), "Researcher");
}

test("lists employees and offers actions for active ones only", async () => {
  await renderApp({
    groups: ["hr"],
    hr: {
      listEmployees: () => ({
        employees: [
          employee({ employeeId: "E-1" }),
          employee({ employeeId: "E-2", status: EmployeeStatus.OFFBOARDED }),
          employee({
            employeeId: "E-3",
            status: EmployeeStatus.MASKED,
            personalInfo: undefined,
          }),
        ],
      }),
    },
  });

  const active = await findRow(/^E-1 Ada Lovelace Female 36 Engineer Active/);
  expect(active.getAllByRole("button")).toHaveLength(2);

  const offboarded = await findRow(/^E-2 .* Offboarded/);
  expect(offboarded.queryByRole("button")).toBeNull();

  const masked = await findRow(
    /^E-3 \(masked\) \(masked\) \(masked\) Engineer Masked/,
  );
  expect(masked.queryByRole("button")).toBeNull();
});

test("loads the next page on demand", async () => {
  await renderApp({
    groups: ["hr"],
    hr: {
      listEmployees: ({ pageToken }) =>
        pageToken === "next"
          ? { employees: [employee({ employeeId: "E-2" })] }
          : {
              employees: [employee({ employeeId: "E-1" })],
              nextPageToken: "next",
            },
    },
  });

  await userEvent.click(
    await screen.findByRole("button", { name: "Load more" }),
  );

  await findRow(/^E-2/);
  await findRow(/^E-1/);
  expect(screen.queryByRole("button", { name: "Load more" })).toBeNull();
});

test("hiring sends the entered values and shows the new employee", async () => {
  const user = userEvent.setup();
  const employees = [employee({ employeeId: "E-1" })];
  let sent: HireEmployeeRequest | undefined;
  await renderApp({
    groups: ["hr"],
    hr: {
      listEmployees: () => ({ employees }),
      hireEmployee: (request) => {
        sent = request;
        const hired = employee({
          employeeId: request.employeeId,
          personalInfo: request.personalInfo,
          jobTitle: request.jobTitle,
        });
        employees.push(hired);
        return { employee: hired };
      },
    },
  });

  await fillHireForm(user);
  await user.click(screen.getByRole("button", { name: "Hire" }));

  await findRow(/^E-9 Alan Turing Male 41 Researcher Active/);
  expect(sent).toMatchObject({
    employeeId: "E-9",
    personalInfo: { name: "Alan Turing", gender: Gender.MALE, age: 41 },
    jobTitle: "Researcher",
  });
});

test("a rejected hire shows the error and keeps the input", async () => {
  const user = userEvent.setup();
  await renderApp({
    groups: ["hr"],
    hr: {
      listEmployees: () => ({}),
      hireEmployee: () => {
        throw new ConnectError("ID already in use", Code.AlreadyExists);
      },
    },
  });

  await fillHireForm(user);
  await user.click(screen.getByRole("button", { name: "Hire" }));

  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toContain("ID already in use");
  expect(screen.getByLabelText<HTMLInputElement>("Name").value).toBe(
    "Alan Turing",
  );
});

test("editing starts from the current values and saves the change", async () => {
  const user = userEvent.setup();
  let current = employee({ employeeId: "E-1" });
  let sent: UpdateEmployeeRequest | undefined;
  await renderApp({
    groups: ["hr"],
    hr: {
      listEmployees: () => ({ employees: [current] }),
      updateEmployee: (request) => {
        sent = request;
        current = employee({ employeeId: "E-1", jobTitle: request.jobTitle });
        return { employee: current };
      },
    },
  });

  await user.click(await screen.findByRole("button", { name: "Edit E-1" }));
  const dialog = within(screen.getByRole("dialog", { name: "Edit E-1" }));
  await user.clear(dialog.getByLabelText("Job title"));
  await user.type(dialog.getByLabelText("Job title"), "Manager");
  await user.click(dialog.getByRole("button", { name: "Save" }));

  await findRow(/^E-1 Ada Lovelace Female 36 Manager Active/);
  expect(sent).toMatchObject({
    employeeId: "E-1",
    personalInfo: { name: "Ada Lovelace", gender: Gender.FEMALE, age: 36 },
    jobTitle: "Manager",
  });
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
});

test("offboarding happens only after confirmation", async () => {
  const user = userEvent.setup();
  let current = employee({ employeeId: "E-1" });
  await renderApp({
    groups: ["hr"],
    hr: {
      listEmployees: () => ({ employees: [current] }),
      offboardEmployee: ({ employeeId }) => {
        current = employee({ employeeId, status: EmployeeStatus.OFFBOARDED });
        return { employee: current };
      },
    },
  });

  await user.click(await screen.findByRole("button", { name: "Offboard E-1" }));
  expect(current.status).toBe(EmployeeStatus.ACTIVE);
  await user.click(screen.getByRole("button", { name: "Confirm offboarding" }));

  await findRow(/^E-1 .* Offboarded/);
});
