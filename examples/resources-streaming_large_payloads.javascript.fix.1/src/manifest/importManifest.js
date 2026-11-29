import { pipeline } from "node:stream/promises";
import { createLineSplitter } from "./lineSplitter.js";
import { createRecordParser } from "./records.js";
import { createSummarySink } from "./summary.js";

export async function importManifest(source, options = {}) {
  const sink = createSummarySink();
  await pipeline(
    source,
    createLineSplitter({ maxLineChars: options.maxLineChars }),
    createRecordParser(),
    sink,
  );
  return sink.result();
}

export function formatReport(summary) {
  const lines = [`${summary.records} records, ${summary.units} units`];
  for (const d of summary.destinations) {
    lines.push(`${d.dest}: ${d.qty} (${d.skus.join(", ")})`);
  }
  return lines.join("\n");
}
