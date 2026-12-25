export interface RegexFlags {
  i: boolean;
  m: boolean;
  s: boolean;
}

export interface EvaluateRequest {
  pattern: string;
  flags: RegexFlags;
  text: string;
  replacement: string;
}

export interface GroupSpec {
  index: number;
  name: string | null;
}

export interface CaptureGroupValue {
  index: number;
  name: string | null;
  matched: boolean;
  text: string | null;
  start: number | null;
  end: number | null;
  utf16Start: number | null;
  utf16End: number | null;
}

export interface MatchEntry {
  index: number;
  start: number;
  end: number;
  utf16Start: number;
  utf16End: number;
  text: string;
  groups: CaptureGroupValue[];
}

export interface EvaluateResponse {
  valid: boolean;
  error: string | null;
  emptyPattern: boolean;
  matches: MatchEntry[];
  totalMatches: number;
  truncated: boolean;
  groupSpecs: GroupSpec[];
  captureGroupCount: number;
  totalCapturedGroups: number;
  replacedText: string;
  elapsedUs: number;
}

export interface RegexPreset {
  id: string;
  name: string;
  description: string;
  pattern: string;
  flags: RegexFlags;
  replacement: string;
  sampleText: string;
}

export type InspectorTab = "matches" | "replace";
export type ThemeMode = "dark" | "light";
