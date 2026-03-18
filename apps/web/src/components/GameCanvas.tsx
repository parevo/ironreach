import { useEffect, useMemo, useRef } from "react";
import { Application, Container, Graphics, Text } from "pixi.js";
import { CAMERA_SMOOTHING, TILE_COLORS, colorToHex, lerp, massToRadius } from "@ironreach/game-core";
import type { WorldUpdate } from "@ironreach/protocol";

type Dimensions = {
  mapWidth: number;
  mapHeight: number;
  tileSize: number;
};

type GameCanvasProps = {
  world: WorldUpdate;
  localPlayerId: string;
  dimensions: Dimensions;
  onPointer: (targetX: number, targetY: number) => void;
  onSplit: () => void;
};

export function GameCanvas({ world, localPlayerId, dimensions, onPointer, onSplit }: GameCanvasProps): JSX.Element {
  const rootRef = useRef<HTMLDivElement | null>(null);
  const appRef = useRef<Application | null>(null);
  const worldLayerRef = useRef<Container | null>(null);
  const viewportRef = useRef({ x: 0, y: 0 });

  const localPlayer = useMemo(
    () => world.players.find((player) => player.id === localPlayerId) ?? world.players[0],
    [localPlayerId, world.players]
  );

  useEffect(() => {
    const root = rootRef.current;
    if (!root || appRef.current) {
      return;
    }

    const app = new Application();
    void app.init({
      resizeTo: window,
      background: "#09111a",
      antialias: true
    }).then(() => {
      root.appendChild(app.canvas);
      const worldLayer = new Container();
      app.stage.addChild(worldLayer);
      appRef.current = app;
      worldLayerRef.current = worldLayer;
    });

    return () => {
      appRef.current?.destroy(true);
      appRef.current = null;
      worldLayerRef.current = null;
    };
  }, []);

  useEffect(() => {
    function handleMove(event: MouseEvent) {
      const app = appRef.current;
      if (!app) {
        return;
      }
      const viewport = viewportRef.current;
      const targetX = event.clientX + viewport.x - app.renderer.width / 2;
      const targetY = event.clientY + viewport.y - app.renderer.height / 2;
      onPointer(targetX, targetY);
    }

    function handleKey(event: KeyboardEvent) {
      if (event.code === "Space") {
        event.preventDefault();
        onSplit();
      }
    }

    window.addEventListener("mousemove", handleMove);
    window.addEventListener("keydown", handleKey);
    return () => {
      window.removeEventListener("mousemove", handleMove);
      window.removeEventListener("keydown", handleKey);
    };
  }, [onPointer, onSplit]);

  useEffect(() => {
    const app = appRef.current;
    const worldLayer = worldLayerRef.current;
    if (!app || !worldLayer || !localPlayer) {
      return;
    }

    viewportRef.current.x = lerp(viewportRef.current.x, localPlayer.x, CAMERA_SMOOTHING);
    viewportRef.current.y = lerp(viewportRef.current.y, localPlayer.y, CAMERA_SMOOTHING);

    worldLayer.removeChildren();
    worldLayer.position.set(
      app.renderer.width / 2 - viewportRef.current.x,
      app.renderer.height / 2 - viewportRef.current.y
    );

    const grid = new Graphics();
    const worldWidth = dimensions.mapWidth * dimensions.tileSize;
    const worldHeight = dimensions.mapHeight * dimensions.tileSize;
    grid.rect(0, 0, worldWidth, worldHeight);
    grid.stroke({ color: 0x33506d, width: 2 });

    for (const tile of world.territory) {
      const fill = tile.ownerId ? 0x245d80 : TILE_COLORS.neutral;
      grid.rect(tile.x * dimensions.tileSize, tile.y * dimensions.tileSize, dimensions.tileSize - 1, dimensions.tileSize - 1);
      grid.fill({ color: fill, alpha: tile.ownerId ? 0.78 : 0.55 });
    }

    for (const powerup of world.powerups) {
      grid.circle(powerup.x, powerup.y, 10);
      grid.fill({ color: powerup.kind === 1 ? 0xffcb3d : powerup.kind === 2 ? 0x31d3ff : 0x76e36a, alpha: 0.95 });
    }

    worldLayer.addChild(grid);

    for (const player of world.players) {
      const unit = new Graphics();
      unit.circle(player.x, player.y, massToRadius(player.mass));
      unit.fill({ color: player.color, alpha: 0.95 });
      unit.stroke({ color: 0xffffff, width: player.id === localPlayerId ? 3 : 1, alpha: 0.85 });

      const label = new Text({
        text: `${player.nickname} ${player.mass.toFixed(0)}`,
        style: {
          fill: "#ffffff",
          fontSize: 12
        }
      });
      label.anchor.set(0.5, 1.8);
      label.position.set(player.x, player.y);

      worldLayer.addChild(unit);
      worldLayer.addChild(label);
    }
  }, [dimensions.mapHeight, dimensions.mapWidth, dimensions.tileSize, localPlayer, localPlayerId, world]);

  return (
    <div className="canvas-shell">
      <div ref={rootRef} className="canvas-root" />
      <div className="reticle">
        <span />
      </div>
      <div className="footer-strip">
        <span>Player {localPlayer?.nickname}</span>
        <span>Camera {viewportRef.current.x.toFixed(0)}, {viewportRef.current.y.toFixed(0)}</span>
        <span style={{ color: colorToHex(localPlayer?.color ?? 0xffffff) }}>Color</span>
      </div>
    </div>
  );
}
