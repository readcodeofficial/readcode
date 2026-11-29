import type { Comment, Doc, Project, ResourceRef, Share, User, ProjectRole } from "./model.ts";

export class Store {
  users = new Map<string, User>();
  projects = new Map<string, Project>();
  documents = new Map<string, Doc>();
  comments = new Map<string, Comment>();
  private members = new Map<string, Map<string, ProjectRole>>();
  private shares: Share[] = [];
  private nextId = 1;

  newId(prefix: string): string {
    return `${prefix}${this.nextId++}`;
  }

  addUser(user: User): void { this.users.set(user.id, user); }
  addProject(project: Project): void { this.projects.set(project.id, project); }
  addDocument(doc: Doc): void { this.documents.set(doc.id, doc); }
  addComment(comment: Comment): void { this.comments.set(comment.id, comment); }

  addMember(projectId: string, userId: string, role: ProjectRole): void {
    let m = this.members.get(projectId);
    if (!m) {
      m = new Map();
      this.members.set(projectId, m);
    }
    m.set(userId, role);
  }

  memberRole(projectId: string, userId: string): ProjectRole | null {
    return this.members.get(projectId)?.get(userId) ?? null;
  }

  documentsIn(projectId: string): Doc[] {
    return [...this.documents.values()].filter((d) => d.projectId === projectId);
  }

  commentsOn(documentId: string): Comment[] {
    return [...this.comments.values()].filter((c) => c.documentId === documentId);
  }

  usersIn(tenantId: string): User[] {
    return [...this.users.values()].filter((u) => u.tenantId === tenantId);
  }

  putShare(share: Share): void {
    this.removeShare(share.documentId, share.userId);
    this.shares.push(share);
  }

  removeShare(documentId: string, userId: string): boolean {
    const before = this.shares.length;
    this.shares = this.shares.filter((s) => !(s.documentId === documentId && s.userId === userId));
    return this.shares.length !== before;
  }

  activeShare(userId: string, documentId: string, now: number): Share | null {
    for (const s of this.shares) {
      if (s.userId !== userId || s.documentId !== documentId) continue;
      if (s.expiresAt !== null && s.expiresAt <= now) continue;
      return s;
    }
    return null;
  }

  documentRef(d: Doc): ResourceRef {
    return {
      kind: "document",
      id: d.id,
      tenantId: d.tenantId,
      projectId: d.projectId,
      documentId: d.id,
      ownerId: d.ownerId,
    };
  }

  commentRef(c: Comment): ResourceRef | null {
    const doc = this.documents.get(c.documentId);
    if (!doc) return null;
    return {
      kind: "comment",
      id: c.id,
      tenantId: doc.tenantId,
      projectId: doc.projectId,
      documentId: doc.id,
      ownerId: c.authorId,
    };
  }
}
