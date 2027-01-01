import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { Avatar, avatarProblem, maxAvatarBytes } from "./avatar.svelte";

/** Builds an avatar store whose client talks to a fake server that answers with `status`. */
function makeAvatar(status: (method: string) => number) {
    const methods: string[] = [];
    const fakeFetch: typeof fetch = async (input) => {
        const request = input as Request;
        methods.push(request.method);
        const code = status(request.method);

        return code === 200
            ? new Response(new Blob(["png"], { type: "image/png" }), {
                  status: 200,
                  headers: { "Content-Type": "image/png" },
              })
            : new Response(
                  code === 204
                      ? null
                      : JSON.stringify({ message: "No picture." }),
                  {
                      status: code,
                      headers: { "Content-Type": "application/json" },
                  },
              );
    };

    return {
        avatar: new Avatar(createApiClient("http://api.test", fakeFetch)),
        methods,
    };
}

describe("avatarProblem", () => {
    test("takes a small JPEG or PNG and turns away anything else", () => {
        expect(
            avatarProblem(new File(["x"], "me.png", { type: "image/png" })),
        ).toBeNull();
        expect(
            avatarProblem(
                new File(["x"], "me.pdf", { type: "application/pdf" }),
            ),
        ).toMatch(/JPEG or PNG/);
        expect(
            avatarProblem(
                new File([new Uint8Array(maxAvatarBytes + 1)], "me.jpg", {
                    type: "image/jpeg",
                }),
            ),
        ).toMatch(/2 MB/);
    });
});

describe("Avatar", () => {
    test("loads the picture once, and a user without one keeps no URL", async () => {
        const found = makeAvatar(() => 200);
        await found.avatar.load();
        await found.avatar.load();
        expect(found.avatar.url).not.toBeNull();
        expect(found.methods).toEqual(["GET"]);

        const missing = makeAvatar(() => 404);
        await missing.avatar.load();
        expect(missing.avatar.url).toBeNull();
    });

    test("shows an uploaded picture, and forgets it on remove", async () => {
        const { avatar, methods } = makeAvatar(() => 204);

        const uploaded = await avatar.upload(
            new File(["x"], "me.png", { type: "image/png" }),
        );
        expect(uploaded.ok).toBe(true);
        expect(avatar.url).not.toBeNull();

        const removed = await avatar.remove();
        expect(removed.ok).toBe(true);
        expect(avatar.url).toBeNull();
        expect(methods).toEqual(["PUT", "DELETE"]);
    });

    test("reports a refused upload and keeps no picture", async () => {
        const { avatar } = makeAvatar(() => 400);

        const answer = await avatar.upload(
            new File(["x"], "me.png", { type: "image/png" }),
        );
        expect(answer).toMatchObject({ ok: false, message: "No picture." });
        expect(avatar.url).toBeNull();
    });
});
