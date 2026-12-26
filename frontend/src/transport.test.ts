import { createClient, createRouterTransport } from "@connectrpc/connect";
import { expect, test } from "vitest";
import { EmployeeService } from "./gen/hr/v1/employee_service_pb";
import { bearerToken } from "./transport";

test("each call sends the current access token", async () => {
  const received: (string | null)[] = [];
  let token = "first";
  const client = createClient(
    EmployeeService,
    createRouterTransport(
      ({ service }) =>
        service(EmployeeService, {
          listEmployees: (_, context) => {
            received.push(context.requestHeader.get("Authorization"));
            return {};
          },
        }),
      { transport: { interceptors: [bearerToken(async () => token)] } },
    ),
  );

  await client.listEmployees({});
  token = "renewed";
  await client.listEmployees({});

  expect(received).toEqual(["Bearer first", "Bearer renewed"]);
});
