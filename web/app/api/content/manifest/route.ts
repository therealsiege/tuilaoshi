import { contentSession } from "@/lib/content";
import { getStore } from "@/lib/deps";
import { route } from "@/lib/http";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

// GET (Bearer, allow-listed) -> {files: [{path, sha256, size, contentType, updated}]}
export const GET = route(async (req) => {
  await contentSession(req);
  const files = await getStore().listContent();
  return Response.json({ files }, { headers: { "Cache-Control": "private, no-store" } });
});
