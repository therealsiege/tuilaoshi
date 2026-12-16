import { createHash } from "node:crypto";
import { beforeEach, describe, expect, it } from "vitest";
import { DELETE, GET, PUT } from "@/app/api/content/[...path]/route";
import { GET as MANIFEST } from "@/app/api/content/manifest/route";
import type { BlobStore } from "@/lib/blob";
import { contentKind } from "@/lib/content";
import { setDepsForTests } from "@/lib/deps";
import { jsonRequest, setupTestEnv, tokenFor } from "./helpers";

// Synthetic fixtures only: the real course is copyrighted.
const env = setupTestEnv({ ALLOW_LIST: "owner.1, Owner@Example.com" });

class FakeBlob implements BlobStore {
  files = new Map<string, Uint8Array>();
  async put(pathname: string, data: Uint8Array) {
    this.files.set(pathname, new Uint8Array(data));
  }
  async get(pathname: string) {
    const data = this.files.get(pathname);
    return data ? new ReadableStream<Uint8Array>({ start: (c) => (c.enqueue(data), c.close()) }) : null;
  }
  async del(pathname: string) {
    this.files.delete(pathname);
  }
}

let blob: FakeBlob;
beforeEach(() => {
  blob = new FakeBlob();
  setDepsForTests({ store: env.store(), blob });
});

const hex = (data: Uint8Array | string) => createHash("sha256").update(data).digest("hex");
const ctx = (path: string) => ({ params: Promise.resolve({ path: path.split("/") }) });

async function put(path: string, data: Uint8Array | string, opts: { user?: string; hash?: string } = {}) {
  const req = new Request(`http://localhost/api/content/${path}`, {
    method: "PUT",
    headers: {
      authorization: `Bearer ${await tokenFor(opts.user ?? "owner.1", "mac")}`,
      "x-content-sha256": opts.hash ?? hex(data),
      "content-type": "application/octet-stream",
    },
    body: data as BodyInit,
  });
  return PUT(req, ctx(path));
}
const get = async (path: string, user = "owner.1", headers: Record<string, string> = {}) =>
  GET(jsonRequest(`/api/content/${path}`, "GET", undefined, await tokenFor(user, "iphone"), headers), ctx(path));
const manifest = async (user = "owner.1") => MANIFEST(jsonRequest("/api/content/manifest", "GET", undefined, await tokenFor(user, "iphone")));
const del = async (path: string, user = "owner.1") =>
  DELETE(jsonRequest(`/api/content/${path}`, "DELETE", undefined, await tokenFor(user, "mac")), ctx(path));

const PAGE = "---\ntype: vocabulary\n---\n# Test course\n\n| 词 | cí | word |\n";
const AUDIO = new Uint8Array([0x49, 0x44, 0x33, 0x04, 0x00, 0xff, 0xfe, 0x01]);

describe("content", () => {
  it("gives text back byte for byte, its byte-order mark included", async () => {
    const data = new TextEncoder().encode("\uFEFF1\r\n00:00:01,000 --> 00:00:02,000\r\n你好\r\n");
    expect((await put("test-course/episodes/e1/zh.srt", data)).status).toBe(200);

    const got = await get("test-course/episodes/e1/zh.srt");
    const body = new Uint8Array(await got.arrayBuffer());
    expect(got.headers.get("content-length")).toBe(String(body.byteLength));
    expect(hex(body)).toBe(hex(data));
  });

  it("refuses an extension that only names a property of every object", () => {
    expect(contentKind("test-course/notes.constructor")).toBeNull();
  });

  it("stores text in the database and lists it with its hash", async () => {
    const res = await put("test-course/vocabulary/l01.md", PAGE);
    expect(res.status).toBe(200);
    const size = new TextEncoder().encode(PAGE).byteLength;
    expect(await res.json()).toMatchObject({ path: "test-course/vocabulary/l01.md", sha256: hex(PAGE), size });

    const m = await (await manifest()).json();
    expect(m.files).toEqual([
      { path: "test-course/vocabulary/l01.md", sha256: hex(PAGE), size, contentType: "text/markdown; charset=utf-8", updated: expect.any(String) },
    ]);

    const got = await get("test-course/vocabulary/l01.md");
    expect(got.status).toBe(200);
    expect(got.headers.get("content-type")).toBe("text/markdown; charset=utf-8");
    expect(got.headers.get("x-content-sha256")).toBe(hex(PAGE));
    expect(got.headers.get("cache-control")).toBe("private, no-store");
    expect(await got.text()).toBe(PAGE);
    expect(blob.files.size).toBe(0);

    const again = await get("test-course/vocabulary/l01.md", "owner.1", { "if-none-match": `"${hex(PAGE)}"` });
    expect(again.status).toBe(304);
  });

  it("streams binary from the blob store, and drops a replaced blob", async () => {
    expect((await put("test-course/episodes/ic1-l01-1/audio.mp3", AUDIO)).status).toBe(200);
    expect(blob.files.size).toBe(1);
    const got = await get("test-course/episodes/ic1-l01-1/audio.mp3");
    expect(got.status).toBe(200);
    expect(got.headers.get("content-type")).toBe("audio/mpeg");
    expect(new Uint8Array(await got.arrayBuffer())).toEqual(AUDIO);

    const next = new Uint8Array([...AUDIO, 0x02]);
    await put("test-course/episodes/ic1-l01-1/audio.mp3", next);
    expect([...blob.files.keys()]).toEqual([`content/${hex(next)}.mp3`]);
    expect((await (await del("test-course/episodes/ic1-l01-1/audio.mp3")).json()).deleted).toBe(true);
    expect(blob.files.size).toBe(0);
    expect((await get("test-course/episodes/ic1-l01-1/audio.mp3")).status).toBe(404);
    expect((await (await manifest()).json()).files).toEqual([]);
  });

  it("keeps a blob two files share until neither uses it", async () => {
    await put("test-course/a/one.mp3", AUDIO);
    await put("test-course/b/two.mp3", AUDIO);
    await del("test-course/a/one.mp3");
    expect(blob.files.size).toBe(1);
    expect((await get("test-course/b/two.mp3")).status).toBe(200);
  });

  it("answers 503 for binary until a blob store is linked, but still takes text", async () => {
    setDepsForTests({ store: env.store(), blob: null });
    const res = await put("test-course/episodes/x/audio.mp3", AUDIO);
    expect(res.status).toBe(503);
    expect((await res.json()).error).toMatch(/^blob store not linked/);
    expect((await put("test-course/episodes/x/zh.srt", "1\n00:00:00,000 --> 00:00:01,000\n你好\n")).status).toBe(200);
  });

  it("refuses accounts off the allow list, and requests without a session", async () => {
    await put("test-course/vocabulary/l01.md", PAGE);
    for (const res of [
      await manifest("stranger.9"),
      await get("test-course/vocabulary/l01.md", "stranger.9"),
      await put("test-course/vocabulary/l02.md", PAGE, { user: "stranger.9" }),
      await del("test-course/vocabulary/l01.md", "stranger.9"),
    ]) {
      expect(res.status).toBe(403);
    }
    expect((await MANIFEST(jsonRequest("/api/content/manifest", "GET"))).status).toBe(401);
    const forged = jsonRequest("/api/content/manifest", "GET", undefined, "not-a-token");
    expect((await MANIFEST(forged)).status).toBe(401);
    expect((await (await manifest()).json()).files).toHaveLength(1);
  });

  it("admits an account by the verified email it signed in with", async () => {
    expect((await manifest("apple.2")).status).toBe(403);
    await env.store().setAccountEmail("apple.2", "owner@example.com", new Date());
    expect((await manifest("apple.2")).status).toBe(200);
  });

  it("checks the hash, the text and the size", async () => {
    expect((await put("test-course/l.md", PAGE, { hash: hex("other") })).status).toBe(400);
    expect((await put("test-course/l.md", PAGE, { hash: "abc" })).status).toBe(400);
    expect((await put("test-course/l.md", new Uint8Array([0xc3, 0x28]))).status).toBe(400);
    expect((await put("test-course/l.md", "a\u0000b")).status).toBe(400);
    process.env.CONTENT_MAX_BYTES = "10";
    expect((await put("test-course/l.md", "x".repeat(20))).status).toBe(413);
    expect((await (await manifest()).json()).files).toEqual([]);
  });

  it.each([
    "l01.md",
    "../l01.md",
    "test-course/../l01.md",
    "test-course/.hidden.md",
    ".git/config.md",
    "test-course/l01.exe",
    "test-course/l01",
    "manifest/l01.md",
    "a/b/c/d/e/f/g/h/i.md",
  ])("refuses the path %j", async (path) => {
    const res = await put(path, PAGE);
    expect(res.status).toBe(400);
    expect((await res.json()).error).toMatch(/path/);
  });

  it("knows each kind of file a course holds", () => {
    expect(contentKind("c/episodes/e/pinyin.srt")).toEqual({ contentType: "application/x-subrip; charset=utf-8", text: true });
    expect(contentKind("c/episodes/e/title.txt")?.text).toBe(true);
    expect(contentKind("c/pictures/p.JPG")).toEqual({ contentType: "image/jpeg", text: false });
    expect(contentKind("c/a.m4a")?.text).toBe(false);
  });
});
