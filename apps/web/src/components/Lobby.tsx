type LobbyProps = {
  nickname: string;
  setNickname: (value: string) => void;
  onConnect: () => void;
  connecting: boolean;
  error: string | null;
};

export function Lobby(props: LobbyProps): JSX.Element {
  return (
    <main className="lobby-shell">
      <section className="lobby-card">
        <p className="eyebrow">Ironreach</p>
        <h1>Command the frontier.</h1>
        <p className="lobby-copy">
          Expand your border, pressure the frontline, and split your force to strike across the map.
        </p>
        <label className="field">
          <span>Nickname</span>
          <input
            value={props.nickname}
            maxLength={20}
            onChange={(event) => props.setNickname(event.target.value)}
            placeholder="Commander"
          />
        </label>
        <button className="primary-button" onClick={props.onConnect} disabled={props.connecting || !props.nickname.trim()}>
          {props.connecting ? "Deploying..." : "Enter Arena"}
        </button>
        <div className="controls-note">
          <span>Mouse to move</span>
          <span>Space to split</span>
        </div>
        {props.error ? <p className="error-text">{props.error}</p> : null}
      </section>
    </main>
  );
}
