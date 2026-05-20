import { cn } from "@/lib/utils";

export function Logo({ className, size = 32 }: { className?: string; size?: number }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 10 100 100"
      width={size}
      height={size}
      className={cn("flex-shrink-0", className)}
      aria-label="RootBox"
    >
      <defs>
        <linearGradient id="rb-cloudGrad" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor="#38BDF8" />
          <stop offset="100%" stopColor="#1D4ED8" />
        </linearGradient>
        <linearGradient id="rb-boxTop" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stopColor="#7DD3FC" />
          <stop offset="100%" stopColor="#0284C7" />
        </linearGradient>
        <linearGradient id="rb-boxLeft" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stopColor="#0284C7" />
          <stop offset="100%" stopColor="#0369A1" />
        </linearGradient>
        <linearGradient id="rb-boxRight" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stopColor="#0369A1" />
          <stop offset="100%" stopColor="#082F49" />
        </linearGradient>
      </defs>

      <g fill="none" stroke="#2DD4BF" strokeWidth="5" opacity="0.25" strokeLinejoin="round" strokeLinecap="round">
        <path d="M 38 48 L 38 53 L 20 62 L 20 86 L 50 101" />
        <path d="M 62 48 L 62 53 L 80 62 L 80 86 L 50 101" />
        <path d="M 50 48 L 50 55" />
      </g>

      <g fill="none" stroke="#10B981" strokeWidth="2.5" strokeLinejoin="round" strokeLinecap="round">
        <path d="M 38 48 L 38 53 L 20 62 L 20 86 L 50 101" />
        <path d="M 62 48 L 62 53 L 80 62 L 80 86 L 50 101" />
        <path d="M 50 48 L 50 55" />
      </g>

      <g>
        <polygon points="50,58 68,67 50,76 32,67" fill="url(#rb-boxTop)" />
        <polygon points="30,69 48,78 48,95 30,86" fill="url(#rb-boxLeft)" />
        <polygon points="70,69 52,78 52,95 70,86" fill="url(#rb-boxRight)" />
      </g>

      <path
        d="M 28 44 A 12 12 0 0 1 38 32 A 16 16 0 0 1 62 32 A 12 12 0 0 1 72 44 A 4 4 0 0 1 68 48 L 32 48 A 4 4 0 0 1 28 44 Z"
        fill="url(#rb-cloudGrad)"
      />

      <g fill="#FFFFFF" stroke="#0D9488" strokeWidth="1.5">
        <circle cx="38" cy="53" r="2.5" />
        <circle cx="20" cy="62" r="2.5" />
        <circle cx="20" cy="86" r="2.5" />
        <circle cx="62" cy="53" r="2.5" />
        <circle cx="80" cy="62" r="2.5" />
        <circle cx="80" cy="86" r="2.5" />
        <circle cx="50" cy="55" r="2.5" />
        <circle cx="50" cy="101" r="3" strokeWidth="2" />
      </g>
    </svg>
  );
}
