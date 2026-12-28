// @vitest-environment jsdom
import { createRouterTransport } from "@connectrpc/connect";
import { createRoot } from "react-dom/client";
import { expect, test, vi } from "vitest";

import { App } from "./App";
import { ServerService } from "./gen/tonary/v1/server_pb";

test("shows the version the server reports", async () => {
  const transport = createRouterTransport(({ service }) => {
    service(ServerService, { getServerInfo: () => ({ version: "v1.2.3-test" }) });
  });
  const container = document.createElement("div");
  const root = createRoot(container);

  root.render(<App transport={transport} />);

  await vi.waitFor(() => expect(container.textContent).toContain("Server version v1.2.3-test"));
  root.unmount();
});
