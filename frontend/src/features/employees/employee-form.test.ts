import { expect, test } from "vitest";
import { Gender } from "../../gen/employee/v1/employee_pb";
import { readEmployeeForm } from "./employee-form";

test("form fields become request values without surrounding spaces", () => {
  const data = new FormData();
  data.set("employeeId", " E-1 ");
  data.set("name", " Ada Lovelace ");
  data.set("gender", String(Gender.FEMALE));
  data.set("age", "36");
  data.set("jobTitle", "Engineer ");

  expect(readEmployeeForm(data)).toEqual({
    employeeId: "E-1",
    personalInfo: { name: "Ada Lovelace", gender: Gender.FEMALE, age: 36 },
    jobTitle: "Engineer",
  });
});
