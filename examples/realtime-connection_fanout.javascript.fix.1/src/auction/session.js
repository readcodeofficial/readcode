import { decode, lotRoom } from "./protocol.js";

export function createSession({ hub, auction, socket, bidder }) {
  function reply(body) {
    socket.send(JSON.stringify(body));
  }

  function onMessage(raw) {
    const { message, error } = decode(raw);
    if (error) return reply({ type: "error", error });

    switch (message.type) {
      case "watch":
        hub.subscribe(socket, lotRoom(message.lot));
        return reply({ type: "watching", lot: message.lot });
      case "unwatch":
        hub.unsubscribe(socket, lotRoom(message.lot));
        return reply({ type: "unwatched", lot: message.lot });
      case "bid": {
        const result = auction.placeBid(message.lot, bidder, message.amountCents, socket);
        if (!result.ok) return reply({ type: "rejected", reason: result.reason });
        return reply({ type: "accepted", lot: message.lot, amountCents: message.amountCents });
      }
      default:
        return reply({ type: "error", error: `unknown type ${message.type}` });
    }
  }

  function onClose() {
    hub.disconnect(socket);
  }

  return { onMessage, onClose };
}
