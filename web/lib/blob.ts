import { BlobNotFoundError, del, get, put } from "@vercel/blob";
import { HttpError } from "./http";

// Binary course content (audio, pictures) lives in Vercel Blob. Blobs are
// never handed out by URL: the content routes stream them through, after
// checking the caller, so a private store is what keeps them private.

export interface BlobStore {
  put(pathname: string, data: Uint8Array, contentType: string): Promise<void>;
  // get returns the blob's bytes as a stream, or null when it is missing.
  get(pathname: string): Promise<ReadableStream<Uint8Array> | null>;
  del(pathname: string): Promise<void>;
}

// blobAccess is the store's access: "private" unless BLOB_ACCESS says
// "public" (a store made public can't take private blobs).
function blobAccess(): "private" | "public" {
  const a = process.env.BLOB_ACCESS?.trim() || "private";
  if (a !== "private" && a !== "public") throw new HttpError(500, 'server misconfigured: BLOB_ACCESS must be "private" or "public"');
  return a;
}

// vercelBlob is the store linked to the project, or null until it is
// (Vercel sets BLOB_READ_WRITE_TOKEN when a Blob store is linked).
export function vercelBlob(): BlobStore | null {
  const token = process.env.BLOB_READ_WRITE_TOKEN?.trim();
  if (!token) return null;
  const access = blobAccess();
  return {
    async put(pathname, data, contentType) {
      await put(pathname, Buffer.from(data), {
        access,
        token,
        contentType,
        addRandomSuffix: false,
        allowOverwrite: true,
      });
    },
    async get(pathname) {
      const r = await get(pathname, { access, token });
      return r && r.statusCode === 200 ? r.stream : null;
    },
    async del(pathname) {
      try {
        await del(pathname, { token });
      } catch (err) {
        if (!(err instanceof BlobNotFoundError)) throw err;
      }
    },
  };
}

export function blobNotLinked(): HttpError {
  return new HttpError(503, "blob store not linked: link a Vercel Blob store to the project (it sets BLOB_READ_WRITE_TOKEN)");
}
