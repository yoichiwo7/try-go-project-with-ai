import { Gender } from "./gen/employee/v1/employee_pb";

export const genderLabels: Record<Gender, string> = {
  [Gender.UNSPECIFIED]: "Unknown",
  [Gender.FEMALE]: "Female",
  [Gender.MALE]: "Male",
  [Gender.OTHER]: "Other",
};
