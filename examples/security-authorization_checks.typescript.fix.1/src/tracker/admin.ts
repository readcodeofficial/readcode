import type { Ctx } from "./handlers.ts";
import type { HttpResult, TenantRole } from "./model.ts";

function requireTenantAdmin(ctx: Ctx, actorId: string, tenantId: string): HttpResult | null {
  const actor = ctx.store.users.get(actorId);
  if (!actor) return { status: 401, body: { error: "unknown user" } };
  const ok = !actor.disabled && actor.tenantRole === "tenant_admin" && actor.tenantId === tenantId;
  ctx.audit.record(actorId, "admin", `tenant:${tenantId}`, ok);
  return ok ? null : { status: 403, body: { error: "admin only" } };
}

export function listTenantUsers(ctx: Ctx, actorId: string, tenantId: string): HttpResult {
  const denied = requireTenantAdmin(ctx, actorId, tenantId);
  if (denied) return denied;
  const users = ctx.store.usersIn(tenantId).map((u) => ({
    id: u.id,
    role: u.tenantRole,
    disabled: u.disabled,
  }));
  return { status: 200, body: { users } };
}

export function setTenantRole(
  ctx: Ctx,
  actorId: string,
  tenantId: string,
  userId: string,
  role: TenantRole,
): HttpResult {
  const denied = requireTenantAdmin(ctx, actorId, tenantId);
  if (denied) return denied;
  const target = ctx.store.users.get(userId);
  if (!target || target.tenantId !== tenantId) return { status: 404, body: { error: "not found" } };
  target.tenantRole = role;
  ctx.policy.invalidateUser(userId);
  return { status: 200, body: { id: userId, role } };
}

export function disableUser(ctx: Ctx, actorId: string, tenantId: string, userId: string): HttpResult {
  const denied = requireTenantAdmin(ctx, actorId, tenantId);
  if (denied) return denied;
  const target = ctx.store.users.get(userId);
  if (!target || target.tenantId !== tenantId) return { status: 404, body: { error: "not found" } };
  target.disabled = true;
  ctx.policy.invalidateUser(userId);
  return { status: 200, body: { id: userId, disabled: true } };
}
