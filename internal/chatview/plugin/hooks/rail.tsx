import type { ClientModule } from "claude-code";

const rail: ClientModule<Record<string, never>, number> = (_props, surface) => {
  const { Text } = surface.elements;
  const rows = Math.min(120, Math.max(0, surface.rows));
  if (surface.state !== rows) surface.setState(rows);
  return <Text color="promptBorder">{rows ? `│${"\n│".repeat(rows - 1)}` : ""}</Text>;
};

export default rail;
