import { createConnectTransport } from "@connectrpc/connect-web";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app";
import { createUserManager } from "./auth";
import { createAppRouter } from "./router";
import "./styles.css";
import { bearerToken } from "./transport";

const userManager = createUserManager();
const interceptors = [
  bearerToken(async () => (await userManager.getUser())?.access_token),
];
const router = createAppRouter({
  hrTransport: createConnectTransport({ baseUrl: "/api/hr", interceptors }),
  adminTransport: createConnectTransport({
    baseUrl: "/api/admin",
    interceptors,
  }),
});

const root = document.getElementById("root");
if (!root) {
  throw new Error("index.html has no #root element");
}
createRoot(root).render(
  <StrictMode>
    <App userManager={userManager} router={router} />
  </StrictMode>,
);
