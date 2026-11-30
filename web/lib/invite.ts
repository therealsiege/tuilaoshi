import { config } from "./config";
import { getStore } from "./deps";
import { HttpError } from "./http";
import { authenticate, type Session } from "./session";

// Anyone with an Apple ID may sign in, sync and pair a Mac. Claude (and the
// course content) is for invited accounts: those on ALLOW_LIST by Apple id,
// or by the verified email recorded at sign-in. It is checked on each
// request, since a token outlives a change to the list.

export const NOT_INVITED = "Claude features are for invited accounts";

export async function invited(user: string): Promise<boolean> {
  const list = config.allowList();
  if (list.includes(user.toLowerCase())) return true;
  const email = await getStore().accountEmail(user);
  return email !== null && list.includes(email.toLowerCase());
}

// invitedSession is authenticate, then a 403 for an account not invited.
export async function invitedSession(req: Request, refusal = NOT_INVITED): Promise<Session> {
  const session = await authenticate(req);
  if (!(await invited(session.user))) throw new HttpError(403, refusal);
  return session;
}
