import {
  MutationCache,
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";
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
  const [queryClient] = useState(createQueryClient);
  return (
    <RequireSignIn userManager={userManager}>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </RequireSignIn>
  );
}

function createQueryClient(): QueryClient {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
    // Any change can affect any list, so pages do not name the lists to refresh.
    mutationCache: new MutationCache({
      onSuccess: () => client.invalidateQueries(),
    }),
  });
  return client;
}
