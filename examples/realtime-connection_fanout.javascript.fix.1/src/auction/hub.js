import { encode } from "./protocol.js";

const OPEN = 1;

export function createHub({ highWaterBytes = 1024, maxStrikes = 3 } = {}) {
  const rooms = new Map();
  const strikes = new Map();

  function subscribe(socket, room) {
    if (!rooms.has(room)) rooms.set(room, new Set());
    rooms.get(room).add(socket);
  }

  function unsubscribe(socket, room) {
    const members = rooms.get(room);
    if (!members) return;
    members.delete(socket);
    if (members.size === 0) rooms.delete(room);
  }

  function disconnect(socket) {
    for (const room of [...rooms.keys()]) unsubscribe(socket, room);
    strikes.delete(socket);
  }

  function publish(room, message, { except } = {}) {
    const members = rooms.get(room);
    const report = { delivered: 0, skipped: 0, closed: 0 };
    if (!members) return report;
    const payload = encode(message);

    for (const socket of [...members]) {
      if (socket === except) continue;
      if (socket.readyState !== OPEN) {
        disconnect(socket);
        continue;
      }
      if (socket.bufferedAmount > highWaterBytes) {
        const count = (strikes.get(socket) ?? 0) + 1;
        strikes.set(socket, count);
        report.skipped += 1;
        if (count >= maxStrikes) {
          socket.close(1013, "too slow");
          disconnect(socket);
          report.closed += 1;
        }
        break;
      }
      strikes.delete(socket);
      socket.send(payload);
      report.delivered += 1;
    }
    return report;
  }

  function members(room) {
    return rooms.has(room) ? rooms.get(room).size : 0;
  }

  return { subscribe, unsubscribe, disconnect, publish, members };
}
