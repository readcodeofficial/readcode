import type { Action, Clock } from "./model.ts";

export interface AuditEntry {
  at: number;
  actorId: string;
  action: Action | "admin";
  target: string;
  allowed: boolean;
}

export class AuditLog {
  private entries: AuditEntry[] = [];
  private clock: Clock;

  constructor(clock: Clock) {
    this.clock = clock;
  }

  record(actorId: string, action: Action | "admin", target: string, allowed: boolean): void {
    this.entries.push({ at: this.clock(), actorId, action, target, allowed });
  }

  describe(): string {
    return this.entries
      .map((e) => `${e.at} ${e.actorId} ${e.action} ${e.target} ${e.allowed ? "ALLOW" : "DENY"}`)
      .join("\n");
  }
}
