import { createClient, type Transport } from "@connectrpc/connect";
import { useEffect, useState } from "react";

import { ServerService } from "./gen/tonary/v1/server_pb";

export function App({ transport }: { transport: Transport }) {
  const [status, setStatus] = useState("Connecting to the server...");

  useEffect(() => {
    const controller = new AbortController();
    createClient(ServerService, transport)
      .getServerInfo({}, { signal: controller.signal })
      .then(
        ({ version }) => setStatus(`Server version ${version}`),
        (error: unknown) => {
          if (!controller.signal.aborted) setStatus(`Server unavailable: ${String(error)}`);
        },
      );
    return () => controller.abort();
  }, [transport]);

  return (
    <main>
      <h1>Tonary</h1>
      <p>{status}</p>
    </main>
  );
}
