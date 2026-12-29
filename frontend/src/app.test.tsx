import { screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { renderApp } from "./test-app";

const emptyList = { listEmployees: () => ({}) };

test("a signed-out visitor gets a sign-in button and no data", async () => {
  await renderApp({});

  expect(await screen.findByRole("button", { name: "Sign in" })).toBeTruthy();
  expect(screen.queryByRole("navigation")).toBeNull();
});

test("an HR user sees Employees only", async () => {
  await renderApp({ groups: ["hr"], hr: emptyList });

  expect(
    await screen.findByRole("heading", { name: "Employees" }),
  ).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Administration" })).toBeNull();
});

test("an HR user who opens /admin is refused", async () => {
  await renderApp({ groups: ["hr"], path: "/admin" });

  expect(await screen.findByText(/no access/)).toBeTruthy();
  expect(screen.queryByRole("heading", { name: "Administration" })).toBeNull();
});

test("an admin-only user who lands on / goes to Administration", async () => {
  await renderApp({ groups: ["admin"], admin: emptyList });

  expect(
    await screen.findByRole("heading", { name: "Administration" }),
  ).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Employees" })).toBeNull();
});

test("a user in neither group is told so", async () => {
  await renderApp({ groups: [] });

  expect(await screen.findByText(/no access/)).toBeTruthy();
});
