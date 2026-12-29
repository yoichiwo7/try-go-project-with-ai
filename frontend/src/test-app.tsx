import {
  type ConnectRouter,
  createRouterTransport,
  type ServiceImpl,
} from "@connectrpc/connect";
import { createMemoryHistory } from "@tanstack/react-router";
import { render } from "@testing-library/react";
import {
  InMemoryWebStorage,
  User,
  UserManager,
  WebStorageStateStore,
} from "oidc-client-ts";
import { App } from "./app";
import { EmployeeAdminService } from "./gen/admin/v1/employee_admin_service_pb";
import { EmployeeService } from "./gen/hr/v1/employee_service_pb";
import { createAppRouter } from "./router";

/** Renders the whole app against a fake backend. Omit groups to be signed out. */
export async function renderApp({
  groups,
  path = "/",
  hr = {},
  admin = {},
}: {
  groups?: string[];
  path?: string;
  hr?: Partial<ServiceImpl<typeof EmployeeService>>;
  admin?: Partial<ServiceImpl<typeof EmployeeAdminService>>;
}) {
  const userManager = new UserManager({
    authority: "http://idp.test",
    client_id: "web",
    redirect_uri: "http://localhost/",
    userStore: new WebStorageStateStore({ store: new InMemoryWebStorage() }),
    automaticSilentRenew: false,
  });
  if (groups) {
    const now = Math.floor(Date.now() / 1000);
    await userManager.storeUser(
      new User({
        access_token: "token",
        token_type: "Bearer",
        expires_at: now + 3600,
        profile: {
          iss: "http://idp.test",
          sub: "u1",
          aud: "web",
          exp: now + 3600,
          iat: now,
          groups,
        },
      }),
    );
  }

  const transport = createRouterTransport((routes: ConnectRouter) => {
    routes.service(EmployeeService, hr);
    routes.service(EmployeeAdminService, admin);
  });
  const router = createAppRouter({
    hrTransport: transport,
    adminTransport: transport,
    history: createMemoryHistory({ initialEntries: [path] }),
  });
  render(<App userManager={userManager} router={router} />);
}
