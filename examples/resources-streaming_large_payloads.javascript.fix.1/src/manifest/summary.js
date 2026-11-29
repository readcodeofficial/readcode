import { Writable } from "node:stream";

export function createSummarySink() {
  const byDestination = new Map();
  let records = 0;
  let units = 0;
  const sink = new Writable({
    objectMode: true,
    write(record, _encoding, callback) {
      records += 1;
      units += record.qty;
      const entry = byDestination.get(record.dest) ?? { qty: 0, skus: new Set() };
      entry.qty += record.qty;
      entry.skus.add(record.sku);
      byDestination.set(record.dest, entry);
      callback();
    },
  });
  sink.result = () => ({
    records,
    units,
    destinations: [...byDestination.entries()]
      .map(([dest, { qty, skus }]) => ({ dest, qty, skus: [...skus].sort() }))
      .sort((a, b) => a.dest.localeCompare(b.dest, "en")),
  });
  return sink;
}
