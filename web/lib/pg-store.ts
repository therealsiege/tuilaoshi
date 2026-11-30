import { Pool } from "pg";
import { userCounterKeys, type ClaimResult, type ContentEntry, type ContentFile, type DeviceExport, type ExportFiles, type Store } from "./store";

// PgStore keeps everything in Postgres (schema: db/*.sql).
export class PgStore implements Store {
  constructor(private pool: Pool) {}

  static fromUrl(url: string): PgStore {
    return new PgStore(new Pool({ connectionString: url, max: 3 }));
  }

  close(): Promise<void> {
    return this.pool.end();
  }

  async createPairing(code: string, user: string, device: string, expiresAt: Date, now: Date) {
    await this.pool.query(`DELETE FROM pair_codes WHERE expires_at < $1`, [new Date(now.getTime() - 86_400_000)]);
    const r = await this.pool.query(
      `INSERT INTO pair_codes (code, user_id, device, expires_at) VALUES ($1, $2, $3, $4)
       ON CONFLICT (code) DO UPDATE
         SET user_id = excluded.user_id, device = excluded.device, expires_at = excluded.expires_at, used_at = NULL
         WHERE pair_codes.used_at IS NOT NULL OR pair_codes.expires_at <= $5`,
      [code, user, device, expiresAt, now],
    );
    return r.rowCount === 1;
  }

  async claimPairing(code: string, device: string, now: Date): Promise<ClaimResult> {
    const r = await this.pool.query<{ user_id: string }>(
      `UPDATE pair_codes SET used_at = $3
       WHERE code = $1 AND used_at IS NULL AND expires_at > $3 AND device <> $2
       RETURNING user_id`,
      [code, device, now],
    );
    if (r.rows[0]) return { ok: true, user: r.rows[0].user_id };
    const why = await this.pool.query<{ used_at: Date | null; expires_at: Date; device: string }>(
      `SELECT used_at, expires_at, device FROM pair_codes WHERE code = $1`,
      [code],
    );
    const p = why.rows[0];
    if (!p) return { ok: false, reason: "missing" };
    if (p.used_at) return { ok: false, reason: "used" };
    if (p.expires_at <= now) return { ok: false, reason: "expired" };
    return { ok: false, reason: "same-device" };
  }

  async putExport(user: string, device: string, files: ExportFiles, updated: Date) {
    await this.pool.query(
      `INSERT INTO device_exports (user_id, device, files, updated_at) VALUES ($1, $2, $3, $4)
       ON CONFLICT (user_id, device) DO UPDATE SET files = excluded.files, updated_at = excluded.updated_at`,
      [user, device, JSON.stringify(files), updated],
    );
  }

  async listExports(user: string): Promise<DeviceExport[]> {
    const r = await this.pool.query<{ device: string; files: ExportFiles; updated_at: Date }>(
      `SELECT device, files, updated_at FROM device_exports WHERE user_id = $1 ORDER BY device`,
      [user],
    );
    return r.rows.map((row) => ({ device: row.device, files: row.files, updated: row.updated_at.toISOString() }));
  }

  async exportDevices(user: string) {
    const r = await this.pool.query<{ device: string }>(
      `SELECT device FROM device_exports WHERE user_id = $1 ORDER BY device`,
      [user],
    );
    return r.rows.map((row) => row.device);
  }

  async setAccountEmail(user: string, email: string | null, now: Date) {
    if (!email) {
      await this.pool.query(`DELETE FROM accounts WHERE user_id = $1`, [user]);
      return;
    }
    await this.pool.query(
      `INSERT INTO accounts (user_id, email, updated_at) VALUES ($1, $2, $3)
       ON CONFLICT (user_id) DO UPDATE SET email = excluded.email, updated_at = excluded.updated_at`,
      [user, email, now],
    );
  }

  async accountEmail(user: string) {
    const r = await this.pool.query<{ email: string }>(`SELECT email FROM accounts WHERE user_id = $1`, [user]);
    return r.rows[0]?.email ?? null;
  }

  async bump(key: string, bucket: string, cap: number) {
    if (cap <= 0) return null;
    const r = await this.pool.query<{ count: number }>(
      `INSERT INTO counters (key, bucket, count) VALUES ($1, $2, 1)
       ON CONFLICT (key, bucket) DO UPDATE SET count = counters.count + 1 WHERE counters.count < $3
       RETURNING count`,
      [key, bucket, cap],
    );
    return r.rows[0]?.count ?? null;
  }

  // One statement, so the deletes and the version bump land together.
  async deleteAccount(user: string) {
    await this.pool.query(
      `WITH e AS (DELETE FROM device_exports WHERE user_id = $1),
            p AS (DELETE FROM pair_codes WHERE user_id = $1),
            c AS (DELETE FROM counters WHERE key = ANY($2::text[])),
            a AS (DELETE FROM accounts WHERE user_id = $1)
       INSERT INTO token_versions (user_id, version) VALUES ($1, 1)
       ON CONFLICT (user_id) DO UPDATE SET version = token_versions.version + 1`,
      [user, userCounterKeys(user)],
    );
  }

  async tokenVersion(user: string) {
    const r = await this.pool.query<{ version: number }>(`SELECT version FROM token_versions WHERE user_id = $1`, [user]);
    return r.rows[0]?.version ?? 0;
  }

  async listContent(): Promise<ContentEntry[]> {
    const r = await this.pool.query<ContentRow>(
      `SELECT path, sha256, size, content_type, NULL AS body, NULL AS blob_path, updated_at
       FROM content_files ORDER BY path COLLATE "C"`,
    );
    return r.rows.map((row) => {
      const { path, sha256, size, contentType, updated } = fromRow(row);
      return { path, sha256, size, contentType, updated };
    });
  }

  async getContent(path: string) {
    const r = await this.pool.query<ContentRow>(`SELECT ${CONTENT_COLUMNS} FROM content_files WHERE path = $1`, [path]);
    return r.rows[0] ? fromRow(r.rows[0]) : null;
  }

  async putContent(f: ContentFile) {
    const client = await this.pool.connect();
    try {
      await client.query("BEGIN");
      const old = await client.query<ContentRow>(
        `SELECT ${CONTENT_COLUMNS} FROM content_files WHERE path = $1 FOR UPDATE`,
        [f.path],
      );
      const course = f.path.split("/")[0];
      await client.query(
        `INSERT INTO courses (id, updated_at) VALUES ($1, $2)
         ON CONFLICT (id) DO UPDATE SET updated_at = excluded.updated_at`,
        [course, f.updated],
      );
      await client.query(
        `INSERT INTO content_files (path, course, sha256, size, content_type, body, blob_path, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
         ON CONFLICT (path) DO UPDATE SET sha256 = excluded.sha256, size = excluded.size,
           content_type = excluded.content_type, body = excluded.body, blob_path = excluded.blob_path,
           updated_at = excluded.updated_at`,
        [f.path, course, f.sha256, f.size, f.contentType, f.body, f.blobPath, f.updated],
      );
      await client.query("COMMIT");
      return old.rows[0] ? fromRow(old.rows[0]) : null;
    } catch (err) {
      await client.query("ROLLBACK");
      throw err;
    } finally {
      client.release();
    }
  }

  async deleteContent(path: string) {
    const r = await this.pool.query<ContentRow>(
      `DELETE FROM content_files WHERE path = $1 RETURNING ${CONTENT_COLUMNS}`,
      [path],
    );
    return r.rows[0] ? fromRow(r.rows[0]) : null;
  }

  async blobInUse(blobPath: string) {
    const r = await this.pool.query(`SELECT 1 FROM content_files WHERE blob_path = $1 LIMIT 1`, [blobPath]);
    return (r.rowCount ?? 0) > 0;
  }
}

const CONTENT_COLUMNS = "path, sha256, size, content_type, body, blob_path, updated_at";

interface ContentRow {
  path: string;
  sha256: string;
  size: string | number; // bigint comes back as a string
  content_type: string;
  body: string | null;
  blob_path: string | null;
  updated_at: Date;
}

function fromRow(row: ContentRow): ContentFile {
  return {
    path: row.path,
    sha256: row.sha256,
    size: Number(row.size),
    contentType: row.content_type,
    body: row.body,
    blobPath: row.blob_path,
    updated: row.updated_at.toISOString(),
  };
}
