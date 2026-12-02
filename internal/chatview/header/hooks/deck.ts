// The animations above the prompt (band.tsx) while a turn runs. Each draws
// one row of runs; a run's tone picks its look: "light" is the bright head,
// "lit" Claude's colour at full strength, "rest" Claude's colour dimmed.
// jedkx-cli draws the same ones beside "Claude working" (internal/ui/activity.go).

export type Tone = "light" | "lit" | "rest";
export type Run = { text: string; tone: Tone };
export type Kind = "shimmer" | "pulse" | "wave" | "equalizer";

export const KINDS: readonly Kind[] = ["shimmer", "pulse", "wave", "equalizer"];

/** Each animation's step and width in cells. */
export const SPEC: Record<Kind, { stepMs: number; cells: number }> = {
  shimmer: { stepMs: 70, cells: 8 },
  pulse: { stepMs: 65, cells: 9 },
  wave: { stepMs: 70, cells: 12 },
  equalizer: { stepMs: 110, cells: 9 },
};

export const LABEL = "working…";
const SHADES = "▁▂▃▄▅▆▇█";

export const kindOf = (name: string): Kind => (KINDS as readonly string[]).includes(name) ? (name as Kind) : "shimmer";

function push(out: Run[], text: string, tone: Tone) {
  const last = out[out.length - 1];
  if (last && last.tone === tone) last.text += text;
  else out.push({ text, tone });
}

/** "working…" with a light sweeping across it, resting past the end. */
function shimmer(frame: number): Run[] {
  const chars = Array.from(LABEL);
  const head = (frame % (chars.length + 8)) - 1;
  const out: Run[] = [];
  chars.forEach((ch, x) => {
    const d = Math.abs(x - head);
    push(out, ch, d < 1 ? "light" : d < 2.5 ? "lit" : "rest");
  });
  return out;
}

const bar = (h: number) => SHADES[Math.max(0, Math.min(SHADES.length - 1, Math.round(h * (SHADES.length - 1))))] ?? "▁";

/** Codex's nine bars: one hump rolling left to right. */
function pulse(frame: number): Run[] {
  const out: Run[] = [];
  for (let x = 0; x < SPEC.pulse.cells; x++) {
    push(out, bar(Math.max(0, Math.sin(((x * 2 - frame) * Math.PI) / 12))), "lit");
  }
  return out;
}

const LEFT = [0x01, 0x02, 0x04, 0x40];
const RIGHT = [0x08, 0x10, 0x20, 0x80];

/** A thin braille sine rolling left to right, a light running along it. */
function wave(frame: number): Run[] {
  const cells = SPEC.wave.cells;
  const dot = (column: number) => Math.round(((1 - Math.sin(((column - frame) / 16) * 2 * Math.PI)) / 2) * 3);
  const light = ((frame / 2) % (cells + 8)) - 4;
  const out: Run[] = [];
  for (let x = 0; x < cells; x++) {
    const ch = String.fromCharCode(0x2800 + ((LEFT[dot(2 * x)] ?? 0) | (RIGHT[dot(2 * x + 1)] ?? 0)));
    const d = Math.abs(x - light);
    push(out, ch, d < 1.5 ? "light" : d < 4 ? "lit" : "rest");
  }
  return out;
}

/** Nine bars bouncing each at its own pace, like a player's equalizer. */
function equalizer(frame: number): Run[] {
  const out: Run[] = [];
  for (let x = 0; x < SPEC.equalizer.cells; x++) {
    const h = 0.5 + 0.3 * Math.sin(frame * (0.55 + 0.17 * x) + x * 1.7) + 0.2 * Math.sin(frame * (0.9 + 0.11 * x) + x);
    push(out, bar(h), h > 0.7 ? "light" : "lit");
  }
  return out;
}

/** The animation `kind` at step `frame`. */
export function draw(kind: Kind, frame: number): Run[] {
  switch (kind) {
    case "pulse":
      return pulse(frame);
    case "wave":
      return wave(frame);
    case "equalizer":
      return equalizer(frame);
    default:
      return shimmer(frame);
  }
}

/** What stands still under reduced motion or with animation off. */
export function still(kind: Kind): Run[] {
  return kind === "shimmer" ? [{ text: LABEL, tone: "rest" }] : [{ text: "●", tone: "lit" }];
}
