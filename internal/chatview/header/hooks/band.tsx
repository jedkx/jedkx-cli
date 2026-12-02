import type { ClientModule, ClientSurface } from "claude-code";
import type { Run } from "./deck";
import { SPEC, draw, kindOf, still } from "./deck";
import data from "./session-data";

// The band above the prompt while a turn runs: the animation chosen in
// jedkx-cli's settings. It moves only while the window has the focus and the
// viewer has not asked for less motion; then it stands still.

const kind = kindOf(data.animation);

const band: ClientModule<Record<string, never>, number> = (_props, surface: ClientSurface<number>) => {
  const { Text } = surface.elements;
  let runs: Run[];
  if (!data.motion || surface.isMotionReduced) {
    runs = still(kind);
  } else {
    if (surface.state === undefined) {
      surface.setState(0);
      surface.every(SPEC[kind].stepMs, () => {
        if (surface.isWindowFocused && !surface.isMotionReduced) surface.setState((surface.state ?? 0) + 1);
      });
    }
    runs = draw(kind, surface.state ?? 0);
  }
  return (
    <Text wrap="truncate-end">
      {runs.map((r, i) => (
        <Text key={String(i)} color={r.tone === "light" ? "text" : "claude"} bold={r.tone === "light"} dimColor={r.tone === "rest"}>
          {r.text}
        </Text>
      ))}
    </Text>
  );
};

export default band;
