import { randomInt } from "node:crypto";
import { config, utcHour } from "@/lib/config";
import { getStore } from "@/lib/deps";
import { HttpError, route } from "@/lib/http";
import { authenticate } from "@/lib/session";
import { pairKey } from "@/lib/store";

export const runtime = "nodejs";

const PAIR_MINUTES = 10;

// POST (Bearer) -> {code, expiresAt}: a 6-digit code another device can claim once.
// Each account gets PAIR_PER_HOUR codes an hour.
export const POST = route(async (req) => {
  const { user, device } = await authenticate(req);
  const now = new Date();
  const store = getStore();
  const cap = config.pairPerHour();
  if ((await store.bump(pairKey(user), utcHour(now), cap)) === null) {
    throw new HttpError(429, `too many pairing codes: ${cap} an hour; try again later`);
  }
  const expiresAt = new Date(now.getTime() + PAIR_MINUTES * 60_000);
  for (let i = 0; i < 8; i++) {
    const code = String(randomInt(0, 1_000_000)).padStart(6, "0");
    if (await store.createPairing(code, user, device, expiresAt, now)) {
      return Response.json({ code, expiresAt: expiresAt.toISOString() });
    }
  }
  throw new HttpError(503, "could not make a pairing code; try again");
});
