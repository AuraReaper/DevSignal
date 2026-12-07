import { logger, schedules, wait } from "@trigger.dev/sdk";

export const collectHackerNewsArticles = schedules.task({
  id: "collect-hacker-news-articles",
  // Every hour
  cron: "0 * * * *",
  // Set an optional maxDuration to prevent tasks from running indefinitely
  maxDuration: 300, // Stop executing after 300 secs (5 mins) of compute
  run: async () => {
    const response = await fetch(
      "http://localhost:8080/collect/hacker-news-articles",
      { method: "POST" }
    );

    if (!response.ok) {
       throw new Error("Hacker News collection failed");
    }

    return await response.json();
  },
});
