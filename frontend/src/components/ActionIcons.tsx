type Props = { size?: number; className?: string };

const base = (size: number, className?: string) => ({
  viewBox: "0 0 32 32",
  width: size,
  height: size,
  className,
  strokeLinecap: "round" as const,
  strokeLinejoin: "round" as const,
  focusable: "false" as const,
  "aria-hidden": true,
});

export function PrinterIcon({ size = 18, className }: Props) {
  return (
    <svg {...base(size, className)}>
      <rect x="7" y="4" width="18" height="8" rx="1.5" fill="currentColor" fillOpacity={0.14} />
      <path d="M7 4h18v8H7Z" fill="none" stroke="currentColor" strokeWidth={1.8} />
      <path d="M4 12h24a2 2 0 0 1 2 2v8h-5v6H7v-6H2v-8a2 2 0 0 1 2-2Z"
            fill="currentColor" fillOpacity={0.14} />
      <path d="M4 12h24a2 2 0 0 1 2 2v8h-5M2 22v-8a2 2 0 0 1 2-2M7 22H2"
            fill="none" stroke="currentColor" strokeWidth={1.8} />
      <rect x="7" y="19" width="18" height="9" rx="1.2" fill="none" stroke="currentColor" strokeWidth={1.8} />
      <path d="M11 23h10M11 26h7" stroke="currentColor" strokeWidth={1.5} />
      <circle cx="25.5" cy="16" r="1.2" fill="currentColor" />
    </svg>
  );
}

export function InfoIcon({ size = 18, className }: Props) {
  return (
    <svg {...base(size, className)}>
      <circle cx="16" cy="16" r="12" fill="currentColor" fillOpacity={0.14} />
      <circle cx="16" cy="16" r="12" fill="none" stroke="currentColor" strokeWidth={1.9} />
      <circle cx="16" cy="10.5" r="1.7" fill="currentColor" />
      <path d="M16 15v8" stroke="currentColor" strokeWidth={2.4} />
    </svg>
  );
}

export function FolderIcon({ size = 16, className }: Props) {
  return (
    <svg {...base(size, className)}>
      <path d="M3 8h9l3 4h14v14H3Z" fill="currentColor" fillOpacity={0.14} />
      <path d="M3 8h9l3 4h14v14H3Z" fill="none" stroke="currentColor" strokeWidth={1.8} />
    </svg>
  );
}

export function ExternalIcon({ size = 16, className }: Props) {
  return (
    <svg {...base(size, className)}>
      <path d="M18 5h9v9M27 5 15 17" fill="none" stroke="currentColor" strokeWidth={2} />
      <path d="M24 19v8H5V8h8" fill="none" stroke="currentColor" strokeWidth={2} />
    </svg>
  );
}