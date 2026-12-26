import type { Interceptor } from "@connectrpc/connect";

/** Reads the token on every call, so that a silent renewal takes effect at once. */
export function bearerToken(
  getAccessToken: () => Promise<string | undefined>,
): Interceptor {
  return (next) => async (req) => {
    const token = await getAccessToken();
    if (token) {
      req.header.set("Authorization", `Bearer ${token}`);
    }
    return next(req);
  };
}
