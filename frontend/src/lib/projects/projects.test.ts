import { describe, expect, test } from "vitest";
import { createApiClient } from "../api/client";
import { staleMessage } from "../api/errors";
import { type Project, Projects, toInput } from "./projects.svelte";

/** Builds a project for the fake server. */
function makeProject(overrides: Partial<Project> = {}): Project {
    return {
        id: "p1",
        name: "Website",
        description: "",
        status: "active",
        colorIndex: 1,
        createdAt: "2026-12-14T00:00:00Z",
        updatedAt: "2026-12-14T00:00:00Z",
        ...overrides,
    };
}

/** One request the fake server received. */
type Call = { method: string; path: string; body: unknown };

/** A reply to a request: a status and a JSON body. */
type Reply = { status: number; body?: unknown };

/** Builds a store whose API client talks to a fake server that answers through `reply`. */
function makeProjects(reply: (call: Call) => Reply) {
    const calls: Call[] = [];

    const fakeFetch: typeof fetch = async (input) => {
        const request = input as Request;
        const text = await request.text();
        const call = {
            method: request.method,
            path: new URL(request.url).pathname,
            body: text === "" ? undefined : JSON.parse(text),
        };

        calls.push(call);

        const answer = reply(call);

        return new Response(
            answer.body === undefined ? null : JSON.stringify(answer.body),
            {
                status: answer.status,
                headers: { "Content-Type": "application/json" },
            },
        );
    };

    return {
        projects: new Projects(createApiClient("http://api.test", fakeFetch)),
        calls,
    };
}

describe("Projects", () => {
    test("loads the projects of a workspace and splits them by status", async () => {
        const { projects, calls } = makeProjects(() => ({
            status: 200,
            body: [
                makeProject(),
                makeProject({ id: "p2", name: "Old", status: "archived" }),
            ],
        }));

        await projects.load("w1");

        expect(calls[0]).toMatchObject({
            method: "GET",
            path: "/workspaces/w1/projects",
        });
        expect(projects.state).toBe("ready");
        expect(projects.active.map((p) => p.id)).toEqual(["p1"]);
        expect(projects.archived.map((p) => p.id)).toEqual(["p2"]);
        expect(projects.byId.get("p2")?.name).toBe("Old");
    });

    test("shows the message of a failed load", async () => {
        const { projects } = makeProjects(() => ({
            status: 500,
            body: { message: "Broken." },
        }));

        await projects.load("w1");

        expect(projects.state).toBe("failed");
        expect(projects.message).toBe("Broken.");
    });

    test("creates a project and reads the list again", async () => {
        const list = [makeProject()];
        const { projects, calls } = makeProjects((call) => {
            if (call.method === "POST") {
                list.push(makeProject({ id: "p2", name: "App" }));

                return { status: 201, body: list[1] };
            }

            return { status: 200, body: list };
        });

        await projects.load("w1");
        const answer = await projects.create({ name: "App" });

        expect(answer.ok).toBe(true);
        expect(calls.find((call) => call.method === "POST")?.body).toEqual({
            name: "App",
        });
        expect(projects.items.map((p) => p.id)).toEqual(["p1", "p2"]);
    });

    test("sends the updatedAt back unchanged as expectedUpdatedAt", async () => {
        const project = makeProject({
            updatedAt: "2026-12-14T08:30:15.123456Z",
        });
        const { projects, calls } = makeProjects((call) =>
            call.method === "PUT"
                ? { status: 200, body: project }
                : { status: 200, body: [project] },
        );

        await projects.load("w1");
        await projects.update(project.id, {
            ...toInput(project),
            name: "Renamed",
        });

        const put = calls.find((call) => call.method === "PUT");

        expect(put?.path).toBe("/workspaces/w1/projects/p1");
        expect(put?.body).toMatchObject({
            name: "Renamed",
            expectedUpdatedAt: "2026-12-14T08:30:15.123456Z",
        });
    });

    test("a 409 reloads the list and says it was changed elsewhere", async () => {
        const stale = makeProject();
        let list = [stale];
        const { projects, calls } = makeProjects((call) => {
            if (call.method === "PUT") {
                list = [
                    makeProject({
                        name: "Changed by someone",
                        updatedAt: "2026-12-14T09:00:00Z",
                    }),
                ];

                return {
                    status: 409,
                    body: { message: "The project changed." },
                };
            }

            return { status: 200, body: list };
        });

        await projects.load("w1");
        const answer = await projects.update(stale.id, toInput(stale));

        expect(answer).toEqual({ ok: false, message: staleMessage });
        expect(calls.filter((call) => call.method === "GET")).toHaveLength(2);
        expect(projects.items[0]?.name).toBe("Changed by someone");
    });

    test("another failure keeps the server's own message", async () => {
        const project = makeProject();
        const { projects } = makeProjects((call) =>
            call.method === "PUT"
                ? {
                      status: 400,
                      body: { message: "The end is before the start." },
                  }
                : { status: 200, body: [project] },
        );

        await projects.load("w1");

        expect(await projects.update(project.id, toInput(project))).toEqual({
            ok: false,
            message: "The end is before the start.",
            status: 400,
        });
    });

    test("deletes a project and drops it from the list", async () => {
        const { projects, calls } = makeProjects((call) =>
            call.method === "DELETE"
                ? { status: 204 }
                : {
                      status: 200,
                      body: [makeProject(), makeProject({ id: "p2" })],
                  },
        );

        await projects.load("w1");
        const answer = await projects.delete("p1");

        expect(answer.ok).toBe(true);
        expect(calls.find((call) => call.method === "DELETE")?.path).toBe(
            "/workspaces/w1/projects/p1",
        );
        expect(projects.items.map((p) => p.id)).toEqual(["p2"]);
    });

    test("an answer that arrives after a reset is dropped", async () => {
        const { projects } = makeProjects(() => ({
            status: 200,
            body: [makeProject()],
        }));

        const loading = projects.load("w1");
        projects.reset();
        await loading;

        expect(projects.items).toEqual([]);
        expect(projects.state).toBe("idle");
    });

    test("reset forgets everything", async () => {
        const { projects } = makeProjects(() => ({
            status: 200,
            body: [makeProject()],
        }));

        await projects.load("w1");
        projects.reset();

        expect(projects.items).toEqual([]);
        expect(projects.state).toBe("idle");
    });
});
