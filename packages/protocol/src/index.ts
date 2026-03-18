export type JoinRequest = {
  nickname: string;
  roomId: string;
};

export type JoinAccepted = {
  playerId: string;
  roomId: string;
  mapWidth: number;
  mapHeight: number;
  tileSize: number;
};

export type PlayerInput = {
  targetX: number;
  targetY: number;
  split: boolean;
  seq: number;
};

export type PlayerState = {
  id: string;
  nickname: string;
  x: number;
  y: number;
  mass: number;
  color: number;
  isSelf: boolean;
  isSplit: boolean;
};

export type TerritoryTile = {
  x: number;
  y: number;
  ownerId: string;
  strength: number;
};

export type PowerupState = {
  id: string;
  kind: number;
  x: number;
  y: number;
};

export type WorldUpdate = {
  tick: bigint;
  players: PlayerState[];
  territory: TerritoryTile[];
  powerups: PowerupState[];
  totalMass: number;
  cameraX: number;
  cameraY: number;
};

export type LeaderboardEntry = {
  playerId: string;
  nickname: string;
  mass: number;
  rank: number;
};

export type LeaderboardUpdate = {
  entries: LeaderboardEntry[];
};

export type ErrorMessage = {
  message: string;
};

export type ClientMessage =
  | { join: JoinRequest; input?: never }
  | { input: PlayerInput; join?: never };

export type ServerMessage =
  | { joinAccepted: JoinAccepted; worldUpdate?: never; leaderboard?: never; error?: never }
  | { worldUpdate: WorldUpdate; joinAccepted?: never; leaderboard?: never; error?: never }
  | { leaderboard: LeaderboardUpdate; joinAccepted?: never; worldUpdate?: never; error?: never }
  | { error: ErrorMessage; joinAccepted?: never; worldUpdate?: never; leaderboard?: never };

const textEncoder = new TextEncoder();
const textDecoder = new TextDecoder();

class Writer {
  private buf: number[] = [];

  bytes(): Uint8Array {
    return Uint8Array.from(this.buf);
  }

  tag(field: number, wireType: number): void {
    this.varint((field << 3) | wireType);
  }

  varint(value: number | bigint): void {
    let v = typeof value === "bigint" ? value : BigInt(value >>> 0 === value ? value : Math.floor(value));
    while (v >= 0x80n) {
      this.buf.push(Number((v & 0x7fn) | 0x80n));
      v >>= 7n;
    }
    this.buf.push(Number(v));
  }

  float32(value: number): void {
    const arr = new ArrayBuffer(4);
    new DataView(arr).setFloat32(0, value, true);
    const bytes = new Uint8Array(arr);
    for (const b of bytes) {
      this.buf.push(b);
    }
  }

  bool(value: boolean): void {
    this.varint(value ? 1 : 0);
  }

  string(value: string): void {
    const encoded = textEncoder.encode(value);
    this.varint(encoded.length);
    for (const b of encoded) {
      this.buf.push(b);
    }
  }

  nested(field: number, fn: (writer: Writer) => void): void {
    const child = new Writer();
    fn(child);
    const bytes = child.bytes();
    this.tag(field, 2);
    this.varint(bytes.length);
    for (const b of bytes) {
      this.buf.push(b);
    }
  }
}

class Reader {
  private pos = 0;

  constructor(private readonly buf: Uint8Array) {}

  eof(): boolean {
    return this.pos >= this.buf.length;
  }

  readTag(): { field: number; wireType: number } {
    const raw = Number(this.varint());
    return { field: raw >>> 3, wireType: raw & 7 };
  }

  varint(): bigint {
    let shift = 0n;
    let result = 0n;
    for (;;) {
      const byte = this.buf[this.pos++];
      result |= BigInt(byte & 0x7f) << shift;
      if ((byte & 0x80) === 0) {
        return result;
      }
      shift += 7n;
    }
  }

  float32(): number {
    const value = new DataView(this.buf.buffer, this.buf.byteOffset + this.pos, 4).getFloat32(0, true);
    this.pos += 4;
    return value;
  }

  bool(): boolean {
    return this.varint() === 1n;
  }

  string(): string {
    const length = Number(this.varint());
    const out = textDecoder.decode(this.buf.subarray(this.pos, this.pos + length));
    this.pos += length;
    return out;
  }

  nested(): Reader {
    const length = Number(this.varint());
    const slice = this.buf.subarray(this.pos, this.pos + length);
    this.pos += length;
    return new Reader(slice);
  }

  skip(wireType: number): void {
    switch (wireType) {
      case 0:
        this.varint();
        return;
      case 2: {
        const length = Number(this.varint());
        this.pos += length;
        return;
      }
      case 5:
        this.pos += 4;
        return;
      default:
        throw new Error(`unsupported wire type ${wireType}`);
    }
  }
}

function encodeJoinRequest(message: JoinRequest): Uint8Array {
  const w = new Writer();
  w.tag(1, 2);
  w.string(message.nickname);
  w.tag(2, 2);
  w.string(message.roomId);
  return w.bytes();
}

function decodeJoinRequest(reader: Reader): JoinRequest {
  const message: JoinRequest = { nickname: "", roomId: "" };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.nickname = reader.string();
      continue;
    }
    if (field === 2) {
      message.roomId = reader.string();
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodePlayerInput(message: PlayerInput): Uint8Array {
  const w = new Writer();
  w.tag(1, 5);
  w.float32(message.targetX);
  w.tag(2, 5);
  w.float32(message.targetY);
  w.tag(3, 0);
  w.bool(message.split);
  w.tag(4, 0);
  w.varint(message.seq);
  return w.bytes();
}

function decodePlayerInput(reader: Reader): PlayerInput {
  const message: PlayerInput = { targetX: 0, targetY: 0, split: false, seq: 0 };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.targetX = reader.float32();
      continue;
    }
    if (field === 2) {
      message.targetY = reader.float32();
      continue;
    }
    if (field === 3) {
      message.split = reader.bool();
      continue;
    }
    if (field === 4) {
      message.seq = Number(reader.varint());
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodeJoinAccepted(message: JoinAccepted): Uint8Array {
  const w = new Writer();
  w.tag(1, 2);
  w.string(message.playerId);
  w.tag(2, 2);
  w.string(message.roomId);
  w.tag(3, 0);
  w.varint(message.mapWidth);
  w.tag(4, 0);
  w.varint(message.mapHeight);
  w.tag(5, 0);
  w.varint(message.tileSize);
  return w.bytes();
}

function decodeJoinAccepted(reader: Reader): JoinAccepted {
  const message: JoinAccepted = { playerId: "", roomId: "", mapWidth: 0, mapHeight: 0, tileSize: 0 };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.playerId = reader.string();
      continue;
    }
    if (field === 2) {
      message.roomId = reader.string();
      continue;
    }
    if (field === 3) {
      message.mapWidth = Number(reader.varint());
      continue;
    }
    if (field === 4) {
      message.mapHeight = Number(reader.varint());
      continue;
    }
    if (field === 5) {
      message.tileSize = Number(reader.varint());
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodePlayerState(message: PlayerState): Uint8Array {
  const w = new Writer();
  w.tag(1, 2);
  w.string(message.id);
  w.tag(2, 2);
  w.string(message.nickname);
  w.tag(3, 5);
  w.float32(message.x);
  w.tag(4, 5);
  w.float32(message.y);
  w.tag(5, 5);
  w.float32(message.mass);
  w.tag(6, 0);
  w.varint(message.color);
  w.tag(7, 0);
  w.bool(message.isSelf);
  w.tag(8, 0);
  w.bool(message.isSplit);
  return w.bytes();
}

function decodePlayerState(reader: Reader): PlayerState {
  const message: PlayerState = { id: "", nickname: "", x: 0, y: 0, mass: 0, color: 0, isSelf: false, isSplit: false };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.id = reader.string();
      continue;
    }
    if (field === 2) {
      message.nickname = reader.string();
      continue;
    }
    if (field === 3) {
      message.x = reader.float32();
      continue;
    }
    if (field === 4) {
      message.y = reader.float32();
      continue;
    }
    if (field === 5) {
      message.mass = reader.float32();
      continue;
    }
    if (field === 6) {
      message.color = Number(reader.varint());
      continue;
    }
    if (field === 7) {
      message.isSelf = reader.bool();
      continue;
    }
    if (field === 8) {
      message.isSplit = reader.bool();
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodeTerritoryTile(message: TerritoryTile): Uint8Array {
  const w = new Writer();
  w.tag(1, 0);
  w.varint(message.x);
  w.tag(2, 0);
  w.varint(message.y);
  w.tag(3, 2);
  w.string(message.ownerId);
  w.tag(4, 5);
  w.float32(message.strength);
  return w.bytes();
}

function decodeTerritoryTile(reader: Reader): TerritoryTile {
  const message: TerritoryTile = { x: 0, y: 0, ownerId: "", strength: 0 };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.x = Number(reader.varint());
      continue;
    }
    if (field === 2) {
      message.y = Number(reader.varint());
      continue;
    }
    if (field === 3) {
      message.ownerId = reader.string();
      continue;
    }
    if (field === 4) {
      message.strength = reader.float32();
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodePowerupState(message: PowerupState): Uint8Array {
  const w = new Writer();
  w.tag(1, 2);
  w.string(message.id);
  w.tag(2, 0);
  w.varint(message.kind);
  w.tag(3, 5);
  w.float32(message.x);
  w.tag(4, 5);
  w.float32(message.y);
  return w.bytes();
}

function decodePowerupState(reader: Reader): PowerupState {
  const message: PowerupState = { id: "", kind: 0, x: 0, y: 0 };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.id = reader.string();
      continue;
    }
    if (field === 2) {
      message.kind = Number(reader.varint());
      continue;
    }
    if (field === 3) {
      message.x = reader.float32();
      continue;
    }
    if (field === 4) {
      message.y = reader.float32();
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodeWorldUpdate(message: WorldUpdate): Uint8Array {
  const w = new Writer();
  w.tag(1, 0);
  w.varint(message.tick);
  for (const player of message.players) {
    w.nested(2, (child) => {
      for (const b of encodePlayerState(player)) {
        (child as any).buf.push(b);
      }
    });
  }
  for (const tile of message.territory) {
    w.nested(3, (child) => {
      for (const b of encodeTerritoryTile(tile)) {
        (child as any).buf.push(b);
      }
    });
  }
  for (const powerup of message.powerups) {
    w.nested(4, (child) => {
      for (const b of encodePowerupState(powerup)) {
        (child as any).buf.push(b);
      }
    });
  }
  w.tag(5, 5);
  w.float32(message.totalMass);
  w.tag(6, 5);
  w.float32(message.cameraX);
  w.tag(7, 5);
  w.float32(message.cameraY);
  return w.bytes();
}

function decodeWorldUpdate(reader: Reader): WorldUpdate {
  const message: WorldUpdate = {
    tick: 0n,
    players: [],
    territory: [],
    powerups: [],
    totalMass: 0,
    cameraX: 0,
    cameraY: 0
  };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.tick = reader.varint();
      continue;
    }
    if (field === 2) {
      message.players.push(decodePlayerState(reader.nested()));
      continue;
    }
    if (field === 3) {
      message.territory.push(decodeTerritoryTile(reader.nested()));
      continue;
    }
    if (field === 4) {
      message.powerups.push(decodePowerupState(reader.nested()));
      continue;
    }
    if (field === 5) {
      message.totalMass = reader.float32();
      continue;
    }
    if (field === 6) {
      message.cameraX = reader.float32();
      continue;
    }
    if (field === 7) {
      message.cameraY = reader.float32();
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodeLeaderboardEntry(message: LeaderboardEntry): Uint8Array {
  const w = new Writer();
  w.tag(1, 2);
  w.string(message.playerId);
  w.tag(2, 2);
  w.string(message.nickname);
  w.tag(3, 5);
  w.float32(message.mass);
  w.tag(4, 0);
  w.varint(message.rank);
  return w.bytes();
}

function decodeLeaderboardEntry(reader: Reader): LeaderboardEntry {
  const message: LeaderboardEntry = { playerId: "", nickname: "", mass: 0, rank: 0 };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.playerId = reader.string();
      continue;
    }
    if (field === 2) {
      message.nickname = reader.string();
      continue;
    }
    if (field === 3) {
      message.mass = reader.float32();
      continue;
    }
    if (field === 4) {
      message.rank = Number(reader.varint());
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodeLeaderboardUpdate(message: LeaderboardUpdate): Uint8Array {
  const w = new Writer();
  for (const entry of message.entries) {
    w.nested(1, (child) => {
      for (const b of encodeLeaderboardEntry(entry)) {
        (child as any).buf.push(b);
      }
    });
  }
  return w.bytes();
}

function decodeLeaderboardUpdate(reader: Reader): LeaderboardUpdate {
  const message: LeaderboardUpdate = { entries: [] };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.entries.push(decodeLeaderboardEntry(reader.nested()));
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

function encodeErrorMessage(message: ErrorMessage): Uint8Array {
  const w = new Writer();
  w.tag(1, 2);
  w.string(message.message);
  return w.bytes();
}

function decodeErrorMessage(reader: Reader): ErrorMessage {
  const message: ErrorMessage = { message: "" };
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      message.message = reader.string();
      continue;
    }
    reader.skip(wireType);
  }
  return message;
}

export function encodeClientMessage(message: ClientMessage): Uint8Array {
  const w = new Writer();
  if (message.join) {
    w.nested(1, (child) => {
      for (const b of encodeJoinRequest(message.join)) {
        (child as any).buf.push(b);
      }
    });
  }
  if (message.input) {
    w.nested(2, (child) => {
      for (const b of encodePlayerInput(message.input)) {
        (child as any).buf.push(b);
      }
    });
  }
  return w.bytes();
}

export function decodeClientMessage(bytes: Uint8Array): ClientMessage {
  const reader = new Reader(bytes);
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      return { join: decodeJoinRequest(reader.nested()) };
    }
    if (field === 2) {
      return { input: decodePlayerInput(reader.nested()) };
    }
    reader.skip(wireType);
  }
  throw new Error("empty client message");
}

export function encodeServerMessage(message: ServerMessage): Uint8Array {
  const w = new Writer();
  if (message.joinAccepted) {
    w.nested(1, (child) => {
      for (const b of encodeJoinAccepted(message.joinAccepted)) {
        (child as any).buf.push(b);
      }
    });
  }
  if (message.worldUpdate) {
    w.nested(2, (child) => {
      for (const b of encodeWorldUpdate(message.worldUpdate)) {
        (child as any).buf.push(b);
      }
    });
  }
  if (message.leaderboard) {
    w.nested(3, (child) => {
      for (const b of encodeLeaderboardUpdate(message.leaderboard)) {
        (child as any).buf.push(b);
      }
    });
  }
  if (message.error) {
    w.nested(4, (child) => {
      for (const b of encodeErrorMessage(message.error)) {
        (child as any).buf.push(b);
      }
    });
  }
  return w.bytes();
}

export function decodeServerMessage(bytes: Uint8Array): ServerMessage {
  const reader = new Reader(bytes);
  while (!reader.eof()) {
    const { field, wireType } = reader.readTag();
    if (field === 1) {
      return { joinAccepted: decodeJoinAccepted(reader.nested()) };
    }
    if (field === 2) {
      return { worldUpdate: decodeWorldUpdate(reader.nested()) };
    }
    if (field === 3) {
      return { leaderboard: decodeLeaderboardUpdate(reader.nested()) };
    }
    if (field === 4) {
      return { error: decodeErrorMessage(reader.nested()) };
    }
    reader.skip(wireType);
  }
  throw new Error("empty server message");
}
