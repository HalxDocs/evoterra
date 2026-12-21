// Error banner for API failures: visible message, dismissible, no stack traces.
interface Props {
  message: string | null;
  onDismiss: () => void;
}

export function ErrorBanner({ message, onDismiss }: Props) {
  if (!message) return null;
  return (
    <div
      role="alert"
      style={{
        display: 'flex', alignItems: 'center', gap: 12,
        margin: '8px 14px 0', padding: '8px 12px',
        border: '1px solid var(--danger)', borderRadius: 'var(--radius-sm)',
        color: 'var(--danger)', background: 'rgba(227, 93, 106, 0.08)', fontSize: 13,
      }}
    >
      <span style={{ flex: 1 }}>{message}</span>
      <button onClick={onDismiss} aria-label="Dismiss error" style={{ padding: '0 8px' }}>✕</button>
    </div>
  );
}
