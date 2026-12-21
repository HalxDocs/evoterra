// Design tokens from blueprint §7. Dark "scientific observation console".
export const palette = {
  background: '#080D12',
  surface: '#111A22',
  surfaceRaised: '#17232D',
  border: '#263640',
  primary: '#35D07F',
  mint: '#8BE8B0',
  text: '#E8F0EC',
  muted: '#93A39B',
  food: '#E5B85C',
  predator: '#F07869',
  warning: '#E8A84B',
  danger: '#E35D6A',
} as const;

export type PaletteToken = keyof typeof palette;
