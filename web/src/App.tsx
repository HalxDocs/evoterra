// App shell: top bar, left rail, active screen and the persistent transport
// bar (blueprint §7 layout: canvas is the hero, controls support it).
import { useMemo, useState } from 'react';
import { LeftRail, type Screen } from './components/LeftRail';
import { TopBar } from './components/TopBar';
import { ErrorBanner } from './components/ErrorBanner';
import { TransportBar } from './features/controls/TransportBar';
import { FirstRun } from './features/world/FirstRun';
import { WorldCanvas } from './features/world/WorldCanvas';
import { Inspector } from './features/inspector/Inspector';
import { Analytics } from './features/analytics/Analytics';
import { Experiments } from './features/experiments/Experiments';
import { OrganismsTable } from './features/organisms/OrganismsTable';
import { Settings } from './features/settings/Settings';
import { useEvents } from './hooks/useEvents';
import { useKeyboardShortcuts } from './hooks/useKeyboardShortcuts';
import { useRun } from './hooks/useRun';
import './styles/layout.css';

const SCREEN_TITLES: Record<Screen, string> = {
  world: 'World Lab',
  organisms: 'Organisms',
  analytics: 'Analytics',
  experiments: 'Experiments',
  settings: 'Settings',
};

export default function App() {
  const controller = useRun();
  const { run, snapshot, error, savedAt, clearError } = controller;
  const [screen, setScreen] = useState<Screen>('world');
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [speed, setSpeed] = useState(30);
  const events = useEvents(run?.id ?? null, 2000, 300);

  const selected = useMemo(
    () => snapshot?.organisms.find((o) => o.id === selectedId) ?? null,
    [snapshot, selectedId],
  );
  const energyCapacity = snapshot?.energy_capacity ?? 100;

  const handleSpeed = (tps: number) => {
    setSpeed(tps);
    void controller.setSpeed(tps);
  };

  const running = run?.status === 'running';
  useKeyboardShortcuts({
    onToggle: () => {
      if (!run) return;
      void (running ? controller.pause() : controller.start());
    },
    onStep: () => {
      if (run && !running) void controller.step(1);
    },
    onEscape: () => setSelectedId(null),
  });

  return (
    <div className="shell">
      <a className="skip-link" href="#main-content">Skip to content</a>
      <TopBar run={run} savedAt={savedAt} />
      <ErrorBanner message={error} onDismiss={clearError} />
      <div aria-live="polite" style={{ position: 'absolute', width: 1, height: 1, overflow: 'hidden', clip: 'rect(0 0 0 0)' }}>
        {run ? `Run ${run.name}: ${running ? 'running' : run.status}` : 'No active run'}
        {snapshot?.extinct ? '. Population extinct.' : ''}
      </div>
      <div className="shell-body">
        <LeftRail screen={screen} onNavigate={setScreen} />
        <main className="main-col" id="main-content" tabIndex={-1}>
          <h1 className="sr-only">EvoTerra · {SCREEN_TITLES[screen]}</h1>
          <div className="screen">
            {screen === 'world' && !run && <FirstRun controller={controller} />}
            {screen === 'world' && run && (
              <div className="world-layout">
                <WorldCanvas snapshot={snapshot} selectedId={selectedId} onSelect={setSelectedId} />
                <div className="inspector-col">
                  <Inspector
                    organism={selected}
                    energyCapacity={energyCapacity}
                    events={events}
                    runId={run?.id ?? null}
                    onClose={() => setSelectedId(null)}
                  />
                </div>
              </div>
            )}
            {screen === 'organisms' && (
              <div className="organisms-layout">
                <OrganismsTable snapshot={snapshot} selectedId={selectedId} onSelect={setSelectedId} />
                <div className="inspector-col">
                  <Inspector
                    organism={selected}
                    energyCapacity={energyCapacity}
                    events={events}
                    runId={run?.id ?? null}
                    onClose={() => setSelectedId(null)}
                  />
                </div>
              </div>
            )}
            {screen === 'analytics' && <div style={{ flex: 1, minHeight: 0, display: 'flex' }}><Analytics run={run} snapshot={snapshot} /></div>}
            {screen === 'experiments' && <div style={{ flex: 1, minHeight: 0, display: 'flex' }}><Experiments controller={controller} /></div>}
            {screen === 'settings' && <div style={{ flex: 1, minHeight: 0, display: 'flex' }}><Settings run={run} snapshot={snapshot} controller={controller} /></div>}
          </div>
          <TransportBar controller={controller} snapshot={snapshot} speed={speed} onSpeedChange={handleSpeed} />
        </main>
      </div>
    </div>
  );
}
