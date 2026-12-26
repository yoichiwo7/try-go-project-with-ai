import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import type { UserManager } from "oidc-client-ts";
import { useState } from "react";
import { RequireSignIn } from "./auth";
import type { AppRouter } from "./router";

export function App({
  userManager,
  router,
}: {
  userManager: UserManager;
  router: AppRouter;
}) {
  const [queryClient] = useState(
    () => new QueryClient({ defaultOptions: { queries: { retry: false } } }),
  );
  return (
    <RequireSignIn userManager={userManager}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </RequireSignIn>
  );
}
