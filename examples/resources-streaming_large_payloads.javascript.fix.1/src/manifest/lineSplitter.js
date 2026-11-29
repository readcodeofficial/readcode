import { Transform } from "node:stream";

export function createLineSplitter({ maxLineChars = 64 * 1024 } = {}) {
  let tail = "";
  return new Transform({
    readableObjectMode: true,
    transform(chunk, _encoding, callback) {
      tail += chunk.toString("utf8");
      const lines = tail.split("\n");
      tail = lines.pop();
      for (const line of lines) {
        const clean = line.endsWith("\r") ? line.slice(0, -1) : line;
        if (clean.length > 0) this.push(clean);
      }
      if (tail.length > maxLineChars) {
        callback(new Error(`line longer than ${maxLineChars} characters`));
        return;
      }
      callback();
    },
    flush(callback) {
      const last = tail.endsWith("\r") ? tail.slice(0, -1) : tail;
      if (last.trim().length > 0) this.push(last);
      callback();
    },
  });
}
