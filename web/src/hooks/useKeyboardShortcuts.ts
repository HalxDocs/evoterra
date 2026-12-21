// useKeyboardShortcuts drives the transport from the keyboard:
//   Space  start/pause
//   S      step one tick (when paused)
//   Escape clear the current selection
// Shortcuts are ignored while typing in a field or with modifiers held.
import { useEffect } from 'react';

interface Handlers {
  onToggle: () => void;
  onStep: () => void;
  onEscape: () => void;
}

function isTyping(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable;
}

export function useKeyboardShortcuts({ onToggle, onStep, onEscape }: Handlers): void {
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (isTyping(e.target) || e.metaKey || e.ctrlKey || e.altKey) return;
      switch (e.key) {
        case ' ':
          e.preventDefault();
          onToggle();
          break;
        case 's':
        case 'S':
          onStep();
          break;
        case 'Escape':
          onEscape();
          break;
      }
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [onToggle, onStep, onEscape]);
}
