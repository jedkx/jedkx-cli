import { expect, test } from "claude-code/testing";
import { KINDS, LABEL, SPEC, draw, kindOf } from "../hooks/deck";

const above = (isWorking: boolean) => ({
  plugin: "jedkx-deck",
  surface: "terminal",
  component: "AbovePrompt",
  props: { hasSurvey: false, isCollapsed: false, isWorking, maxRows: 4, bodyColumns: 60 } as never,
  viewport: { columns: 64, rows: 30, isFullscreen: false },
} as const);

test("the band says working while a turn runs", async ($) => {
  const ui = await $.ui.mount(above(true));
  await ui.resize({ columns: 8, rows: 1, in: "band" });
  expect((await ui.find({ in: "band" }))?.text).toBe("working…");
  await ui.advance(600);
  expect((await ui.find({ in: "band" }))?.text).toBe("working…");
  await ui.unmount();
});

test("the light sweeps left to right and rests past the end", () => {
  const lit = (frame: number) => {
    let x = 0;
    for (const r of draw("shimmer", frame)) {
      if (r.tone === "light") return x;
      x += Array.from(r.text).length;
    }
    return -1;
  };
  expect(lit(1)).toBe(0);
  expect(lit(4)).toBe(3);
  expect(lit(LABEL.length + 4)).toBe(-1);
  expect(draw("shimmer", 3).map((r) => r.text).join("")).toBe(LABEL);
});

test("every animation fills its width and moves", () => {
  for (const kind of KINDS) {
    const text = (f: number) => draw(kind, f).map((r) => r.text).join("");
    expect(Array.from(text(5)).length).toBe(SPEC[kind].cells);
    if (kind !== "shimmer") expect(text(5)).not.toBe(text(9));
  }
  expect(kindOf("nope")).toBe("shimmer");
});

test("no band while idle", async ($) => {
  const ui = await $.ui.mount(above(false));
  expect(JSON.stringify(await ui.drawn())).not.toContain("band.tsx");
  await ui.unmount();
});
