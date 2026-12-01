import { readFileSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

const root = join(__dirname, "..");

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((entry) => {
    const path = join(dir, entry);
    if (statSync(path).isDirectory()) return sources(path);
    return path.endsWith(".tsx") ? [path] : [];
  });
}

/** Class strings inside a source file, so a stray `outline-none` cannot hide in markup. */
function classStrings(source: string): string[] {
  const found: string[] = [];
  for (const match of source.matchAll(/className=(?:"([^"]*)"|`([^`]*)`)/g)) {
    found.push(match[1] ?? match[2] ?? "");
  }
  for (const match of source.matchAll(/"([^"\n]*\b(?:focus-visible|focus):[^"\n]*)"/g)) {
    found.push(match[1]!);
  }
  return found;
}

describe("focus rings", () => {
  it("never combines outline-none with a focus ring", () => {
    // Tailwind v4 turns `outline-none` into `--tw-outline-style: none`, and
    // `focus-visible:outline-2` only sets the width, so the ring stops painting.
    const offenders: string[] = [];
    for (const file of sources(root)) {
      for (const value of classStrings(readFileSync(file, "utf8"))) {
        if (value.includes("outline-none") && value.includes("focus-visible:outline")) {
          offenders.push(`${file.replace(root, "src")}: ${value.trim()}`);
        }
      }
    }
    expect(offenders).toEqual([]);
  });
});
