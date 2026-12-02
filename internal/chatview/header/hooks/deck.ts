// The band above the prompt (band.tsx): a short word in Claude's own colour
// with a light sweeping across it left to right, the way Claude's own
// "Thinking…" glimmers, while a turn runs.

export const STEP_MS = 70;
export const LABEL = "working…";
/** Steps the light rests past the end before it starts over. */
const REST = 8;

export type Run = { text: string; tone: "light" | "near" | "rest" };

/** `text` at step `frame`, merged into runs of one tone. */
export function shimmer(text: string, frame: number): Run[] {
  const chars = Array.from(text);
  const head = (frame % (chars.length + REST)) - 1;
  const out: Run[] = [];
  chars.forEach((ch, x) => {
    const d = Math.abs(x - head);
    const tone = d < 1 ? "light" : d < 2.5 ? "near" : "rest";
    const last = out[out.length - 1];
    if (last && last.tone === tone) last.text += ch;
    else out.push({ text: ch, tone });
  });
  return out;
}
