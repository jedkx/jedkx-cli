import { expect, mock, test } from "claude-code/testing";

const base = {
  plugin: "jedkx-chat",
  surface: "terminal",
  viewport: { columns: 64, rows: 28, isFullscreen: true },
} as const;

test("copies markdown and the contents of fenced code", async ($, on) => {
  const copied: string[] = [];
  on("ui.copy", async (_$, event) => {
    copied.push(event.text);
    return { value: { isCopied: true } };
  });
  const text = "A reply\n\n````text\n  foo\n```\n\nbar\n````\n\n~~~js\nnext()\n~~~";
  const ui = await $.ui.mount({
    ...base,
    component: "AssistantMessage",
    props: { text, isFirstOfReply: true },
  });
  expect(await ui.find({ type: "Text", text: "Claude" })).toBeUndefined();
  expect(await ui.find({ type: "Button", text: "···" })).toBeDefined();
  expect(await ui.find({ key: "copy-markdown" })).toBeUndefined();
  await ui.press({ key: "message-actions" });
  await ui.press({ key: "copy-markdown" });
  await ui.press({ key: "copy-code" });
  expect(copied).toEqual([text, "  foo\n```\n\nbar\n\nnext()"]);
  await ui.unmount();
});

test("saves and removes a reply from its message actions", async ($, on) => {
  mock.store(on);
  on("session.id", () => ({ value: "bookmark-fixture" }));
  const ui = await $.ui.mount({
    ...base,
    component: "AssistantMessage",
    props: { text: "Keep this reply.", isFirstOfReply: true },
  });
  await ui.press({ key: "message-actions" });
  await ui.press({ key: "save-reply" });
  expect(await ui.find({ type: "Button", text: "Unsave" })).toBeDefined();
  await ui.press({ key: "save-reply" });
  expect(await ui.find({ type: "Button", text: "Save" })).toBeDefined();
  await ui.unmount();
});

test("shows bounded IN and OUT for successful shell results", async ($) => {
  const ui = await $.ui.mount({
    ...base,
    component: "ToolResult",
    props: { tool: "Bash", tool_use_id: "tool-demo", output: { stdout: "2 passed" }, isErrored: false },
  });
  expect(await ui.find({ type: "Text", text: "2 passed" })).toBeUndefined();
  await ui.press({ key: "toggle-result" });
  expect(await ui.find({ type: "Text", text: "IN" })).toBeDefined();
  expect(await ui.find({ type: "Text", text: "2 passed" })).toBeDefined();
  await ui.unmount();
});

test("uses a file step and keeps its output behind the timeline details", async ($) => {
  const tool_use_id = "demo-write";
  const tool = "Write";
  const step = await $.ui.mount({
    ...base,
    component: "ToolUse",
    props: { tool_use_id, tool, input: { file_path: "src/check.txt", content: "pass\n" },
      isRunning: false, isErrored: false, isInterrupted: false },
  });
  expect(await step.find({ type: "Text", text: "check.txt" })).toBeDefined();
  await step.unmount();
  const result = await $.ui.mount({
    ...base,
    component: "ToolResult",
    props: { tool_use_id, tool, output: {}, isErrored: false },
  });
  await result.press({ key: "toggle-result" });
  expect(await result.find({ type: "Text", text: "src/check.txt" })).toBeDefined();
  expect(await result.find({ type: "Text", text: "pass" })).toBeDefined();
  await result.unmount();
});

test("copies only the selected, finished code block", async ($, on) => {
  const copied: string[] = [];
  on("ui.copy", async (_$, event) => {
    copied.push(event.text);
    return { value: { isCopied: true } };
  });
  const source = "public bool Check() {\n  return ReportDataSourceComparer.HasAnyQuery(42);\n}";
  const ui = await $.ui.mount({
    ...base,
    component: "CodeBlock",
    props: { source, language: "csharp", isClosed: true },
  });
  expect(await ui.find({ type: "Text", text: "csharp" })).toBeDefined();
  const identifier = await ui.find({ type: "Text", text: /^ReportDataSourceComparer\.HasAnyQuery$/ });
  expect(identifier?.props.color).toBe("permission");
  await ui.press({ key: "copy-block" });
  expect(copied).toEqual([source]);
  await ui.unmount();
});

test("colors inline code without introducing a code block action", async ($) => {
  const name = "ReportDataSourceComparer.HasAnyQuery";
  const ui = await $.ui.mount({
    ...base,
    component: "CodeBlock",
    props: { source: "Checked `" + name + "` successfully.", language: "jedkx-inline", isClosed: true },
  });
  const identifier = await ui.find({ type: "Text", text: /^ReportDataSourceComparer\.HasAnyQuery$/ });
  expect(identifier?.props.color).toBe("permission");
  expect(await ui.find({ key: "copy-block" })).toBeUndefined();
  await ui.unmount();
});

test("skips native summaries and preserves the classic renderer", async ($) => {
  const props = { text: "A reply", isFirstOfReply: true } as const;
  for (const viewport of [base.viewport, { ...base.viewport, isFullscreen: false }]) {
    const ui = await $.ui.mount({
      ...base,
      viewport,
      component: "AssistantMessage",
      props: viewport.isFullscreen ? { ...props, isSummary: true } : props,
    });
    expect(await ui.find({ key: "copy-markdown" })).toBeUndefined();
    await ui.unmount();
  }
});

test("draws a simple table beside native Markdown and copies the original reply", async ($, on) => {
  const copied: string[] = [];
  on("ui.copy", async (_$, event) => {
    copied.push(event.text);
    return { value: { isCopied: true } };
  });
  const table = "| Durum | Sonuç |\n| --- | ---: |\n| Sağlıklı | 200 |";
  const text = "### Health\n\n" + table + "\n\n~~~js\ncheck()\n~~~";
  const ui = await $.ui.mount({ ...base, component: "AssistantMessage", props: { text, isFirstOfReply: true } });
  await ui.press({ key: "message-actions" });
  await ui.press({ key: "copy-markdown" });
  expect(copied).toEqual([text]);
  await ui.unmount();

  const block = await $.ui.mount({
    ...base, component: "CodeBlock", props: { language: "jedkx-table", source: table, isClosed: true },
  });
  expect(await block.find({ key: "rich-table" })).toBeDefined();
  await block.press({ key: "copy-block" });
  expect(copied).toEqual([text, table]);
  await block.unmount();
});

test("draws supported Mermaid and preserves unsupported and unfinished blocks", async ($) => {
  const flow = "flowchart LR\nA[Probe] --> B[API]\nB --> C[Report]";
  const chart = 'xychart-beta\ntitle "Smoke check"\nx-axis [Healthy, Down]\ny-axis "ms" 0 --> 20\nbar [12, 0]';
  for (const [source, isClosed, columns, key] of [
    [flow, true, 64, "rich-flow"],
    [chart, true, 64, "rich-chart"],
    [flow + "\nB --> D[Other]", true, 64, "jedkx-code"],
    [flow, false, 64, "rich-flow"],
    [chart, true, 30, "rich-chart"],
  ] as const) {
    const ui = await $.ui.mount({ ...base, viewport: { ...base.viewport, columns },
      component: "CodeBlock", props: { language: "mermaid", source, isClosed } });
    if (isClosed && columns >= 64) expect(await ui.find({ key })).toBeDefined();
    else expect(await ui.find({ key })).toBeUndefined();
    await ui.unmount();
  }
});

test("expands completed tool groups and leaves live groups alone", async ($) => {
  const props = {
    calls: [{ tool: "Read", input: {}, isRunning: false, isErrored: false, isInterrupted: false }],
    isCallsOnly: true,
    isExpanded: false,
    isActive: false,
  } as const;
  const ui = await $.ui.mount({ ...base, component: "ToolGroup", props });
  expect(await ui.find({ type: "Button", text: "▸ 1 tool call · Read" })).toBeDefined();
  await ui.press({ key: "toggle-details" });
  expect(await ui.find({ type: "Button", text: "▾ 1 tool call · Read" })).toBeDefined();
  await ui.press({ key: "toggle-details" });
  expect(await ui.find({ type: "Button", text: "▸ 1 tool call · Read" })).toBeDefined();
  await ui.unmount();

  const live = await $.ui.mount({
    ...base,
    component: "ToolGroup",
    props: { ...props, isActive: true },
  });
  expect(await live.find({ key: "toggle-details" })).toBeUndefined();
  await live.unmount();

  const failed = await $.ui.mount({
    ...base, component: "ToolGroup",
    props: { ...props, calls: [{ ...props.calls[0], isErrored: true }] },
  });
  expect(await failed.find({ type: "Text", text: "!" })).toBeDefined();
  await failed.unmount();
});
