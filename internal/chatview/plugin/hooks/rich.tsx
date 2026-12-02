import type { Elements } from "claude-code";
import { inlineCodeParts } from "./code";

type TerminalElements = Elements["terminal"];

// Restrict custom layouts to labels with known single-cell character widths.
const labelPattern = /^[\u0020-\u007e\u00c0-\u024f]+$/u;
const plainLabel = (value: string) => value.length <= 64 && labelPattern.test(value);

function splitRow(line: string) {
  const trimmed = /^ {0,3}(\|.*\|)[ \t]*$/.exec(line);
  return trimmed?.[1]?.slice(1, -1).split("|").map((cell) => cell.trim());
}

function readTable(source: string, width: number) {
  const lines = source.trimEnd().split("\n");
  if (lines.length < 3 || lines.length > 22) return;
  const headers = splitRow(lines[0] ?? "");
  const alignment = splitRow(lines[1] ?? "");
  if (!headers || !alignment || headers.length < 2 || headers.length > 6 ||
      alignment.length !== headers.length || !alignment.every((cell) => /^:?-{3,}:?$/.test(cell))) return;

  const rows: string[][] = [headers];
  for (const line of lines.slice(2)) {
    const row = splitRow(line);
    if (!row || row.length !== headers.length) return;
    rows.push(row);
  }
  // Markdown links, escapes, emphasis and HTML retain their native rendering.
  if (rows.some((row) => row.some((cell) => cell && (!plainLabel(cell) || /[\\`*_\[\]~<>]/.test(cell))))) return;
  const widths = headers.map((_, index) => Math.max(3, ...rows.map((row) => (row[index] ?? "").length)));
  if (widths.reduce((sum, size) => sum + size + 3, -3) > width) return;
  return { rows, alignment, widths };
}

// Synthetic fences go only to the renderer. Stored messages and copy use the original.
export function richMarkdown(text: string, width: number) {
  if (text.length > 60000 || (!text.includes("|") && !text.includes("`"))) return text;
  const lines = text.split(/\r?\n/);
  const output: string[] = [];
  let changed = false;
  let fence = "";
  for (let index = 0; index < lines.length; index++) {
    const line = lines[index] ?? "";
    const marker = /^ {0,3}(`{3,}|~{3,})(.*)$/.exec(line);
    const token = marker?.[1];
    if (fence) {
      if (token && token[0] === fence[0] && token.length >= fence.length && !marker?.[2]?.trim()) fence = "";
    } else if (token) {
      fence = token;
    } else if (width >= 24 && (index === 0 || !lines[index - 1]?.trim()) && /^\|.*\|[ \t]*$/.test(line)) {
      let end = index + 1;
      while (end < lines.length && /^\|.*\|[ \t]*$/.test(lines[end] ?? "")) end++;
      const source = lines.slice(index, end).join("\n");
      if ((end === lines.length || !lines[end]?.trim()) && readTable(source, width)) {
        output.push("```jedkx-table", source, "```");
        changed = true;
      } else {
        for (let row = index; row < end; row++) output.push(lines[row] ?? "");
      }
      index = end - 1;
      continue;
    } else if (line.trim() && (index === 0 || !lines[index - 1]?.trim())) {
      let end = index + 1;
      while (end < lines.length && lines[end]?.trim()) end++;
      const paragraph = lines.slice(index, end);
      const source = paragraph.join("\n");
      if (source.includes("`") &&
          paragraph.every((row) => !/^(?:\s|[#>]|[-+|](?:\s|$)|\d{1,9}[.)]\s|={2,}|-{2,})| {2,}$/.test(row)) &&
          inlineCodeParts(source)) {
        output.push("~~~jedkx-inline", source, "~~~");
        changed = true;
        index = end - 1;
        continue;
      }
    }
    output.push(line);
  }
  return changed ? output.join("\n") : text;
}

function drawTable({ Box, Text }: TerminalElements, table: NonNullable<ReturnType<typeof readTable>>) {
  const { rows, alignment, widths } = table;
  const rule = widths.map((width) => "─".repeat(width)).join("───");
  return (
    <Box key="rich-table" flexDirection="column">
      {rows.map((row, index) => (
        <Box key={String(index)} flexDirection="column">
          {index === 1 ? <Text color="inactive">{rule}</Text> : null}
          <Box flexDirection="row" columnGap={3}>
            {row.map((cell, column) => {
              const width = widths[column] ?? 0;
              const align = alignment[column] ?? "";
              const left = align.endsWith(":")
                ? Math.floor((width - cell.length) / (align.startsWith(":") ? 2 : 1)) : 0;
              const padded = (" ".repeat(left) + cell).padEnd(width);
              return <Box key={String(column)} width={width} flexShrink={0}>
                <Text bold={index === 0} color={index === 0 ? "claude" : undefined}>{padded}</Text>
              </Box>;
            })}
          </Box>
        </Box>
      ))}
    </Box>
  );
}

function readFlow(source: string) {
  const [header, ...lines] = source.trim().split(/\r?\n/);
  if (lines.length < 1 || lines.length > 6 || !/^(?:flowchart|graph)\s+(?:LR|TD|TB)$/.test(header ?? "")) return;
  const nodes = new Map<string, string>();
  const edges = lines.map((line) => {
    const edge = /^\s*([a-z][\w-]*)(?:\[([^\[\]]+)\])?\s*-->\s*([a-z][\w-]*)(?:\[([^\[\]]+)\])?\s*;?\s*$/i.exec(line);
    if (!edge) return;
    const [, from = "", fromLabel, to = "", toLabel] = edge;
    for (const [id, label] of [[from, fromLabel], [to, toLabel]] as const) {
      if (label === undefined) continue;
      const clean = label.replace(/^"(.*)"$/, "$1").trim();
      if (!plainLabel(clean) || /[<>"]/.test(clean) || (nodes.has(id) && nodes.get(id) !== clean)) return;
      nodes.set(id, clean);
    }
    return { from, to };
  });
  const first = edges[0];
  if (!first) return;
  const order = [first.from];
  for (const edge of edges) {
    if (!edge || edge.from !== order[order.length - 1] || order.includes(edge.to)) return;
    order.push(edge.to);
  }
  return { horizontal: header?.endsWith("LR") === true, labels: order.map((id) => nodes.get(id) ?? id) };
}

function drawFlow({ Box, Text }: TerminalElements, flow: NonNullable<ReturnType<typeof readFlow>>, width: number, accent: string) {
  if (flow.labels.some((label) => label.length + 4 > width)) return;
  const horizontal = flow.horizontal && flow.labels.reduce((sum, label) => sum + label.length + 8, -4) <= width;
  const nodeWidth = Math.max(...flow.labels.map((label) => label.length)) + 4;
  return (
    <Box key="rich-flow" flexDirection={horizontal ? "row" : "column"} alignItems={horizontal ? "center" : "flex-start"}>
      {flow.labels.map((label, index) => (
        <Box key={String(index)} width={horizontal ? undefined : nodeWidth}
             flexDirection={horizontal ? "row" : "column"} alignItems="center">
          {index > 0 ? <Text color={accent}>{horizontal ? "───▶" : "▼"}</Text> : null}
          <Box borderStyle="round" borderColor={index === 0 ? accent : "inactive"} paddingX={1}>
            <Text bold={index === 0}>{label}</Text>
          </Box>
        </Box>
      ))}
    </Box>
  );
}

function readChart(source: string) {
  const lines = source.trim().split(/\r?\n/).map((line) => line.trim());
  const header = lines.shift() ?? "";
  if (!/^xychart(?:-beta)?(?: horizontal)?$/.test(header)) return;
  const title = /^title "([^"]+)"$/.exec(lines[0] ?? "")?.[1];
  if (title) lines.shift();
  if (!title || !plainLabel(title) || lines.length !== 3) return;
  const labels = /^x-axis\s+\[([^\]]+)\]$/.exec(lines[0] ?? "")?.[1]?.split(",")
    .map((label) => label.trim().replace(/^"(.*)"$/, "$1"));
  const axis = /^y-axis\s+(?:"([^"]+)"\s+)?0\s*-->\s*(\d+(?:\.\d+)?)$/.exec(lines[1] ?? "");
  const values = /^bar\s+\[([^\]]+)\]$/.exec(lines[2] ?? "")?.[1]?.split(",").map((value) => value.trim());
  const max = Number(axis?.[2]);
  const unit = axis?.[1];
  if (!labels || !values || !Number.isFinite(max) || max <= 0 || labels.length !== values.length ||
      labels.length > 8 || !labels.every(plainLabel) || (unit !== undefined && !plainLabel(unit)) ||
      values.some((value) => !/^\d{1,9}(?:\.\d{1,4})?$/.test(value) || Number(value) > max)) return;
  return { title, labels, values, max, unit, horizontal: header.endsWith("horizontal") };
}

type BarChart = NonNullable<ReturnType<typeof readChart>>;

function drawHorizontalChart({ Box, Text }: TerminalElements, chart: BarChart, width: number, accent: string) {
  const labelWidth = Math.max(...chart.labels.map((label) => label.length));
  const scale = `0–${chart.max}${chart.unit ? " " + chart.unit : ""}`;
  const barWidth = Math.min(30, width - labelWidth - Math.max(...chart.values.map((value) => value.length)) - 5);
  if (barWidth < 10 || chart.title.length > width || scale.length > width) return;
  const fractions = " ▏▎▍▌▋▊▉";
  return (
    <Box key="rich-chart" flexDirection="column">
      <Text bold>{chart.title}</Text>
      {chart.labels.map((label, index) => {
        const value = chart.values[index] ?? "0";
        const eighths = Math.round(Number(value) / chart.max * barWidth * 8);
        const bar = "█".repeat(Math.floor(eighths / 8)) + (fractions[eighths % 8] ?? " ");
        return <Box key={String(index)} flexDirection="row" columnGap={2}>
          <Text>{label.padEnd(labelWidth)}</Text>
          <Text color={accent}>{bar.padEnd(barWidth + 1)}</Text>
          <Text bold>{value}</Text>
        </Box>;
      })}
      <Text color="inactive">{scale}</Text>
    </Box>
  );
}

function drawChart(elements: TerminalElements, chart: BarChart, width: number, accent: string) {
  const { Box, Text } = elements;
  const levels = 4;
  const ticks = Array.from({ length: levels + 1 }, (_, index) =>
    String(Number((chart.max * ((levels - index) / levels)).toPrecision(4))));
  const axisWidth = Math.max(...ticks.map((tick) => tick.length));
  const columns = chart.labels.map((label, index) => ({
    label,
    value: chart.values[index] ?? "0",
    width: Math.max(9, label.length + 2, (chart.values[index]?.length ?? 0) + 2),
  }));
  const plotWidth = columns.reduce((sum, column) => sum + column.width, 0);
  if (chart.horizontal || plotWidth + axisWidth + 2 > width) {
    return drawHorizontalChart(elements, chart, width, accent);
  }
  if (chart.title.length > width || (chart.unit?.length ?? 0) > width) return;
  const center = (value: string, size: number) =>
    value.padStart(Math.floor((size + value.length) / 2)).padEnd(size);
  const labels = (field: "label" | "value") => columns
    .map((column) => center(column[field], column.width)).join("");
  return (
    <Box key="rich-chart" flexDirection="column">
      <Text bold>{chart.title}</Text>
      {chart.unit ? <Text color="inactive">{chart.unit}</Text> : null}
      {ticks.slice(0, levels).map((tick, row) => (
        <Box key={String(row)} flexDirection="row">
          <Text color="inactive">{tick.padStart(axisWidth) + " ┤"}</Text>
          {columns.map(({ value, width: size }, index) => {
            const halfSteps = Math.round(Number(value) / chart.max * levels * 2);
            const position = (levels - row) * 2;
            const bar = halfSteps >= position ? "█████" : halfSteps === position - 1 ? "▄▄▄▄▄" : "";
            const space = Math.floor((size - 5) / 2);
            return bar ? (
              <Box key={String(index)} width={size} flexDirection="row" flexShrink={0}>
                <Text color="inactive">{"┄".repeat(space)}</Text>
                <Text color={accent}>{bar}</Text>
                <Text color="inactive">{"┄".repeat(size - space - 5)}</Text>
              </Box>
            ) : <Text key={String(index)} color="inactive">{"┄".repeat(size)}</Text>;
          })}
        </Box>
      ))}
      <Text color="inactive">{"0".padStart(axisWidth) + " └" + "─".repeat(plotWidth)}</Text>
      <Text>{" ".repeat(axisWidth + 2) + labels("label")}</Text>
      <Text bold color={accent}>{" ".repeat(axisWidth + 2) + labels("value")}</Text>
    </Box>
  );
}

export function richBlock(elements: TerminalElements, language: string, source: string, width: number,
                          colors: { chart: string; flowchart: string }) {
  if (width < 24 || source.length > 8000) return;
  if (language === "jedkx-table") {
    const table = readTable(source, width);
    if (table) return drawTable(elements, table);
    return;
  }
  if (language !== "mermaid") return;
  const flow = readFlow(source);
  if (flow) return drawFlow(elements, flow, width, colors.flowchart);
  const chart = readChart(source);
  if (chart) return drawChart(elements, chart, width, colors.chart);
}
