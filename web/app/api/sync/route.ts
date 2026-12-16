import { getStore } from "@/lib/deps";
import { route } from "@/lib/http";
import { authenticate } from "@/lib/session";
import { countSync } from "@/lib/sync";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

// GET (Bearer) -> {devices: [{device, updated, files}], mine}: every other
// device's export, and when this device's own was last written (null if
// never). A device that didn't write that one, such as a reinstalled phone,
// reads it with GET /api/sync/:device before replacing it.
export const GET = route(async (req) => {
  const { user, device } = await authenticate(req);
  await countSync(user);
  const all = await getStore().listExports(user);
  const mine = all.find((e) => e.device === device)?.updated ?? null;
  return Response.json({ devices: all.filter((e) => e.device !== device), mine });
});
