import { createHash } from "node:crypto";
import { config } from "./config";
import { getStore } from "./deps";
import { HttpError } from "./http";
import { authenticate, type Session } from "./session";

// Course content: the files of wiki/private/courses (made by cmd/ingest),
// by their path there, the course's folder first:
//   integrated-chinese/vocabulary/l01.md, .../episodes/<id>/zh.srt, .../audio.mp3
// The content is the learner's own copyrighted library, so every content
// route needs a session whose account is on ALLOW_LIST, checked on each
// request (a token outlives an allow-list change). Text is kept in the
// database; binary goes to Vercel Blob and is streamed back through here.

const SEGMENT = "[A-Za-z0-9_][A-Za-z0-9._-]{0,99}";
const PATH = new RegExp(`^(?:${SEGMENT}/){1,7}${SEGMENT}$`);
const MAX_PATH = 255;

// The kinds of file a course holds, by extension (cmd/ingest publishes
// the same list: internal/remote/content.go).
const TEXT: Record<string, string> = {
  md: "text/markdown; charset=utf-8",
  srt: "application/x-subrip; charset=utf-8",
  vtt: "text/vtt; charset=utf-8",
  txt: "text/plain; charset=utf-8",
  yaml: "application/yaml; charset=utf-8",
  json: "application/json; charset=utf-8",
};
const BINARY: Record<string, string> = {
  mp3: "audio/mpeg",
  m4a: "audio/mp4",
  aac: "audio/aac",
  wav: "audio/wav",
  ogg: "audio/ogg",
  jpg: "image/jpeg",
  jpeg: "image/jpeg",
  png: "image/png",
  webp: "image/webp",
  gif: "image/gif",
};

export interface ContentKind {
  contentType: string;
  text: boolean;
}

// contentKind says what a path holds, or null when it isn't a content path:
// relative, two to eight plain segments (no "..", "." or hidden parts), a
// known extension, and not under the manifest route's name.
export function contentKind(path: string): ContentKind | null {
  if (path.length > MAX_PATH || !PATH.test(path) || path.startsWith("manifest/")) return null;
  const ext = path.slice(path.lastIndexOf(".") + 1).toLowerCase();
  if (ext in TEXT) return { contentType: TEXT[ext], text: true };
  if (ext in BINARY) return { contentType: BINARY[ext], text: false };
  return null;
}

// checkContentPath joins a catch-all route's segments and checks them.
export function checkContentPath(segments: string[] | undefined): { path: string } & ContentKind {
  const path = (segments ?? []).join("/");
  const kind = contentKind(path);
  if (!kind) {
    throw new HttpError(400, `bad content path "${path.slice(0, 80)}": a course folder, then plain names ending in a known extension`);
  }
  return { path, ...kind };
}

// contentSession admits a signed-in account on the allow list, by its
// Apple id or the verified email it signed in with; others get a 403.
export async function contentSession(req: Request): Promise<Session> {
  const session = await authenticate(req);
  const list = config.allowList();
  if (list.includes(session.user.toLowerCase())) return session;
  const email = await getStore().accountEmail(session.user);
  if (email && list.includes(email.toLowerCase())) return session;
  throw new HttpError(403, "this account may not read or write the course content");
}

export const sha256 = (data: Uint8Array) => createHash("sha256").update(data).digest("hex");

// blobPathFor names a binary file in the blob store by its hash, so a
// changed file never reads back stale from the CDN.
export function blobPathFor(hash: string, path: string): string {
  return `content/${hash}.${path.slice(path.lastIndexOf(".") + 1).toLowerCase()}`;
}

// decodeText reads an upload as UTF-8 text, refusing anything else.
export function decodeText(path: string, data: Uint8Array): string {
  let text: string;
  try {
    text = new TextDecoder("utf-8", { fatal: true }).decode(data);
  } catch {
    throw new HttpError(400, `"${path}" is not UTF-8 text`);
  }
  if (text.includes("\u0000")) throw new HttpError(400, `"${path}" holds a NUL character`);
  return text;
}

export const contentHeaders = (contentType: string, hash: string, size: number) => ({
  "Content-Type": contentType,
  "Content-Length": String(size),
  ETag: `"${hash}"`,
  "X-Content-SHA256": hash,
  "Cache-Control": "private, no-store",
});
