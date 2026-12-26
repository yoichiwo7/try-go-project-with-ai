import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  server: {
    host: "localhost",
    port: 5173,
    // The port is part of the redirect URI registered with the identity provider.
    strictPort: true,
    // Same-origin API calls keep CORS out of the backend.
    proxy: {
      "/api/hr": {
        target: "http://localhost:8080",
        rewrite: (path) => path.replace("/api/hr", ""),
      },
      "/api/admin": {
        target: "http://localhost:8081",
        rewrite: (path) => path.replace("/api/admin", ""),
      },
    },
  },
  test: {
    environment: "happy-dom",
    // Testing Library unmounts between tests only when afterEach is global.
    globals: true,
  },
});
