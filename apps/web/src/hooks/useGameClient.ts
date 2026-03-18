import { useEffect, useRef, useState } from "react";
import type { LeaderboardUpdate, WorldUpdate } from "@ironreach/protocol";
import { decodeServerMessage, encodeClientMessage } from "@ironreach/protocol";

type Dimensions = {
  mapWidth: number;
  mapHeight: number;
  tileSize: number;
};

type MatchmakeResponse = {
  roomId: string;
  wsUrl: string;
};

const gatewayUrl = import.meta.env.VITE_GATEWAY_URL ?? "http://localhost:8080";

export function useGameClient() {
  const [connected, setConnected] = useState(false);
  const [connecting, setConnecting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [world, setWorld] = useState<WorldUpdate | null>(null);
  const [leaderboard, setLeaderboard] = useState<LeaderboardUpdate>({ entries: [] });
  const [localPlayerId, setLocalPlayerId] = useState<string | null>(null);
  const [dimensions, setDimensions] = useState<Dimensions | null>(null);
  const socketRef = useRef<WebSocket | null>(null);
  const lastSplitRef = useRef(false);
  const seqRef = useRef(0);

  useEffect(() => {
    return () => {
      socketRef.current?.close();
    };
  }, []);

  async function connect(nickname: string) {
    if (connecting) {
      return;
    }

    setConnecting(true);
    setError(null);
    setConnected(false);
    setWorld(null);
    setLeaderboard({ entries: [] });

    try {
      const response = await fetch(`${gatewayUrl}/matchmake`, {
        method: "POST",
        headers: {
          "content-type": "application/json"
        },
        body: JSON.stringify({ nickname })
      });

      if (!response.ok) {
        throw new Error(`matchmaking failed with status ${response.status}`);
      }

      const payload = (await response.json()) as MatchmakeResponse;
      const socket = new WebSocket(payload.wsUrl);
      socket.binaryType = "arraybuffer";
      socketRef.current = socket;

      socket.onopen = () => {
        socket.send(
          encodeClientMessage({
            join: {
              nickname,
              roomId: payload.roomId
            }
          })
        );
      };

      socket.onmessage = (event) => {
        const bytes = new Uint8Array(event.data as ArrayBuffer);
        const message = decodeServerMessage(bytes);

        if (message.joinAccepted) {
          const joinAccepted = message.joinAccepted;
          setLocalPlayerId(joinAccepted.playerId);
          setDimensions({
            mapWidth: joinAccepted.mapWidth,
            mapHeight: joinAccepted.mapHeight,
            tileSize: joinAccepted.tileSize
          });
          setConnected(true);
          setConnecting(false);
          return;
        }

        if (message.worldUpdate) {
          setWorld(message.worldUpdate);
          return;
        }

        if (message.leaderboard) {
          setLeaderboard(message.leaderboard);
          return;
        }

        if (message.error) {
          setError(message.error.message);
          setConnecting(false);
        }
      };

      socket.onclose = () => {
        setConnected(false);
        setConnecting(false);
        socketRef.current = null;
      };

      socket.onerror = () => {
        setError("websocket connection failed");
        setConnecting(false);
      };
    } catch (err) {
      setError(err instanceof Error ? err.message : "unknown matchmaking error");
      setConnecting(false);
    }
  }

  function sendPointer(targetX: number, targetY: number) {
    const socket = socketRef.current;
    if (!socket || socket.readyState !== WebSocket.OPEN) {
      return;
    }

    socket.send(
      encodeClientMessage({
        input: {
          targetX,
          targetY,
          split: lastSplitRef.current,
          seq: seqRef.current++
        }
      })
    );
    lastSplitRef.current = false;
  }

  function triggerSplit() {
    lastSplitRef.current = true;
  }

  return {
    connect,
    connected,
    connecting,
    error,
    world,
    leaderboard,
    localPlayerId,
    dimensions,
    sendPointer,
    triggerSplit
  };
}
