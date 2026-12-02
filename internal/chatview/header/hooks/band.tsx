import type { ClientModule, ClientSurface } from "claude-code";
import { LABEL, STEP_MS, shimmer } from "./deck";
import data from "./session-data";

// The band above the prompt while a turn runs: "working…" with a light
// sweeping across it. It moves only while the window has the focus and the
// viewer has not asked for less motion; then the word rests, dim.

const band: ClientModule<Record<string, never>, number> = (_props, surface: ClientSurface<number>) => {
  const { Text } = surface.elements;
  if (!data.motion || surface.isMotionReduced) return <Text color="claude" dimColor>{LABEL}</Text>;
  if (surface.state === undefined) {
    surface.setState(0);
    surface.every(STEP_MS, () => {
      if (surface.isWindowFocused && !surface.isMotionReduced) surface.setState((surface.state ?? 0) + 1);
    });
  }
  return (
    <Text wrap="truncate-end">
      {shimmer(LABEL, surface.state ?? 0).map((r, i) => (
        <Text key={String(i)} color={r.tone === "light" ? "text" : "claude"} bold={r.tone === "light"} dimColor={r.tone === "rest"}>
          {r.text}
        </Text>
      ))}
    </Text>
  );
};

export default band;
