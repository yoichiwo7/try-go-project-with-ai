import type { ConnectError } from "@connectrpc/connect";
import type { SubmitEvent } from "react";
import { ErrorMessage } from "../../components/error-message";
import { type Employee, Gender } from "../../gen/employee/v1/employee_pb";
import { genderLabels } from "../../labels";

/** The common shape of a hire and an update request. */
export type EmployeeFormValues = {
  employeeId: string;
  personalInfo: { name: string; gender: Gender; age: number };
  jobTitle: string;
};

/** An edit form does not ask for the ID, so its caller passes it. */
export function readEmployeeForm(
  data: FormData,
  employeeId?: string,
): EmployeeFormValues {
  const text = (name: string) => String(data.get(name)).trim();
  return {
    employeeId: employeeId ?? text("employeeId"),
    personalInfo: {
      name: text("name"),
      gender: Number(data.get("gender")),
      age: Number(data.get("age")),
    },
    jobTitle: text("jobTitle"),
  };
}

const NOT_BLANK = ".*\\S.*";

/** With an employee it edits that record. Without one it also asks for the ID. */
export function EmployeeForm({
  employee,
  submitLabel,
  isPending,
  error,
  onSubmit,
}: {
  employee?: Employee;
  submitLabel: string;
  isPending: boolean;
  error: ConnectError | null;
  onSubmit: (values: EmployeeFormValues, form: HTMLFormElement) => void;
}) {
  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    onSubmit(readEmployeeForm(new FormData(form), employee?.employeeId), form);
  }

  return (
    <form onSubmit={handleSubmit}>
      {!employee && (
        <label>
          Employee ID
          {/* Browsers compile patterns with the v flag, which needs the escaped hyphen. */}
          <input
            name="employeeId"
            required
            maxLength={20}
            pattern="[A-Z0-9\-]{1,20}"
            title="Up to 20 capital letters, digits, and hyphens"
          />
        </label>
      )}
      <label>
        Name
        <input
          name="name"
          required
          maxLength={100}
          pattern={NOT_BLANK}
          title="Must not be blank"
          defaultValue={employee?.personalInfo?.name}
        />
      </label>
      <label>
        Gender
        <select
          name="gender"
          required
          defaultValue={employee?.personalInfo?.gender ?? ""}
        >
          <option value="">Select...</option>
          {[Gender.FEMALE, Gender.MALE, Gender.OTHER].map((gender) => (
            <option key={gender} value={gender}>
              {genderLabels[gender]}
            </option>
          ))}
        </select>
      </label>
      <label>
        Age
        <input
          name="age"
          type="number"
          required
          min={15}
          max={120}
          defaultValue={employee?.personalInfo?.age}
        />
      </label>
      <label>
        Job title
        <input
          name="jobTitle"
          required
          maxLength={100}
          pattern={NOT_BLANK}
          title="Must not be blank"
          defaultValue={employee?.jobTitle}
        />
      </label>
      <button type="submit" disabled={isPending}>
        {submitLabel}
      </button>
      <ErrorMessage error={error} />
    </form>
  );
}
