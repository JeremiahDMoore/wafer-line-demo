import type { ConnectionState } from "../types";

interface HeaderProps {
  connection: ConnectionState;
  now: Date;
  onCompose: () => void;
}

export function Header({ connection, now, onCompose }: HeaderProps) {
  return (
    <header className="topbar">
      <div className="brand-lockup">
        <div className="brand-mark" aria-hidden="true">
          <span />
          <span />
          <span />
        </div>
        <div>
          <div className="brand-name">WAFERLINE</div>
          <div className="brand-subtitle">Fab operations console</div>
        </div>
      </div>

      <div className="topbar-center" aria-label="Environment">
        <span className="eyebrow">Austin pilot line</span>
        <span className="environment">SIM / CONTROLLED</span>
      </div>

      <div className="topbar-actions">
        <div className={`connection-state ${connection}`}>
          <span className="connection-dot" />
          {connection}
        </div>
        <time className="clock" dateTime={now.toISOString()}>
          {now.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" })}
          <small>{now.toLocaleDateString([], { month: "short", day: "2-digit" })}</small>
        </time>
        <button className="button button-accent compact" onClick={onCompose}>
          <span>+</span> Compose run
        </button>
      </div>
    </header>
  );
}
