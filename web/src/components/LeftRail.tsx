// Left rail navigation (blueprint §7 layout).
import './LeftRail.css';

export type Screen = 'world' | 'organisms' | 'analytics' | 'experiments' | 'settings';

const ITEMS: { id: Screen; label: string; icon: string }[] = [
  { id: 'world', label: 'World Lab', icon: '◉' },
  { id: 'organisms', label: 'Organisms', icon: '❋' },
  { id: 'analytics', label: 'Analytics', icon: '▤' },
  { id: 'experiments', label: 'Experiments', icon: '⚗' },
  { id: 'settings', label: 'Settings', icon: '⚙' },
];

interface Props {
  screen: Screen;
  onNavigate: (screen: Screen) => void;
}

export function LeftRail({ screen, onNavigate }: Props) {
  return (
    <nav className="leftrail" aria-label="Primary">
      <span className="rail-label">Workspace</span>
      {ITEMS.map((item) => (
        <button
          key={item.id}
          className="nav"
          aria-current={screen === item.id ? 'page' : undefined}
          aria-label={item.label}
          title={item.label}
          onClick={() => onNavigate(item.id)}
        >
          <span className="icon" aria-hidden="true">{item.icon}</span>
          <span className="nav-text">{item.label}</span>
        </button>
      ))}
      <div className="foot">
        HALX LAB · EXP 001
        <br />
        Simulation outcomes only — not a model of real biology.
      </div>
    </nav>
  );
}
