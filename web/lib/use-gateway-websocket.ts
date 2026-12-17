"use client";

import { useEffect, useRef, useState } from "react";

export type WebSocketConnectionStatus =
  | "connecting"
  | "connected"
  | "disconnected"
  | "error";

interface UseGatewayWebSocketOptions {
  role: "rider" | "driver";
  query?: Record<string, string>;
  enabled?: boolean;
}

function gatewayWebSocketUrl(role: "rider" | "driver", query?: Record<string, string>) {
  const gatewayUrl =
    process.env.NEXT_PUBLIC_TRIP_GATEWAY_URL ??
    (typeof window === "undefined"
      ? "http://localhost:8081"
      : `${window.location.protocol}//${window.location.hostname}:8081`);
  const url = new URL(gatewayUrl);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  url.pathname = `/ws/${role}`;
  url.search = "";

  Object.entries(query ?? {}).forEach(([key, value]) => {
    if (value) {
      url.searchParams.set(key, value);
    }
  });
  return url.toString();
}

export function useGatewayWebSocket({
  role,
  query,
  enabled = true,
}: UseGatewayWebSocketOptions) {
  const [status, setStatus] = useState<WebSocketConnectionStatus>(
    enabled ? "connecting" : "disconnected",
  );
  const [lastMessage, setLastMessage] = useState<Record<string, unknown> | null>(
    null,
  );
  const [socket, setSocket] = useState<WebSocket | null>(null);
  const reconnectTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    if (!enabled) {
      return;
    }

    let disposed = false;
    let socket: WebSocket | null = null;

    function connect() {
      if (disposed) {
        return;
      }

      setStatus("connecting");
      socket = new WebSocket(gatewayWebSocketUrl(role, query));

      socket.onopen = () => {
        if (!disposed) {
          setSocket(socket);
          setStatus("connected");
        }
      };
      socket.onmessage = (event) => {
        if (disposed) {
          return;
        }
        try {
          setLastMessage(JSON.parse(event.data) as Record<string, unknown>);
        } catch {
          setLastMessage(null);
        }
      };
      socket.onclose = () => {
        if (disposed) {
          return;
        }
        setSocket(null);
        setStatus("disconnected");
        reconnectTimerRef.current = setTimeout(connect, 3000);
      };
      socket.onerror = () => {
        if (!disposed) {
          setStatus("error");
        }
      };
    }

    connect();
    return () => {
      disposed = true;
      if (reconnectTimerRef.current) {
        clearTimeout(reconnectTimerRef.current);
        reconnectTimerRef.current = null;
      }
      socket?.close();
    };
  }, [enabled, role, query]);

  function sendMessage(message: Record<string, unknown>) {
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify(message));
    }
  }

  return { status, lastMessage, sendMessage };
}
