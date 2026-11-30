import { allowed, verifiedEmail, verifyAppleToken } from "@/lib/apple";
import { checkDevice, config } from "@/lib/config";
import { getStore } from "@/lib/deps";
import { HttpError, onlyKeys, readJson, route } from "@/lib/http";
import { issueToken } from "@/lib/session";

export const runtime = "nodejs";

// POST {identityToken, device} -> {token, user, device, expiresAt, claude}
// Any Apple account may sign in. claude says whether it is invited (on
// ALLOW_LIST), which the Claude and content routes check on each request.
export const POST = route(async (req) => {
  const body = await readJson(req, 16_384);
  onlyKeys(body, ["identityToken", "device"]);
  const { identityToken } = body;
  if (typeof identityToken !== "string" || !identityToken || identityToken.length > 8192) {
    throw new HttpError(400, "identityToken must be Apple's identity token string");
  }
  const device = checkDevice(body.device);
  const claims = await verifyAppleToken(identityToken);
  const user = claims.sub as string;
  const invited = allowed(claims);
  // A paired device's token names only the user, so remember the verified
  // email when the list names it; anyone else's email is never kept.
  const email = verifiedEmail(claims);
  const listed = email !== null && config.allowList().includes(email);
  await getStore().setAccountEmail(user, listed ? email : null, new Date());
  const { token, expiresAt } = await issueToken({ user, device });
  return Response.json({ token, user, device, expiresAt, claude: invited });
});
