// ícones dos controles do player
type IconProps = { size?: number };

export function PlayIcon({ size = 24 }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <path d="M8 5.5v13a1 1 0 0 0 1.5.86l10.5-6.5a1 1 0 0 0 0-1.72L9.5 4.64A1 1 0 0 0 8 5.5z" />
    </svg>
  );
}

export function PauseIcon({ size = 24 }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <rect x="6" y="5" width="4" height="14" rx="1" />
      <rect x="14" y="5" width="4" height="14" rx="1" />
    </svg>
  );
}

export function PrevIcon({ size = 20 }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <rect x="5" y="5" width="2.5" height="14" rx="1" />
      <path d="M19 6.2v11.6a1 1 0 0 1-1.53.85L9.2 13.7a2 2 0 0 1 0-3.4l8.27-4.95A1 1 0 0 1 19 6.2z" />
    </svg>
  );
}

export function NextIcon({ size = 20 }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <rect x="16.5" y="5" width="2.5" height="14" rx="1" />
      <path d="M5 6.2v11.6a1 1 0 0 0 1.53.85l8.27-4.95a2 2 0 0 0 0-3.4L6.53 5.35A1 1 0 0 0 5 6.2z" />
    </svg>
  );
}

export function NoteIcon({ size = 24 }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <path d="M19 3.5v11.25a3.25 3.25 0 1 1-2-3V7.6l-8 1.6v7.55a3.25 3.25 0 1 1-2-3V6.4a1 1 0 0 1 .8-.98l10-2A1 1 0 0 1 19 4.4z" />
    </svg>
  );
}
