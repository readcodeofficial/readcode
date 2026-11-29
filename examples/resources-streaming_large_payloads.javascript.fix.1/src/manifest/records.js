import { Transform } from "node:stream";

export class ManifestError extends Error {
  constructor(lineNumber, reason) {
    super(`line ${lineNumber}: ${reason}`);
    this.name = "ManifestError";
    this.lineNumber = lineNumber;
  }
}

export function validateRecord(value, lineNumber) {
  if (value === null || typeof value !== "object" || Array.isArray(value)) {
    throw new ManifestError(lineNumber, "record must be an object");
  }
  if (typeof value.sku !== "string" || value.sku === "") {
    throw new ManifestError(lineNumber, "missing sku");
  }
  if (!Number.isInteger(value.qty) || value.qty <= 0) {
    throw new ManifestError(lineNumber, "qty must be a positive integer");
  }
  if (typeof value.dest !== "string" || value.dest === "") {
    throw new ManifestError(lineNumber, "missing destination");
  }
  return { sku: value.sku, qty: value.qty, dest: value.dest };
}

export function createRecordParser() {
  let lineNumber = 0;
  return new Transform({
    readableObjectMode: true,
    writableObjectMode: true,
    transform(line, _encoding, callback) {
      lineNumber += 1;
      let parsed;
      try {
        parsed = JSON.parse(line);
      } catch {
        callback(new ManifestError(lineNumber, "not valid JSON"));
        return;
      }
      try {
        callback(null, validateRecord(parsed, lineNumber));
      } catch (err) {
        callback(err);
      }
    },
  });
}
