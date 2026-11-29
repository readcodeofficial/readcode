import type { Action, Clock, ResourceRef, User } from "./model.ts";
import { DECISION_TTL_MS, PROJECT_ROLE_ACTIONS, SHARE_LEVEL_ACTIONS } from "./model.ts";
import type { Store } from "./store.ts";

interface Decision {
  allowed: boolean;
  at: number;
}

export class Policy {
  private store: Store;
  private clock: Clock;
  private cache = new Map<string, Decision>();

  constructor(store: Store, clock: Clock) {
    this.store = store;
    this.clock = clock;
  }

  can(user: User, action: Action, ref: ResourceRef): boolean {
    const key = this.cacheKey(user, action, ref);
    const hit = this.cache.get(key);
    if (hit && this.clock() - hit.at < DECISION_TTL_MS) {
      return hit.allowed;
    }
    const allowed = this.evaluate(user, action, ref);
    this.cache.set(key, { allowed, at: this.clock() });
    return allowed;
  }

  invalidateUser(userId: string): void {
    for (const key of [...this.cache.keys()]) {
      if (key.startsWith(`${userId}|`)) this.cache.delete(key);
    }
  }

  private cacheKey(user: User, action: Action, ref: ResourceRef): string {
    return `${user.id}|${action}|${ref.kind}|${ref.tenantId}|${ref.projectId}`;
  }

  private evaluate(user: User, action: Action, ref: ResourceRef): boolean {
    if (user.disabled) return false;
    if (user.tenantId !== ref.tenantId) return false;
    if (user.tenantRole === "tenant_admin") return true;
    if (ref.ownerId === user.id) return true;

    const role = this.store.memberRole(ref.projectId, user.id);
    if (role && PROJECT_ROLE_ACTIONS[role].includes(action)) return true;

    if (ref.documentId !== null) {
      const grant = this.store.activeShare(user.id, ref.documentId, this.clock());
      if (grant && SHARE_LEVEL_ACTIONS[grant.level].includes(action)) return true;
    }
    return false;
  }
}
