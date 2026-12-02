import type { Elements } from "claude-code";

const cLike = /^(?:c|cpp|c\+\+|cs|c#|csharp|c-sharp|go|java|javascript|js|jsx|kotlin|php|rust|rs|swift|typescript|ts|tsx)$/i;
const hashComments = /^(?:bash|sh|shell|zsh|powershell|pwsh|ps1|py|python|rb|ruby|toml|yaml|yml)$/i;
const keywords = /\b(?:as|async|await|break|case|catch|class|const|continue|def|default|else|elif|enum|export|extends|false|finally|fn|for|from|func|function|if|implements|import|in|interface|let|namespace|new|nil|none|null|private|protected|public|return|select|static|struct|switch|throw|true|try|type|undefined|using|var|void|while|with|yield)\b/i;
const strings = /"(?:\\.|[^"\\\n])*"|\x27(?:\\.|[^\x27\\\n])*\x27|\x60(?:\\.|[^\x60\\\n])*\x60/;
const numbers = /\b(?:0[xX][\da-fA-F]+|\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)\b/;
const identifiers = /[\p{L}_$][\p{L}\p{N}_$]*(?:\.[\p{L}_$][\p{L}\p{N}_$]*)*/u;

type Color = "permission" | "success" | "warning" | "inactive";
type Token = { text: string; color?: Color };

export function inlineCodeParts(source: string): Token[] | undefined {
  if (!source.includes("`") || source.length > 4000) return;
  const delimiters = [...source.matchAll(/`+/g)];
  const parts: Token[] = [];
  let end = 0;
  for (let opening = 0; opening < delimiters.length; opening++) {
    const open = delimiters[opening]!;
    const closeIndex = delimiters.findIndex(({ 0: mark }, index) => index > opening && mark === open[0]);
    if (closeIndex === -1) continue;
    const close = delimiters[closeIndex]!;
    const before = source.slice(end, open.index);
    parts.push({ text: before });
    let code = source.slice(open.index + open[0].length, close.index).replaceAll("\n", " ");
    if (code.startsWith(" ") && code.endsWith(" ") && code.trim()) code = code.slice(1, -1);
    parts.push({ text: code, color: "permission" });
    end = close.index + close[0].length;
    opening = closeIndex;
  }
  if (!parts.length) return;
  parts.push({ text: source.slice(end) });
  // Leave other Markdown constructs in the native renderer.
  if (parts.some(({ text, color }) => !color && /[\\`*_\[\]~<>]|https?:\/\//.test(text))) return;
  return parts.map((part) => part.color ? part : { text: part.text.replace(/\s*\n\s*/g, " ") });
}

export function themedInlineCode({ Text }: Elements["terminal"], parts: Token[]) {
  return <Text>{parts.map(({ text, color }, index) =>
    color ? <Text key={String(index)} color={color}>{text}</Text> : text
  )}</Text>;
}

function codeTokens(source: string, language?: string): Token[][] | undefined {
  const id = language ?? "";
  if (source.length > 12_000 || source.split("\n", 121).length > 120) return;
  let comment: RegExp;
  if (cLike.test(id) || /^jsonc$/i.test(id)) comment = /\/\*[\s\S]*?(?:\*\/|$)|\/\/[^\n]*/;
  else if (hashComments.test(id)) comment = /#[^\n]*/;
  else if (/^sql$/i.test(id)) comment = /\/\*[\s\S]*?(?:\*\/|$)|--[^\n]*/;
  else if (/^json$/i.test(id)) comment = /(?!)/;
  else return;

  const pattern = new RegExp(
    `(?<comment>${comment.source})|(?<string>${strings.source})|(?<number>${numbers.source})|${identifiers.source}`, "gu",
  );
  const lines: Token[][] = [[]];
  const append = (text: string, color?: Color) => {
    const parts = text.split("\n");
    parts.forEach((part, index) => {
      if (index > 0) lines.push([]);
      if (!part) return;
      const line = lines[lines.length - 1]!;
      const previous = line[line.length - 1];
      if (previous && previous.color === color) previous.text += part;
      else line.push({ text: part, color });
    });
  };
  let end = 0;
  let highlights = 0;
  for (const match of source.matchAll(pattern)) {
    const text = match[0];
    const color = match.groups?.comment ? "inactive" : match.groups?.string ? "success"
      : match.groups?.number ? "warning" : keywords.test(text) || text.includes(".") ||
        /^[A-Z]/.test(text) || /^\s*\(/.test(source.slice(match.index + text.length)) ? "permission" : undefined;
    if (!color) continue;
    if (++highlights > 240) return;
    append(source.slice(end, match.index));
    append(text, color);
    end = match.index + text.length;
  }
  append(source.slice(end));
  return lines;
}

export function themedCode({ Box, Code, Text }: Elements["terminal"], source: string, language?: string) {
  const lines = codeTokens(source, language);
  // The native Code renderer supplies wrapping and line numbers for plain or large blocks.
  if (!lines) return <Code source={source} language="text" startLine={1} />;
  const digits = String(lines.length).length;
  return (
    <Box flexDirection="column">
      {lines.map((tokens, index) => (
        <Box key={`line-${index}`} flexDirection="row">
          <Box width={digits + 2} flexShrink={0}>
            <Text color="inactive">{` ${String(index + 1).padStart(digits)} `}</Text>
          </Box>
          <Box flexGrow={1} flexShrink={1}>
            <Text color="text">{tokens.map(({ text, color }, part) =>
              color ? <Text key={`token-${part}`} color={color}>{text}</Text> : text
            )}</Text>
          </Box>
        </Box>
      ))}
    </Box>
  );
}
