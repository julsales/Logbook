#!/usr/bin/env node
// Regression check for the inline cleanup script in ci-artifact-cleanup.yml.
// It executes the real YAML block with a mocked GitHub API: no network or extra deps.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

const workflowUrl = new URL("../../.github/workflows/ci-artifact-cleanup.yml", import.meta.url);
const workflow = readFileSync(workflowUrl, "utf8");

function extractScript(yaml) {
  const lines = yaml.split(/\r?\n/);
  const start = lines.findIndex((line) => /^\s*script:\s*\|\s*$/.test(line));
  assert.notEqual(start, -1, "cleanup workflow must contain an inline script block");

  let end = start + 1;
  while (end < lines.length && (lines[end].trim() === "" || /^\s+/.test(lines[end]))) end++;
  const block = lines.slice(start + 1, end).filter((line) => line.trim() !== "");
  const indent = Math.min(...block.map((line) => line.match(/^\s*/)[0].length));
  return block.map((line) => line.slice(indent)).join("\n");
}

const cleanupScript = extractScript(workflow);

function runCleanup({ runs, openPulls = [{ number: 50, head: { ref: "feature/z", repo: { id: 77 } } }], pr, artifactsByRun = {} }) {
  const deleted = [];
  const warnings = [];
  const requests = [];
  const github = {
    async request(route, params = {}) {
      requests.push({ route, params });
      if (route.startsWith("GET /repos/{owner}/{repo}/actions/workflows/")) {
        const page = params.page || 1;
        return { data: { workflow_runs: runs.slice((page - 1) * 100, page * 100) } };
      }
      if (route.startsWith("GET /repos/{owner}/{repo}/actions/runs/")) {
        const page = params.page || 1;
        const artifacts = artifactsByRun[params.run_id] || [];
        return { data: { artifacts: artifacts.slice((page - 1) * 100, page * 100) } };
      }
      if (route.startsWith("GET /repos/{owner}/{repo}/pulls")) {
        return { data: openPulls };
      }
      if (route.startsWith("DELETE /repos/{owner}/{repo}/actions/artifacts/")) {
        deleted.push(params.artifact_id);
        return { data: {} };
      }
      throw new Error(`unexpected GitHub request: ${route}`);
    },
    async paginate(route, params = {}) {
      const items = [];
      for (let page = 1; ; page++) {
        const response = await github.request(route, { ...params, page });
        const batch = response.data.workflow_runs || response.data.artifacts || response.data;
        items.push(...batch);
        if (batch.length < (params.per_page || 30)) return items;
      }
    },
  };
  const context = { repo: { owner: "owner", repo: "repo" }, payload: { pull_request: pr } };
  const core = {
    info: () => {},
    warning: (message) => warnings.push(String(message)),
  };
  const execution = vm.runInNewContext(`(async () => {\n${cleanupScript}\n})()`, {
    github,
    context,
    core,
    console,
  });
  return { execution, deleted, warnings, requests };
}

const pr = {
  number: 42,
  created_at: "2026-10-20T00:00:00Z",
  closed_at: "2026-10-20T02:00:00Z",
  head: { ref: "feature/x", repo: { id: 99 } },
};

const fillerRuns = Array.from({ length: 100 }, (_, index) => ({
  id: 9000 + index,
  event: "pull_request",
  head_branch: `other-${index}`,
  head_repository: { id: 99 },
  created_at: "2026-10-20T00:10:00Z",
  pull_requests: [{ number: 1000 + index }],
}));
const runs = [
  ...fillerRuns,
  { id: 100, event: "pull_request", head_branch: "feature/x", head_repository: { id: 99 }, created_at: "2026-10-20T00:30:00Z", pull_requests: [{ number: 42 }] },
  { id: 101, event: "pull_request", head_branch: "feature/x", head_repository: { id: 99 }, created_at: "2026-10-20T01:00:00Z", pull_requests: [] },
  { id: 102, event: "pull_request", head_branch: "feature/x", head_repository: { id: 99 }, created_at: "2026-10-20T01:10:00Z", pull_requests: [{ number: 43 }] },
  { id: 103, event: "push", head_branch: "feature/x", head_repository: { id: 99 }, created_at: "2026-10-20T01:20:00Z", pull_requests: [] },
  { id: 104, event: "pull_request", head_branch: "feature/x", head_repository: { id: 77 }, created_at: "2026-10-20T01:30:00Z", pull_requests: [] },
  { id: 105, event: "pull_request", head_branch: "feature/x", head_repository: { id: 99 }, created_at: "2026-10-20T03:00:00Z", pull_requests: [] },
  { id: 106, event: "pull_request", head_branch: "feature/y", head_repository: { id: 99 }, created_at: "2026-10-20T01:40:00Z", pull_requests: [] },
  { id: 107, event: "pull_request", head_branch: "feature/x", head_repository: { id: 99 }, created_at: "2026-10-20T01:50:00Z", status: "in_progress", pull_requests: [] },
  { id: 108, event: "pull_request", head_branch: "feature/x-old", head_repository: { id: 99 }, created_at: "2026-10-20T01:45:00Z", pull_requests: [{ number: 42 }, { number: 50 }] },
  { id: 109, event: "pull_request", head_branch: "feature/x", head_repository: { id: 99 }, created_at: "2026-10-19T23:00:00Z", pull_requests: [] },
];
for (const run of runs) run.status ||= "completed";
const expiredPage = Array.from({ length: 100 }, (_, index) => ({ id: 7000 + index, expired: true }));
const artifactsByRun = {
  100: [...expiredPage, { id: 5001, expired: false }],
  101: [{ id: 5002, expired: false }],
  102: [{ id: 6001, expired: false }],
  103: [{ id: 6002, expired: false }],
  104: [{ id: 6003, expired: false }],
  105: [{ id: 6004, expired: false }],
  106: [{ id: 6005, expired: false }],
  107: [{ id: 6006, expired: false }],
  108: [{ id: 6007, expired: false }],
  109: [{ id: 6008, expired: false }],
};

// No branch reuse: exact association plus the bounded branch/time fallback are removed.
{
  const first = runCleanup({ runs, pr, artifactsByRun });
  await first.execution;
  assert.deepEqual(first.deleted.sort((a, b) => a - b), [5001, 5002]);
  assert(first.requests.some(({ route, params }) => route.includes("/actions/workflows/") && params.page === 2), "must paginate CI runs");
  assert(first.requests.some(({ route, params }) => route.includes("/actions/runs/") && params.run_id === 100 && params.page === 2), "must paginate artifacts");
}

// A different fork on the same branch name does not protect this PR's fallback.
{
  const otherFork = runCleanup({
    runs,
    pr,
    artifactsByRun,
    openPulls: [
      { number: 50, head: { ref: "feature/z", repo: { id: 77 } } },
      { number: 51, head: { ref: "feature/x", repo: { id: 77 } } },
    ],
  });
  await otherFork.execution;
  assert.deepEqual(otherFork.deleted.sort((a, b) => a - b), [5001, 5002]);
}

// The exact fork reusing the branch protects fallback runs; exact PR association still goes.
{
  const reuse = runCleanup({
    runs,
    pr,
    artifactsByRun,
    openPulls: [
      { number: 50, head: { ref: "feature/z", repo: { id: 77 } } },
      { number: 51, head: { ref: "feature/x", repo: { id: 99 } } },
    ],
  });
  await reuse.execution;
  assert.deepEqual(reuse.deleted, [5001]);
  assert(reuse.warnings.some((message) => /reused by an open pull request/i.test(message)));
}

console.log("ci artifact cleanup selection: ok");
