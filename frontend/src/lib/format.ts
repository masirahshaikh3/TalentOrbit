/** Date helpers shared by the dashboards. */

const DAY_MS = 86_400_000;

/** "2d ago", "just now", "3w ago" for recent timestamps. */
export function relativeTime(isoDate: string): string {
  const then = new Date(isoDate).getTime();
  if (Number.isNaN(then)) return isoDate;
  const diff = Date.now() - then;
  if (diff < 0) return "just now";
  const minutes = Math.floor(diff / 60_000);
  if (minutes < 1) return "just now";
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(diff / DAY_MS);
  if (days < 7) return `${days}d ago`;
  const weeks = Math.floor(days / 7);
  if (weeks < 5) return `${weeks}w ago`;
  return formatDate(isoDate);
}

/** Locale-aware medium date, e.g. "2 Dec 2026". */
export function formatDate(isoDate: string): string {
  const date = new Date(isoDate);
  if (Number.isNaN(date.getTime())) return isoDate;
  return date.toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

/** "Dec 2026" for start/end dates that carry a day. */
export function formatMonthYear(isoDate: string): string {
  if (!isoDate) return "";
  const date = new Date(isoDate);
  if (Number.isNaN(date.getTime())) return isoDate;
  return date.toLocaleDateString("en-GB", { month: "short", year: "numeric" });
}

/** "Mar 2023 – Present" style range for an experience or education entry. */
export function formatPeriod(start: string, end: string, current = false): string {
  const from = formatMonthYear(start);
  if (current || !end) return from ? `${from} – Present` : "Present";
  return from ? `${from} – ${formatMonthYear(end)}` : formatMonthYear(end);
}

/** Two-letter initials for an avatar, e.g. "Ada Lovelace" → "AL". */
export function initialsOf(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

const CURRENCY_SYMBOL: Record<string, string> = {
  EUR: "€",
  GBP: "£",
  USD: "$",
};

/** Compact salary rendering: "€80k – €110k", "From €80k", or "" when unset. */
export function formatSalary(min: number | null, max: number | null, currency: string): string {
  if (min == null && max == null) return "";
  const symbol = CURRENCY_SYMBOL[currency?.toUpperCase()] ?? `${currency?.toUpperCase() ?? ""} `;
  const compact = (value: number) =>
    value >= 1000 ? `${Math.round(value / 1000)}k` : String(value);
  if (min != null && max != null) return `${symbol}${compact(min)} – ${symbol}${compact(max)}`;
  if (min != null) return `From ${symbol}${compact(min)}`;
  return `Up to ${symbol}${compact(max as number)}`;
}

/** Human-readable byte size for uploaded documents. */
export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
