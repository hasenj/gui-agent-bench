const jpyFormatter = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 0,
});

export function formatJpy(amount: number): string {
  const rounded = Math.trunc(amount);
  if (rounded < 0) {
    return `-¥${jpyFormatter.format(Math.abs(rounded))}`;
  }
  return `¥${jpyFormatter.format(rounded)}`;
}

export function formatSignedJpy(amount: number): string {
  const rounded = Math.trunc(amount);
  if (rounded > 0) {
    return `+¥${jpyFormatter.format(rounded)}`;
  }
  return formatJpy(rounded);
}

export function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

const AVATAR_PALETTE = [
  "#C4573A",
  "#2B7A63",
  "#5D5C99",
  "#B57B27",
  "#2F6F95",
  "#9E4B6C",
  "#627B3B",
  "#8A5A44",
];

export function avatarColor(name: string): string {
  let hash = 0;
  for (let i = 0; i < name.length; i++) {
    hash = (hash * 31 + name.charCodeAt(i)) >>> 0;
  }
  return AVATAR_PALETTE[hash % AVATAR_PALETTE.length];
}

export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[1][0]).toUpperCase();
}
