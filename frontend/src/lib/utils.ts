import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

// Extract a useful message from an unknown error object (Axios, Error, string, etc.)
export function extractErrorMessage(err: unknown): string {
  if (!err) return "";
  if (typeof err === "string") return err;
  if (err instanceof Error) return err.message;
  try {
    const maybe = err as { response?: { data?: unknown }; message?: unknown };
    const resp = maybe.response?.data;
    const getCandidateFrom = (v: unknown): unknown => {
      if (!v || typeof v !== "object") return undefined;
      const obj = v as Record<string, unknown>;
      if ("error" in obj) return obj["error"];
      if ("message" in obj) return obj["message"];
      return undefined;
    };
    const candidate = getCandidateFrom(resp) ?? maybe.message;
    if (!candidate) return JSON.stringify(resp ?? maybe.message ?? err);
    if (typeof candidate === "string") return candidate;
    return String(candidate);
  } catch {
    return String(err);
  }
}
