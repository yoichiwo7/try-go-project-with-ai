import type { ConnectError } from "@connectrpc/connect";

export function ErrorMessage({ error }: { error: ConnectError | null }) {
  return error && <p role="alert">{error.message}</p>;
}
