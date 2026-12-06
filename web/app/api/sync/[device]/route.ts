import { checkDevice, config } from "@/lib/config";
import { getStore } from "@/lib/deps";
import { HttpError, onlyKeys, readJson, route } from "@/lib/http";
import { authenticate } from "@/lib/session";
import { checkDeviceRoom, checkFiles, countSync } from "@/lib/sync";

export const runtime = "nodejs";

export const dynamic = "force-dynamic";

// GET (Bearer) -> {device, updated, files}: the device's own last export.
export const GET = route(async (req: Request, ctx: { params: Promise<{ device: string }> }) => {
  const session = await authenticate(req);
  const device = checkDevice((await ctx.params).device);
  if (device !== session.device) throw new HttpError(403, "a device may only read its own export here");
  await countSync(session.user);
  const mine = (await getStore().listExports(session.user)).find((e) => e.device === device);
  if (!mine) throw new HttpError(404, "this device has no export");
  return Response.json(mine);
});

// PUT (Bearer) {files: {path: contents}} -> {device, updated, files: count}
export const PUT = route(async (req: Request, ctx: { params: Promise<{ device: string }> }) => {
  const session = await authenticate(req);
  const device = checkDevice((await ctx.params).device);
  if (device !== session.device) throw new HttpError(403, "a device may only write its own export");
  await countSync(session.user);
  const body = await readJson(req, config.syncMaxBytes());
  onlyKeys(body, ["files"]);
  const files = checkFiles(body.files);
  await checkDeviceRoom(session.user, device);
  const updated = new Date();
  await getStore().putExport(session.user, device, files, updated);
  return Response.json({ device, updated: updated.toISOString(), files: Object.keys(files).length });
});
