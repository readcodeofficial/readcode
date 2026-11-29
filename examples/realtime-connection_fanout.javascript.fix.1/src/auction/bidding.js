import { lotRoom } from "./protocol.js";

export function createAuction(hub) {
  const lots = new Map();

  function openLot(lotId, reserveCents) {
    lots.set(lotId, { highCents: reserveCents, bidder: null, open: true });
  }

  function placeBid(lotId, bidder, amountCents, fromSocket) {
    const lot = lots.get(lotId);
    if (!lot) return { ok: false, reason: "unknown lot" };
    if (!lot.open) return { ok: false, reason: "lot closed" };
    if (amountCents <= lot.highCents) {
      return { ok: false, reason: "bid too low", highCents: lot.highCents };
    }
    lot.highCents = amountCents;
    lot.bidder = bidder;
    const report = hub.publish(
      lotRoom(lotId),
      { type: "bid", lot: lotId, bidder, amountCents },
      { except: fromSocket },
    );
    return { ok: true, report };
  }

  function closeLot(lotId) {
    const lot = lots.get(lotId);
    if (!lot || !lot.open) return null;
    lot.open = false;
    hub.publish(lotRoom(lotId), {
      type: "sold",
      lot: lotId,
      winner: lot.bidder,
      amountCents: lot.highCents,
    });
    return { winner: lot.bidder, amountCents: lot.highCents };
  }

  return { openLot, placeBid, closeLot };
}
