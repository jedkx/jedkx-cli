import type { Elements, Register, RenderInput, RenderNode, UiPressArgument } from "claude-code";
import { richBlock, richMarkdown } from "./rich";
import { inlineCodeParts, themedCode, themedInlineCode } from "./code";

const inFullscreen = (event: RenderInput) =>
  event.surface === "terminal" && event.viewport?.isFullscreen === true;

const readingWidth = (event: RenderInput) => Math.min(88, (event.viewport?.columns ?? 0) - 9);
const visualWidth = (event: RenderInput) =>
  readingWidth(event) - (readingWidth(event) >= 54 ? 14 : 0);

type TerminalElements = Elements["terminal"];

function timeline(
  { Box, Client, Text }: Pick<TerminalElements, "Box" | "Client" | "Text">,
  key: string, marker: string, color: string, content: RenderNode,
) {
  return (
    <Box key={key} flexDirection="row" paddingLeft={1} paddingRight={1} columnGap={1}>
      <Box width={1} flexShrink={0}>
        <Text color={color}>{marker}</Text>
        <Box position="absolute" top={1} bottom={0} left={0} width={1} overflow="hidden">
          <Client key="rail" module="./rail.tsx" width={1} height="100%" props={{}} />
        </Box>
      </Box>
      <Box flexDirection="column" flexGrow={1} flexShrink={1}>{content}</Box>
    </Box>
  );
}

function previewPanel(
  { Box, Text }: Pick<TerminalElements, "Box" | "Text">,
  input: string, output: RenderNode, label?: string,
) {
  return (
    <Box flexDirection="column" paddingX={1} backgroundColor="bashMessageBackgroundColor">
      {label ? <Text bold>{label}</Text> : null}
      <Box flexDirection="row" columnGap={2}>
        <Box width={3} flexShrink={0}><Text color="inactive">IN</Text></Box>
        <Box flexDirection="column" flexShrink={1}><Text>{input}</Text></Box>
      </Box>
      <Box flexDirection="row" columnGap={2}>
        <Box width={3} flexShrink={0}><Text color="inactive">OUT</Text></Box>
        <Box flexDirection="column" flexShrink={1}>{output}</Box>
      </Box>
    </Box>
  );
}

const shellTools = ["Bash", "PowerShell"];
const fileTools = ["Write", "Edit", "MultiEdit"];

type SavedReply = { text: string };

function savedReplies(value: unknown): SavedReply[] {
  return Array.isArray(value) ? value.filter((item): item is SavedReply =>
    item && typeof item === "object" && typeof item.text === "string") : [];
}

function field(value: unknown, key: string): string {
  if (value && typeof value === "object" && key in value) {
    const part = (value as Record<string, unknown>)[key];
    if (typeof part === "string") return part;
  }
  return "";
}

function preview(value: unknown): string {
  const text = typeof value === "string" ? value
    : value == null ? "" : JSON.stringify(value, null, 2) ?? "";
  const clean = text.replaceAll("\r\n", "\n").replace(/[\x00-\x08\x0b-\x1f\x7f]/g, "").trimEnd();
  if (!clean) return "—";
  const lines = clean.split("\n", 6);
  const shown = lines.slice(0, 5).join("\n").slice(0, 500);
  return shown.length < clean.length ? shown + "\n…" : shown;
}

function inputPreview(tool: string, input: unknown) {
  const label = field(input, "description") || field(input, "file_path") || field(input, "pattern");
  if (tool === "Write") {
    const path = label.length > 56 ? "…/" + label.split(/[\\/]/).slice(-2).join("/") : label;
    const content = field(input, "content");
    return { label: tool, input: preview(path), fileOutput: content ? preview(content) : undefined };
  }
  if (tool === "Edit") {
    const replacement = field(input, "new_string");
    return { label: tool, input: preview(field(input, "old_string") || label),
      fileOutput: replacement ? preview(replacement) : undefined };
  }
  return { label: label ? preview(`${tool} · ${label}`) : tool,
    input: preview(field(input, "command") || input), fileOutput: undefined };
}

function details(input: ReturnType<typeof inputPreview>, output: unknown) {
  const stdout = field(output, "stdout");
  const stderr = field(output, "stderr");
  const result = preview(stdout || stderr || output);
  return { ...input,
    output: input.fileOutput ?? (stdout.trim() && stderr.trim() ? result + "\nStderr available in Full output" : result) };
}

// Extract top-level fenced code. Keep the code itself intact, even when it
// contains shorter fence markers or blank lines.
function fencedCode(markdown: string): string {
  const blocks: string[] = [];
  let marker = "";
  let indent = 0;
  let lines: string[] = [];
  for (const line of markdown.replaceAll("\r\n", "\n").split("\n")) {
    if (!marker) {
      const opening = /^( {0,3})(`{3,}(?!`)[^`]*$|~{3,}.*$)/.exec(line);
      if (!opening) continue;
      marker = /^(`+|~+)/.exec(opening[2]!)![0];
      indent = opening[1]!.length;
      lines = [];
    } else if (line.trimStart().startsWith(marker) &&
      new RegExp(`^ {0,3}${marker[0]}{${marker.length},}[ \\t]*$`).test(line)) {
      blocks.push(lines.join("\n"));
      marker = "";
    } else {
      const padding = /^ */.exec(line)![0].length;
      lines.push(line.slice(Math.min(padding, indent)));
    }
  }
  return blocks.join("\n\n");
}

export const register: Register = (on) => {
  const opened = new Set<string>();
  const full = new Set<string>();
  const replyActions = new Set<string>();
  const toolInputs = new Map<string, ReturnType<typeof inputPreview>>();
  let savedKey = "";
  let saved: SavedReply[] = [];
  let selected = 0;
  let replyFrame = false;
  let figureColors = { chart: "claude", flowchart: "claude" };

  on("session.start", async ($, event, next) => {
    opened.clear();
    full.clear();
    replyActions.clear();
    toolInputs.clear();
    savedKey = "";
    saved = [];
    selected = 0;
    const [frame, chart, flowchart] = await Promise.all([
      $.env.get("JEDKX_CLAUDE_REPLY_FRAME").catch(() => undefined),
      $.env.get("JEDKX_CLAUDE_CHART_ACCENT").catch(() => undefined),
      $.env.get("JEDKX_CLAUDE_FLOWCHART_ACCENT").catch(() => undefined),
    ]);
    replyFrame = frame === "1";
    const isColor = (value: string | undefined): value is string => /^#[0-9a-f]{6}$/i.test(value ?? "");
    figureColors = {
      chart: isColor(chart) ? chart : "claude",
      flowchart: isColor(flowchart) ? flowchart : "claude",
    };
    try {
      savedKey = "replies:" + await $.session.id();
      saved = savedReplies(await $.store.get(savedKey));
    } catch {
      // Rendering remains available when the local bookmark store is unavailable.
    }
    return next(event);
  });

  on("ui.render", { component: "AbovePrompt" }, async ($, event, next) => {
    if (event.surface !== "terminal" || !inFullscreen(event) || event.props.hasSurvey || event.props.isWorking) {
      return next(event);
    }
    const { Box, Button } = $.ui.resolve(event);
    const run = (command: string) => async () => {
      try {
        await $.command.run({ command });
      } catch {
        $.ui.toast(`Open this with /${command}`);
      }
    };
    return (
      <Box key="jedkx-controls" flexDirection="row" flexWrap="wrap" columnGap={2} paddingLeft={1}>
        <Button key="focus" label="Focus" plain dimColor onPress={run("focus")} />
        <Button key="saved" label={saved.length ? `Saved ${saved.length}` : "Saved"} plain dimColor
                onPress={() => $.ui.open({ id: "jedkx-saved", title: "Saved replies", focus: true, closeOnEscape: true })} />
        <Button key="diff" label="Diff" plain dimColor onPress={async () => {
          // The terminal stamps the real viewport on a typed /diff command.
          const draft = await $.prompt.read();
          if (draft.text) {
            $.ui.toast("Finish your draft, then use /diff");
            return;
          }
          const result = await $.prompt.fill({ text: "/diff" });
          $.ui.toast(result.isFilled ? "Press Enter to open the diff" : "Open the diff with /diff");
        }} />
        <Button key="rewind" label="Rewind" plain dimColor onPress={run("rewind")} />
      </Box>
    );
  });

  on("ui.render", { component: "Pane" }, async ($, event, next) => {
    if (event.surface !== "terminal" || event.requestId !== "jedkx-saved") return next(event);
    const { Box, Button, Markdown, Text } = $.ui.resolve(event);
    const reply = saved[selected];
    if (!reply) return <Text dimColor>Use Save on a Claude reply to keep it here.</Text>;
    return (
      <Box flexDirection="column" rowGap={1}>
        <Box flexDirection="row" flexWrap="wrap" columnGap={2}>
          {selected > 0 ? <Button key="previous" label="‹ Previous" plain onPress={() => {
            selected--;
            $.ui.invalidate("ui.render");
          }} /> : null}
          {selected + 1 < saved.length ? <Button key="next" label="Next ›" plain onPress={() => {
            selected++;
            $.ui.invalidate("ui.render");
          }} /> : null}
          <Text dimColor>{`${selected + 1} of ${saved.length}`}</Text>
          <Button key="copy-saved" label="Copy" plain onPress={async (press: UiPressArgument) => {
            const result = await $.ui.copy({ text: reply.text, surface: press.surface });
            $.ui.toast(result.isCopied ? "Markdown copied" : "Clipboard unavailable");
          }} />
        </Box>
        <Markdown text={reply.text} />
      </Box>
    );
  });

  on("ui.render", { component: "AssistantMessage" }, async ($, event, next) => {
    const { text, isSummary } = event.props;
    if (event.surface !== "terminal" || !inFullscreen(event) || isSummary || !text.trim()) {
      return next(event);
    }
    const elements = $.ui.resolve(event);
    const { Box, Button } = elements;
    const code = fencedCode(text);
    const isSaved = saved.some((reply) => reply.text === text);
    const actionsOpen = replyActions.has(event.requestId);
    const copy = (value: string, label: string) => async (press: UiPressArgument) => {
      const result = await $.ui.copy({ text: value, surface: press.surface });
      $.ui.toast(result.isCopied ? `${label} copied` : "Clipboard unavailable");
    };
    return (
      <Box key="jedkx-document" flexDirection="column" borderStyle={replyFrame ? "round" : undefined}
           borderColor={replyFrame ? "bashBorder" : undefined}
           backgroundColor={replyFrame ? "memoryBackgroundColor" : undefined} paddingX={replyFrame ? 1 : undefined}>
        {await next({ ...event, props: { ...event.props, text: richMarkdown(text, visualWidth(event)) } })}
        <Box key="jedkx-reply-actions" flexDirection="row" flexWrap="wrap" justifyContent="flex-end"
             paddingRight={1} columnGap={2}>
            <Button key="message-actions" label={actionsOpen ? "Close" : "···"} plain dimColor
                    hover={{ color: "claude", dimColor: false }} onPress={() => {
                      if (actionsOpen) replyActions.delete(event.requestId);
                      else replyActions.add(event.requestId);
                      $.ui.invalidate("ui.render");
                    }} />
            {actionsOpen ? <>
            <Button key="copy-markdown" label="Copy" plain dimColor
                    hover={{ color: "claude", dimColor: false }} onPress={copy(text, "Markdown")} />
            {code ? <Button key="copy-code" label="Code" plain dimColor
                            hover={{ color: "claude", dimColor: false }} onPress={copy(code, "Code")} /> : ""}
            <Button key="save-reply" label={isSaved ? "Unsave" : "Save"} plain dimColor
                    hover={{ color: "claude", dimColor: false }} onPress={async () => {
                      if (text.length > 60000 && !isSaved) {
                        $.ui.toast("This reply is too large to bookmark");
                        return;
                      }
                      try {
                        const key = savedKey || "replies:" + await $.session.id();
                        const current = await $.store.get(key, { isVersioned: true });
                        const replies = savedReplies(current.value);
                        const others = replies.filter((reply) => reply.text !== text);
                        const changed = isSaved ? others : [{ text }, ...others].slice(0, 20);
                        const result = await $.store.set(key, changed, { ifVersion: current.version });
                        saved = result.isSet ? changed : savedReplies(await $.store.get(key));
                        selected = 0;
                        $.ui.invalidate("ui.render");
                        if (!result.isSet) $.ui.toast("Saved replies changed elsewhere. Try again.");
                      } catch {
                        $.ui.toast("Could not update saved replies");
                      }
                    }} />
            </> : null}
        </Box>
      </Box>
    );
  });

  on("ui.render", { component: "ToolUse" }, async ($, event, next) => {
    if (event.surface !== "terminal" || !inFullscreen(event) || event.props.isExpanded) return next(event);
    const { tool, tool_use_id, input, isRunning, isErrored, isInterrupted } = event.props;
    if (shellTools.includes(tool) || fileTools.includes(tool)) {
      toolInputs.delete(tool_use_id);
      toolInputs.set(tool_use_id, inputPreview(tool, input));
      if (toolInputs.size > 256) {
        const oldest = toolInputs.keys().next().value;
        if (oldest !== undefined) toolInputs.delete(oldest);
      }
    }
    if (!fileTools.includes(tool)) return next(event);
    const elements = $.ui.resolve(event);
    const { Text } = elements;
    const path = field(input, "file_path");
    if (!path || isRunning || isErrored || isInterrupted) {
      return timeline(elements, "jedkx-file-native", "○", isErrored || isInterrupted ? "error" : "inactive", await next(event));
    }
    const name = path.split(/[\\/]/).at(-1) || path;
    const content = tool === "Write" ? field(input, "content") : "";
    const lines = content ? content.replace(/\r?\n$/, "").split("\n").length : 0;
    return timeline(elements, "jedkx-file-step", "●", "success",
      <Text wrap="truncate-end"><Text bold>{tool}</Text> <Text color="inactive">{name}</Text>
        {lines > 0 ? <Text dimColor>{` · ${lines} ${lines === 1 ? "line" : "lines"}`}</Text> : null}
      </Text>
    );
  });

  on("ui.render", { component: "ToolResult" }, async ($, event, next) => {
    const { output, tool, tool_use_id, isErrored, isExpanded } = event.props;
    if (event.surface !== "terminal" || !inFullscreen(event) || isErrored || isExpanded ||
        !(shellTools.includes(tool) || fileTools.includes(tool))) return next(event);
    const elements = $.ui.resolve(event);
    const { Box, Button, Text } = elements;
    const key = `result:${event.requestId}`;
    const expanded = opened.has(key);
    const showFull = full.has(key);
    const item = details(toolInputs.get(tool_use_id) ?? inputPreview(tool, undefined), output);
    const title = fileTools.includes(tool) ? "File details" : "Command result";
    return timeline(elements, "jedkx-command", "│", "inactive",
      <Box flexDirection="column">
        <Box flexDirection="row" flexWrap="wrap" columnGap={2}>
          <Button key="toggle-result" label={`${expanded ? "▾" : "▸"} ${title}`} plain dimColor
                  onPress={() => {
                    if (expanded) opened.delete(key);
                    else opened.add(key);
                    $.ui.invalidate("ui.render");
                  }} />
          {expanded ? <Button key="full-result" label={showFull ? "Preview" : "Full output"} plain
                             onPress={() => {
                               if (showFull) full.delete(key);
                               else full.add(key);
                               $.ui.invalidate("ui.render");
                             }} /> : null}
        </Box>
        {expanded ? previewPanel(elements, item.input, showFull ? await next(event) : <Text>{item.output}</Text>) : null}
      </Box>
    );
  });

  on("ui.render", { component: "Spinner" }, async ($, event, next) => {
    if (event.surface !== "terminal" || !inFullscreen(event)) return next(event);
    const elements = $.ui.resolve(event);
    const props = event.props.mode === "thinking" && !event.props.message
      ? { ...event.props, word: "Thinking" } : event.props;
    return timeline(elements, "jedkx-working", "◌", "warning", await next({ ...event, props }));
  });

  on("ui.render", { component: "CodeBlock" }, async ($, event, next) => {
    const { isClosed, language, source } = event.props;
    if (event.surface !== "terminal" || !inFullscreen(event) || !isClosed || !source.trim()) {
      return next(event);
    }
    const elements = $.ui.resolve(event);
    const { Box, Button, Text } = elements;
    if (language === "jedkx-inline") {
      const parts = inlineCodeParts(source.trimEnd());
      return parts ? themedInlineCode(elements, parts) : <elements.Markdown text={source} />;
    }
    const visual = richBlock(elements, language, source, visualWidth(event), figureColors);
    if (language === "jedkx-table" && !visual) {
      return <elements.Markdown text={source} />;
    }
    const copy = <Button key="copy-block" label={visual ? "Copy source" : "Copy block"} plain dimColor
        hover={{ color: "claude", dimColor: false }} onPress={async (press: UiPressArgument) => {
          const result = await $.ui.copy({ text: source, surface: press.surface });
          $.ui.toast(result.isCopied ? (visual ? "Source copied" : "Code block copied") : "Clipboard unavailable");
        }} />;
    if (visual) {
      const inlineCopy = readingWidth(event) >= 54;
      return (
        <Box key="jedkx-figure" flexDirection="column">
          {visual}
          <Box flexDirection="row" justifyContent="flex-end" position={inlineCopy ? "absolute" : undefined}
               top={inlineCopy ? 0 : undefined} right={inlineCopy ? 0 : undefined}
               display={inlineCopy ? "none" : undefined} hover={inlineCopy ? { display: "flex" } : undefined}>
            {copy}
          </Box>
        </Box>
      );
    }
    return (
      <Box key="jedkx-code" flexDirection="column" paddingX={1} backgroundColor="bashMessageBackgroundColor">
        <Box flexDirection="row" justifyContent="space-between" flexWrap="wrap" columnGap={1}>
          <Text color="inactive">{language || "plain text"}</Text>
          {copy}
        </Box>
        {themedCode(elements, source, language)}
      </Box>
    );
  });

  on("ui.render", { component: "ToolGroup" }, async ($, event, next) => {
    const { calls, isActive, isExpanded, isCallsOnly } = event.props;
    if (event.surface !== "terminal" || !inFullscreen(event) ||
        isActive || isExpanded || !isCallsOnly || calls.length === 0) {
      return next(event);
    }
    const elements = $.ui.resolve(event);
    const { Box, Button, Text } = elements;
    const key = `group:${event.requestId}`;
    const expanded = opened.has(key);
    const showFull = full.has(key);
    const count = calls.length === 1 ? "1 tool call" : `${calls.length} tool calls`;
    const names = [...new Set(calls.map(({ tool }) => tool))];
    const summary = (event.viewport?.columns ?? 0) >= 60 && names.length === 1 &&
      /^[a-zA-Z][a-zA-Z0-9_-]{0,17}$/.test(names[0] ?? "") ? ` · ${names[0]}` : "";
    const call = calls.length === 1 ? calls[0] : undefined;
    const description = field(call?.input, "description").replace(/[\x00-\x1f\x7f]+/g, " ").trim();
    const concise = Array.from(description);
    const label = call && description && summary
      ? `${call.tool} · ${concise.slice(0, 34).join("")}${concise.length > 34 ? "…" : ""}`
      : count + summary;
    const failed = calls.some((entry) => entry.isErrored || entry.isInterrupted);
    return timeline(elements, "jedkx-tools", failed ? "!" : "●", failed ? "error" : "success",
      <Box flexDirection="column">
        <Box key="jedkx-tool-actions" flexDirection="row" flexWrap="wrap" columnGap={2}>
          <Button key="toggle-details" label={`${expanded ? "▾" : "▸"} ${label}`} plain dimColor
                  hover={{ color: "claude", dimColor: false }}
                  onPress={() => {
                    if (expanded) opened.delete(key);
                    else opened.add(key);
                    $.ui.invalidate("ui.render");
                  }} />
          {expanded ? <Button key="full-details" label={showFull ? "Preview" : "Full output"} plain
                             onPress={() => {
                               if (showFull) full.delete(key);
                               else full.add(key);
                               $.ui.invalidate("ui.render");
                             }} /> : null}
        </Box>
        {expanded && (showFull || calls.length > 8) ?
          await next({ ...event, props: { ...event.props, isExpanded: true } }) : null}
        {expanded && !showFull && calls.length <= 8 ? calls.map((entry, index) => {
            const item = details(inputPreview(entry.tool, entry.input), entry.output);
          return <Box key={entry.tool_use_id ?? `call-${index}`} flexDirection="column">
            {previewPanel(elements, item.input, <Text>{item.output}</Text>,
              call && description && summary ? undefined : item.label)}
          </Box>;
        }) : null}
      </Box>
    );
  });
};
