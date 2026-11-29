import type { AuditLog } from "./audit.ts";
import type { Clock, HttpResult, ShareLevel } from "./model.ts";
import type { Policy } from "./policy.ts";
import type { Store } from "./store.ts";

export interface SharingDeps {
  store: Store;
  policy: Policy;
  audit: AuditLog;
  clock: Clock;
}

const MAX_SHARE_MS = 30 * 24 * 3600 * 1000;

export function shareDocument(
  deps: SharingDeps,
  actorId: string,
  documentId: string,
  targetUserId: string,
  level: ShareLevel,
  ttlMs: number | null,
): HttpResult {
  const actor = deps.store.users.get(actorId);
  const doc = deps.store.documents.get(documentId);
  const target = deps.store.users.get(targetUserId);
  if (!actor || !doc || !target) return { status: 404, body: { error: "not found" } };

  const allowed = deps.policy.can(actor, "share", deps.store.documentRef(doc));
  deps.audit.record(actorId, "share", documentId, allowed);
  if (!allowed) return { status: 403, body: { error: "forbidden" } };

  if (target.tenantId !== doc.tenantId) {
    return { status: 400, body: { error: "cannot share outside the tenant" } };
  }
  if (target.id === actor.id) {
    return { status: 400, body: { error: "cannot share with yourself" } };
  }

  const ttl = ttlMs === null ? MAX_SHARE_MS : Math.min(ttlMs, MAX_SHARE_MS);
  deps.store.putShare({
    documentId,
    userId: targetUserId,
    level,
    grantedBy: actorId,
    expiresAt: deps.clock() + ttl,
  });
  deps.policy.invalidateUser(targetUserId);
  return { status: 201, body: { documentId, userId: targetUserId, level } };
}

export function revokeShare(
  deps: SharingDeps,
  actorId: string,
  documentId: string,
  targetUserId: string,
): HttpResult {
  const actor = deps.store.users.get(actorId);
  const doc = deps.store.documents.get(documentId);
  if (!actor || !doc) return { status: 404, body: { error: "not found" } };

  const allowed = deps.policy.can(actor, "share", deps.store.documentRef(doc));
  deps.audit.record(actorId, "share", documentId, allowed);
  if (!allowed) return { status: 403, body: { error: "forbidden" } };

  const removed = deps.store.removeShare(documentId, targetUserId);
  deps.policy.invalidateUser(targetUserId);
  return removed
    ? { status: 200, body: { revoked: true } }
    : { status: 404, body: { error: "no such share" } };
}
