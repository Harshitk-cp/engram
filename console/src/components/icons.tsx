// Shared thin-stroke icon set (feather-style), so the console stops leaning on
// emoji glyphs for status. All inherit `currentColor` and take an optional size.

type P = { size?: number };
const svg = (size: number) => ({
  width: size,
  height: size,
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 1.8,
  strokeLinecap: "round" as const,
  strokeLinejoin: "round" as const,
  "aria-hidden": true,
});

export function ShieldIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
    </svg>
  );
}
export function ShieldCheckIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
      <path d="M9 11.6l2 2 4-4" />
    </svg>
  );
}
export function ShieldAlertIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
      <path d="M12 8v4.5" />
      <path d="M12 16h.01" />
    </svg>
  );
}
export function ClockIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 7.5V12l3 2" />
    </svg>
  );
}
export function AlertTriangleIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <path d="M12 3.6l9.4 16.4H2.6z" />
      <path d="M12 10v4" />
      <path d="M12 17.4h.01" />
    </svg>
  );
}
export function CheckIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <path d="M20 6L9 17l-5-5" />
    </svg>
  );
}
export function XIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <path d="M18 6L6 18M6 6l12 12" />
    </svg>
  );
}
export function InfoIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 11.5v4.5" />
      <path d="M12 7.7h.01" />
    </svg>
  );
}
export function LinkIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)}>
      <path d="M9 17H7A5 5 0 0 1 7 7h2" />
      <path d="M15 7h2a5 5 0 0 1 0 10h-2" />
      <path d="M8 12h8" />
    </svg>
  );
}
export function SpinnerIcon({ size = 16 }: P) {
  return (
    <svg {...svg(size)} className="spin">
      <path d="M12 3a9 9 0 1 0 9 9" />
    </svg>
  );
}
