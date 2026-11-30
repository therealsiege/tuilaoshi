// Storage behind the routes: Postgres in production (lib/pg-store.ts),
// in memory for tests and local runs without DATABASE_URL.

export type ExportFiles = Record<string, string>;

export interface DeviceExport {
  device: string;
  updated: string; // RFC 3339
  files: ExportFiles;
}

// One file of the course content (see lib/content.ts): text kept in the
// database, binary in the blob store under blobPath.
export interface ContentEntry {
  path: string; // relative to wiki/private/courses, its course first
  sha256: string;
  size: number;
  contentType: string;
  updated: string; // RFC 3339
}

export interface ContentFile extends ContentEntry {
  body: string | null;
  blobPath: string | null;
}

export type ClaimResult =
  | { ok: true; user: string }
  | { ok: false; reason: "missing" | "expired" | "used" | "same-device" };

export interface Store {
  // createPairing saves a code unless a live one has it; false means retry.
  createPairing(code: string, user: string, device: string, expiresAt: Date, now: Date): Promise<boolean>;
  // claimPairing uses a code once, for a device other than the one that made it.
  claimPairing(code: string, device: string, now: Date): Promise<ClaimResult>;
  putExport(user: string, device: string, files: ExportFiles, updated: Date): Promise<void>;
  listExports(user: string): Promise<DeviceExport[]>;
  // exportDevices names the devices a user has an export for, sorted.
  exportDevices(user: string): Promise<string[]>;
  // bump adds one to a counter unless it has reached cap; it returns the
  // new count, or null when the cap was already reached.
  bump(key: string, bucket: string, cap: number): Promise<number | null>;
  // The verified email Apple last gave a user, so an allow list of emails
  // also covers the user's paired devices; null forgets it.
  setAccountEmail(user: string, email: string | null, now: Date): Promise<void>;
  accountEmail(user: string): Promise<string | null>;
  listContent(): Promise<ContentEntry[]>;
  getContent(path: string): Promise<ContentFile | null>;
  // putContent saves a file and returns the one it replaced, if any.
  putContent(file: ContentFile): Promise<ContentFile | null>;
  // deleteContent removes a file and returns it, or null if there was none.
  deleteContent(path: string): Promise<ContentFile | null>;
  // blobInUse reports whether any file still points at a blob.
  blobInUse(blobPath: string): Promise<boolean>;
  // deleteAccount removes everything kept for user (exports, pairing codes,
  // recorded email, the user's counters) and moves its token version on, so
  // every token issued before stops working. Deleting twice is harmless.
  deleteAccount(user: string): Promise<void>;
  // tokenVersion is the version a user's tokens must carry: 0 until the
  // account is first deleted.
  tokenVersion(user: string): Promise<number>;
}

// A user's counters: Claude calls a day (app/api/claude), sync requests an
// hour (app/api/sync) and pairing codes an hour (app/api/pair).
export const claudeKey = (user: string) => `claude:${user}`;
export const syncKey = (user: string) => `sync:${user}`;
export const pairKey = (user: string) => `pair:${user}`;
export const userCounterKeys = (user: string) => [claudeKey(user), syncKey(user), pairKey(user)];

interface Pairing {
  user: string;
  device: string;
  expiresAt: Date;
  used: boolean;
}

export class MemoryStore implements Store {
  private pairings = new Map<string, Pairing>();
  private exports = new Map<string, Map<string, DeviceExport>>();
  private counters = new Map<string, number>();
  private emails = new Map<string, { email: string; updated: Date }>();
  private content = new Map<string, ContentFile>();
  private versions = new Map<string, number>();

  async createPairing(code: string, user: string, device: string, expiresAt: Date, now: Date) {
    const old = this.pairings.get(code);
    if (old && !old.used && old.expiresAt > now) return false;
    this.pairings.set(code, { user, device, expiresAt, used: false });
    return true;
  }

  async claimPairing(code: string, device: string, now: Date): Promise<ClaimResult> {
    const p = this.pairings.get(code);
    if (!p) return { ok: false, reason: "missing" };
    if (p.used) return { ok: false, reason: "used" };
    if (p.expiresAt <= now) return { ok: false, reason: "expired" };
    if (p.device === device) return { ok: false, reason: "same-device" };
    p.used = true;
    return { ok: true, user: p.user };
  }

  async putExport(user: string, device: string, files: ExportFiles, updated: Date) {
    let mine = this.exports.get(user);
    if (!mine) this.exports.set(user, (mine = new Map()));
    mine.set(device, { device, updated: updated.toISOString(), files: { ...files } });
  }

  async listExports(user: string) {
    return [...(this.exports.get(user)?.values() ?? [])]
      .map((e) => ({ ...e, files: { ...e.files } }))
      .sort((a, b) => a.device.localeCompare(b.device));
  }

  async exportDevices(user: string) {
    return [...(this.exports.get(user)?.keys() ?? [])].sort();
  }

  async bump(key: string, bucket: string, cap: number) {
    const k = `${key}\u0000${bucket}`;
    const n = this.counters.get(k) ?? 0;
    if (n >= cap) return null;
    this.counters.set(k, n + 1);
    return n + 1;
  }

  async deleteAccount(user: string) {
    this.exports.delete(user);
    for (const [code, p] of this.pairings) if (p.user === user) this.pairings.delete(code);
    const prefixes = userCounterKeys(user).map((k) => `${k}\u0000`);
    for (const k of this.counters.keys()) if (prefixes.some((p) => k.startsWith(p))) this.counters.delete(k);
    this.emails.delete(user);
    this.versions.set(user, (this.versions.get(user) ?? 0) + 1);
  }

  async setAccountEmail(user: string, email: string | null, now: Date) {
    if (email) this.emails.set(user, { email, updated: now });
    else this.emails.delete(user);
  }

  async accountEmail(user: string) {
    return this.emails.get(user)?.email ?? null;
  }

  async tokenVersion(user: string) {
    return this.versions.get(user) ?? 0;
  }

  async listContent(): Promise<ContentEntry[]> {
    return [...this.content.values()]
      .map(({ path, sha256, size, contentType, updated }) => ({ path, sha256, size, contentType, updated }))
      .sort((a, b) => (a.path < b.path ? -1 : a.path > b.path ? 1 : 0));
  }

  async getContent(path: string) {
    const f = this.content.get(path);
    return f ? { ...f } : null;
  }

  async putContent(file: ContentFile) {
    const old = this.content.get(file.path) ?? null;
    this.content.set(file.path, { ...file });
    return old;
  }

  async deleteContent(path: string) {
    const old = this.content.get(path) ?? null;
    this.content.delete(path);
    return old;
  }

  async blobInUse(blobPath: string) {
    return [...this.content.values()].some((f) => f.blobPath === blobPath);
  }
}
