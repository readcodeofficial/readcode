import type { AuditLog } from "./audit.ts";
import type { Action, Clock, Doc, HttpResult, ResourceRef, User } from "./model.ts";
import type { Policy } from "./policy.ts";
import type { Store } from "./store.ts";

export interface Ctx {
  store: Store;
  policy: Policy;
  audit: AuditLog;
  clock: Clock;
}

function authorize(
  ctx: Ctx,
  userId: string,
  action: Action,
  find: () => ResourceRef | null,
): { user: User; ref: ResourceRef } | HttpResult {
  const user = ctx.store.users.get(userId);
  if (!user) return { status: 401, body: { error: "unknown user" } };
  const ref = find();
  if (!ref) return { status: 404, body: { error: "not found" } };
  // Other tenants must not learn that the resource exists.
  if (ref.tenantId !== user.tenantId) return { status: 404, body: { error: "not found" } };
  const allowed = ctx.policy.can(user, action, ref);
  ctx.audit.record(userId, action, `${ref.kind}:${ref.id}`, allowed);
  if (!allowed) return { status: 403, body: { error: "forbidden" } };
  return { user, ref };
}

function isDenied(r: { user: User; ref: ResourceRef } | HttpResult): r is HttpResult {
  return "status" in r;
}

function docRef(ctx: Ctx, id: string): () => ResourceRef | null {
  return () => {
    const d = ctx.store.documents.get(id);
    return d ? ctx.store.documentRef(d) : null;
  };
}

export function getDocument(ctx: Ctx, userId: string, docId: string): HttpResult {
  const r = authorize(ctx, userId, "read", docRef(ctx, docId));
  if (isDenied(r)) return r;
  const doc = ctx.store.documents.get(docId) as Doc;
  return { status: 200, body: { id: doc.id, title: doc.title, body: doc.body } };
}

export function updateDocument(
  ctx: Ctx,
  userId: string,
  docId: string,
  patch: { title?: string; body?: string },
): HttpResult {
  const r = authorize(ctx, userId, "write", docRef(ctx, docId));
  if (isDenied(r)) return r;
  const doc = ctx.store.documents.get(docId) as Doc;
  if (patch.title !== undefined) doc.title = patch.title;
  if (patch.body !== undefined) doc.body = patch.body;
  return { status: 200, body: { id: doc.id, title: doc.title } };
}

export function deleteDocument(ctx: Ctx, userId: string, docId: string): HttpResult {
  const r = authorize(ctx, userId, "delete", docRef(ctx, docId));
  if (isDenied(r)) return r;
  ctx.store.documents.delete(docId);
  for (const c of ctx.store.commentsOn(docId)) ctx.store.comments.delete(c.id);
  return { status: 200, body: { deleted: docId } };
}

export function listDocuments(ctx: Ctx, userId: string, projectId: string): HttpResult {
  const user = ctx.store.users.get(userId);
  const project = ctx.store.projects.get(projectId);
  if (!user) return { status: 401, body: { error: "unknown user" } };
  if (!project || project.tenantId !== user.tenantId) {
    return { status: 404, body: { error: "not found" } };
  }
  const visible = ctx.store
    .documentsIn(projectId)
    .filter((d) => ctx.policy.can(user, "read", ctx.store.documentRef(d)))
    .map((d) => ({ id: d.id, title: d.title }));
  return { status: 200, body: { documents: visible } };
}

export function addComment(ctx: Ctx, userId: string, docId: string, text: string): HttpResult {
  const r = authorize(ctx, userId, "comment", docRef(ctx, docId));
  if (isDenied(r)) return r;
  const id = ctx.store.newId("c");
  ctx.store.addComment({ id, documentId: docId, authorId: userId, text });
  return { status: 201, body: { id } };
}

export function deleteComment(ctx: Ctx, userId: string, commentId: string): HttpResult {
  const r = authorize(ctx, userId, "delete", () => {
    const c = ctx.store.comments.get(commentId);
    return c ? ctx.store.commentRef(c) : null;
  });
  if (isDenied(r)) return r;
  ctx.store.comments.delete(commentId);
  return { status: 200, body: { deleted: commentId } };
}
