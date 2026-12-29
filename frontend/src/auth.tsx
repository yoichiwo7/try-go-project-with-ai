import { UserManager } from "oidc-client-ts";
import type { ReactNode } from "react";
import { AuthProvider, useAuth } from "react-oidc-context";

export function createUserManager() {
  return new UserManager({
    authority:
      import.meta.env.VITE_OIDC_AUTHORITY ?? "http://localhost:5556/dex",
    client_id: import.meta.env.VITE_OIDC_CLIENT_ID ?? "web",
    redirect_uri: `${window.location.origin}/`,
    // The audience scope is Dex-specific: it makes the token valid for the API client.
    scope:
      "openid profile email groups offline_access audience:server:client_id:employee-api",
  });
}

/** Hides what the server would reject anyway. The server enforces access. */
export function useAccess() {
  const groups = useAuth().user?.profile.groups;
  const inGroup = (name: string) =>
    Array.isArray(groups) && groups.includes(name);
  return { hr: inGroup("hr"), admin: inGroup("admin") };
}

export function RequireSignIn({
  userManager,
  children,
}: {
  userManager: UserManager;
  children: ReactNode;
}) {
  return (
    <AuthProvider
      userManager={userManager}
      onSigninCallback={removeSignInParams}
    >
      <SignInGate>{children}</SignInGate>
    </AuthProvider>
  );
}

function removeSignInParams() {
  window.history.replaceState({}, "", window.location.pathname);
}

function SignInGate({ children }: { children: ReactNode }) {
  const auth = useAuth();

  if (auth.isAuthenticated) {
    return children;
  }
  if (auth.isLoading) {
    return <p role="status">Signing in...</p>;
  }
  return (
    <main className="sign-in">
      <h1>Employee Management</h1>
      {auth.error && <p role="alert">Sign-in failed: {auth.error.message}</p>}
      <button type="button" onClick={() => auth.signinRedirect()}>
        Sign in
      </button>
    </main>
  );
}
