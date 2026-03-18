export const POWERUP_MASS = 1;
export const POWERUP_SPEED = 2;
export const POWERUP_PRODUCTION = 3;

export const WORLD_PADDING_TILES = 8;
export const LEADERBOARD_SIZE = 10;
export const CAMERA_SMOOTHING = 0.12;
export const TILE_COLORS = {
  neutral: 0x1f2633,
  contested: 0x915f1a
};

export function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}

export function lerp(start: number, end: number, alpha: number): number {
  return start + (end - start) * alpha;
}

export function massToRadius(mass: number): number {
  return 8 + Math.sqrt(Math.max(mass, 1)) * 2.6;
}

export function colorToHex(color: number): string {
  return `#${color.toString(16).padStart(6, "0")}`;
}
