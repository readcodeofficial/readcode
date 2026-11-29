export type TenantRole = "tenant_admin" | "member" | "guest";
export type ProjectRole = "lead" | "editor" | "viewer";
export type ShareLevel = "view" | "edit";
export type Action = "read" | "write" | "delete" | "comment" | "share";
export type ResourceKind = "project" | "document" | "comment";

export interface User { id: string; tenantId: string; tenantRole: TenantRole; disabled: boolean }

export interface Project { id: string; tenantId: string; ownerId: string; name: string }

export interface Doc {
  id: string; tenantId: string; projectId: string; ownerId: string; title: string; body: string;
}

export interface Comment { id: string; documentId: string; authorId: string; text: string }

export interface Share {
  documentId: string; userId: string; level: ShareLevel; grantedBy: string; expiresAt: number | null;
}

export interface ResourceRef {
  kind: ResourceKind;
  id: string;
  tenantId: string;
  projectId: string;
  documentId: string | null;
  ownerId: string;
}

export const PROJECT_ROLE_ACTIONS: Record<ProjectRole, Action[]> = {
  lead: ["read", "write", "delete", "comment", "share"],
  editor: ["read", "write", "comment"],
  viewer: ["read", "comment"],
};

export const SHARE_LEVEL_ACTIONS: Record<ShareLevel, Action[]> = {
  view: ["read", "comment"],
  edit: ["read", "write", "comment"],
};

export const DECISION_TTL_MS = 60_000;

export type Clock = () => number;

export interface HttpResult {
  status: number;
  body: unknown;
}
