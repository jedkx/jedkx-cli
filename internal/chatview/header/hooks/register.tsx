import type { Register } from "claude-code";
import { SPEC, kindOf } from "./deck";
import data from "./session-data";

const CELLS = SPEC[kindOf(data.animation)].cells;

export const register: Register = (on) => {
  // The band: while a turn runs, the chosen animation above the prompt (band.tsx).
  on("ui.render", { component: "AbovePrompt" }, ($, event, next) => {
    const { isWorking, hasSurvey, maxRows, bodyColumns } = event.props;
    if (event.surface !== "terminal" || !isWorking || hasSurvey || maxRows < 1 || bodyColumns < 16) return next(event);
    const { Box, Client } = $.ui.resolve(event);
    return (
      <Box key="jedkx-band" paddingLeft={1}>
        <Client key="band" module="./band.tsx" props={{}} width={CELLS} height={1} />
      </Box>
    );
  });
};
