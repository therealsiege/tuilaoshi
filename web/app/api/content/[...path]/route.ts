import { blobNotLinked } from "@/lib/blob";
import { config } from "@/lib/config";
import { blobPathFor, checkContentPath, contentHeaders, contentSession, decodeText, sha256 } from "@/lib/content";
import { getBlobStore, getStore } from "@/lib/deps";
import { HttpError, readBytes, route } from "@/lib/http";
import type { ContentFile } from "@/lib/store";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

type Ctx = { params: Promise<{ path: string[] }> };

// GET (Bearer, allow-listed) -> the file's bytes, with its type and
// X-Content-SHA256. Text comes from the database; binary is streamed from
// the blob store, never redirected to it.
export const GET = route(async (req: Request, ctx: Ctx) => {
  await contentSession(req);
  const { path } = checkContentPath((await ctx.params).path);
  const file = await getStore().getContent(path);
  if (!file) throw new HttpError(404, "no such content file");
  const headers = contentHeaders(file.contentType, file.sha256, file.size);
  if (req.headers.get("if-none-match") === headers.ETag) return new Response(null, { status: 304, headers: { ETag: headers.ETag } });
  if (file.body !== null) return new Response(file.body, { headers });
  const blob = getBlobStore();
  if (!blob) throw blobNotLinked();
  const stream = await blob.get(file.blobPath as string);
  if (!stream) throw new HttpError(502, "the blob store has lost this file; publish it again");
  return new Response(stream, { headers });
});

// PUT (Bearer, allow-listed) raw bytes, with X-Content-SHA256 the hex
// SHA-256 of them -> {path, sha256, size, contentType, updated}. The type
// is the extension's, whatever the request says.
export const PUT = route(async (req: Request, ctx: Ctx) => {
  await contentSession(req);
  const { path, contentType, text } = checkContentPath((await ctx.params).path);
  const claimed = req.headers.get("x-content-sha256")?.trim().toLowerCase() ?? "";
  if (!/^[0-9a-f]{64}$/.test(claimed)) throw new HttpError(400, "X-Content-SHA256 must be the body's hex SHA-256");
  const blob = text ? null : getBlobStore();
  if (!text && !blob) throw blobNotLinked();
  const data = await readBytes(req, config.contentMaxBytes());
  const hash = sha256(data);
  if (hash !== claimed) throw new HttpError(400, "the body's SHA-256 doesn't match X-Content-SHA256");
  const file: ContentFile = {
    path,
    sha256: hash,
    size: data.byteLength,
    contentType,
    body: text ? decodeText(path, data) : null,
    blobPath: text ? null : blobPathFor(hash, path),
    updated: new Date().toISOString(),
  };
  if (blob && file.blobPath) await blob.put(file.blobPath, data, contentType);
  const old = await getStore().putContent(file);
  await dropBlob(old);
  return Response.json({ path, sha256: hash, size: file.size, contentType, updated: file.updated });
});

// DELETE (Bearer, allow-listed) -> {path, deleted}
export const DELETE = route(async (req: Request, ctx: Ctx) => {
  await contentSession(req);
  const { path } = checkContentPath((await ctx.params).path);
  const old = await getStore().deleteContent(path);
  await dropBlob(old);
  return Response.json({ path, deleted: old !== null });
});

// dropBlob deletes a replaced or deleted file's blob once nothing uses it.
async function dropBlob(old: ContentFile | null): Promise<void> {
  if (!old?.blobPath || (await getStore().blobInUse(old.blobPath))) return;
  const blob = getBlobStore();
  if (blob) await blob.del(old.blobPath);
}
