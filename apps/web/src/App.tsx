import { useState } from "react";
import { GameCanvas } from "./components/GameCanvas";
import { Hud } from "./components/Hud";
import { Lobby } from "./components/Lobby";
import { useGameClient } from "./hooks/useGameClient";

export default function App(): JSX.Element {
  const [nickname, setNickname] = useState("Commander");
  const {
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
  } = useGameClient();

  if (!connected || !world || !dimensions || !localPlayerId) {
    return (
      <Lobby
        nickname={nickname}
        setNickname={setNickname}
        onConnect={() => connect(nickname)}
        connecting={connecting}
        error={error}
      />
    );
  }

  return (
    <main className="app-shell">
      <GameCanvas
        world={world}
        localPlayerId={localPlayerId}
        dimensions={dimensions}
        onPointer={sendPointer}
        onSplit={triggerSplit}
      />
      <Hud
        world={world}
        leaderboard={leaderboard}
        dimensions={dimensions}
        localPlayerId={localPlayerId}
      />
    </main>
  );
}

