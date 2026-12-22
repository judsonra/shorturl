import { defineConfig, devices } from "@playwright/test";
import { defineBddConfig } from "playwright-bdd";
const testDir = defineBddConfig({
  featuresRoot: "../features",
  features: "../features/gui/*.feature",
  steps: "e2e/*.ts",
});
const profiles = [
  "Desktop Chrome",
  "Desktop Firefox",
  "Desktop Safari",
  "Pixel 7",
  "iPhone 13",
  "iPad Mini",
];
export default defineConfig({
  testDir,
  workers: 2,
  reporter: [
    ["list"],
    ["html", { open: "never" }],
    ["junit", { outputFile: "test-results/results.xml" }],
  ],
  use: {
    baseURL: process.env.TEST_BASE,
    trace: "retain-on-failure",
    video: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: (process.env.FULL_BROWSER === "1"
    ? profiles
    : [profiles[0], profiles[3]]
  ).map((p, i) => ({ name: i === 0 ? "chromium" : p, use: { ...devices[p] } })),
});
