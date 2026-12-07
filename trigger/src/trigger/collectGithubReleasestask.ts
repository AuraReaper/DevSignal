/// <reference types="node" />

import { logger, schedules, task, wait } from "@trigger.dev/sdk";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";

interface GithubReleasePayload {
  owner: string;
  repo: string;
}

export const collectRepoReleases = task({
  id: "collect-repo-releases",
  maxDuration: 120,
  run: async (payload : GithubReleasePayload) => {
    const url = new URL("http://localhost:8080/collect/github-releases");
    url.searchParams.set("owner", payload.owner);
    url.searchParams.set("repo", payload.repo);

    const response = await fetch(
      url.toString(),
      { method: "POST" }
    );

    if (!response.ok) {
      throw new Error(
        `Failed to fetch release notes for ${payload.owner}/${payload.repo}: ${response.status}`
      );
    }
  }
});

export const collectGithubReleases = schedules.task({
  id: "collect-github-releases",
  // Every hour
  cron: "0 */2 * * *",
  // Set an optional maxDuration to prevent tasks from running indefinitely
  maxDuration: 300, // Stop executing after 300 secs (5 mins) of compute
  run: async () => {
    const configPath = resolve(process.cwd(), "config/repos.json");
    const raw = await readFile(configPath, "utf-8");
    const { repos } = JSON.parse(raw) as { repos: GithubReleasePayload[] };

    const batchHandle = await collectRepoReleases.batchTrigger(
      repos.map((repo) => ({ payload: repo }))
    );
  },
});
