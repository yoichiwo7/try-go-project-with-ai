import type { Transport } from "@connectrpc/connect";
import { TransportProvider } from "@connectrpc/connect-query";
import {
  createRootRoute,
  createRoute,
  createRouter,
  Link,
  Navigate,
  Outlet,
  type RouterHistory,
} from "@tanstack/react-router";
import { useAuth } from "react-oidc-context";
import { useAccess } from "./auth";
import { AdminPage } from "./features/admin/admin-page";
import { EmployeesPage } from "./features/employees/employees-page";

export function createAppRouter({
  hrTransport,
  adminTransport,
  history,
}: {
  hrTransport: Transport;
  adminTransport: Transport;
  history?: RouterHistory;
}) {
  const rootRoute = createRootRoute({
    component: Layout,
    notFoundComponent: () => <p>Page not found.</p>,
  });

  const employeesRoute = createRoute({
    getParentRoute: () => rootRoute,
    path: "/",
    component: function EmployeesRoute() {
      const access = useAccess();
      if (access.hr) {
        return (
          <TransportProvider transport={hrTransport}>
            <EmployeesPage />
          </TransportProvider>
        );
      }
      return access.admin ? <Navigate to="/admin" replace /> : <NoAccess />;
    },
  });

  const adminRoute = createRoute({
    getParentRoute: () => rootRoute,
    path: "/admin",
    component: function AdminRoute() {
      return useAccess().admin ? (
        <TransportProvider transport={adminTransport}>
          <AdminPage />
        </TransportProvider>
      ) : (
        <NoAccess />
      );
    },
  });

  return createRouter({
    routeTree: rootRoute.addChildren([employeesRoute, adminRoute]),
    history,
  });
}

export type AppRouter = ReturnType<typeof createAppRouter>;

declare module "@tanstack/react-router" {
  interface Register {
    router: AppRouter;
  }
}

function Layout() {
  const auth = useAuth();
  const access = useAccess();
  return (
    <>
      <header>
        <strong>Employee Management</strong>
        <nav aria-label="Main">
          {access.hr && <Link to="/">Employees</Link>}
          {access.admin && <Link to="/admin">Administration</Link>}
        </nav>
        <span>{auth.user?.profile.email}</span>
        {/* Dex does not guarantee an end-session endpoint, so sign-out is local. */}
        <button type="button" onClick={() => auth.removeUser()}>
          Sign out
        </button>
      </header>
      <main>
        {auth.error && (
          <p role="alert">
            Session problem: {auth.error.message}. Sign out and sign in again.
          </p>
        )}
        <Outlet />
      </main>
    </>
  );
}

function NoAccess() {
  return (
    <p>
      You have no access to this page. Ask an administrator to add you to the
      required group.
    </p>
  );
}
