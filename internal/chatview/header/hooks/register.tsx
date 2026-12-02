import type { Register } from "claude-code";
import { LABEL } from "./deck";

const LABEL_CELLS = Array.from(LABEL).length;

export const register: Register = (on) => {
  // The band: while a turn runs, "working…" with a light sweeping across it, above the prompt (band.tsx).
  on("ui.render", { component: "AbovePrompt" }, ($, event, next) => {
    const { isWorking, hasSurvey, maxRows, bodyColumns } = event.props;
    if (event.surface !== "terminal" || !isWorking || hasSurvey || maxRows < 1 || bodyColumns < 16) return next(event);
    const { Box, Client } = $.ui.resolve(event);
    return (
      <Box key="jedkx-band" paddingLeft={1}>
        <Client key="band" module="./band.tsx" props={{}} width={LABEL_CELLS} height={1} />
      </Box>
    );
  });
};
