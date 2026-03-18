import { useEffect, useRef } from "react";
import type { LeaderboardUpdate, WorldUpdate } from "@ironreach/protocol";
import { colorToHex, LEADERBOARD_SIZE } from "@ironreach/game-core";

type Dimensions = {
  mapWidth: number;
  mapHeight: number;
  tileSize: number;
};

type HudProps = {
  world: WorldUpdate;
  leaderboard: LeaderboardUpdate;
  dimensions: Dimensions;
  localPlayerId: string;
};

export function Hud({ world, leaderboard, dimensions, localPlayerId }: HudProps): JSX.Element {
  const minimapRef = useRef<HTMLCanvasElement | null>(null);
  const localPlayer = world.players.find((player) => player.id === localPlayerId);

  useEffect(() => {
    const canvas = minimapRef.current;
    if (!canvas) {
      return;
    }

    const ctx = canvas.getContext("2d");
    if (!ctx) {
      return;
    }

    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.fillStyle = "#101722";
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    const tileWidth = canvas.width / dimensions.mapWidth;
    const tileHeight = canvas.height / dimensions.mapHeight;
    for (const tile of world.territory) {
      ctx.fillStyle = tile.ownerId ? "rgba(103, 201, 255, 0.7)" : "rgba(255,255,255,0.05)";
      ctx.fillRect(tile.x * tileWidth, tile.y * tileHeight, tileWidth, tileHeight);
    }

    for (const player of world.players) {
      ctx.fillStyle = colorToHex(player.color);
      ctx.beginPath();
      ctx.arc((player.x / (dimensions.mapWidth * dimensions.tileSize)) * canvas.width, (player.y / (dimensions.mapHeight * dimensions.tileSize)) * canvas.height, 3, 0, Math.PI * 2);
      ctx.fill();
    }
  }, [dimensions.mapHeight, dimensions.mapWidth, dimensions.tileSize, world]);

  return (
    <>
      <section className="hud-panel hud-top-left">
        <p className="hud-title">Status</p>
        <p>Tick {world.tick.toString()}</p>
        <p>Mass {localPlayer?.mass.toFixed(1) ?? "0.0"}</p>
        <p>Income Tiles {world.territory.filter((tile) => tile.ownerId === localPlayerId).length}</p>
      </section>

      <section className="hud-panel hud-top-right">
        <p className="hud-title">Leaderboard</p>
        <ol className="leaderboard-list">
          {leaderboard.entries.slice(0, LEADERBOARD_SIZE).map((entry) => (
            <li key={entry.playerId}>
              <span>{entry.rank}. {entry.nickname}</span>
              <strong>{entry.mass.toFixed(1)}</strong>
            </li>
          ))}
        </ol>
      </section>

      <section className="hud-panel hud-bottom-left">
        <p className="hud-title">Minimap</p>
        <canvas ref={minimapRef} width={180} height={180} />
      </section>
    </>
  );
}
