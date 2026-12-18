CREATE TABLE project (
	id text PRIMARY KEY,
	worktree text NOT NULL,
	name text,
	time_created integer NOT NULL,
	time_updated integer NOT NULL,
	sandboxes text NOT NULL DEFAULT '[]'
);
CREATE TABLE project_directory (
	project_id text NOT NULL,
	directory text NOT NULL,
	time_created integer NOT NULL,
	PRIMARY KEY (project_id, directory)
);
CREATE TABLE session_v2 (
	id text PRIMARY KEY,
	project_id text NOT NULL,
	parent_id text,
	fork_session_id text,
	fork_boundary text,
	slug text NOT NULL,
	directory text NOT NULL,
	title text,
	version text NOT NULL DEFAULT 'v2',
	time_created integer NOT NULL,
	time_updated integer NOT NULL
);
CREATE TABLE session_message (
	id text PRIMARY KEY,
	session_id text NOT NULL,
	type text NOT NULL,
	seq integer NOT NULL,
	time_created integer NOT NULL,
	time_updated integer NOT NULL,
	data text NOT NULL
);
CREATE TABLE session_part (
	message_id text NOT NULL,
	session_id text NOT NULL,
	ordinal integer NOT NULL,
	type text NOT NULL,
	time_created integer NOT NULL,
	time_updated integer NOT NULL,
	data text NOT NULL,
	PRIMARY KEY (message_id, ordinal)
);

INSERT INTO project (id, worktree, name, time_created, time_updated) VALUES
	('proj_northwind', '__DEMO__/northwind-api', NULL, 1, 1),
	('proj_lumen', '__DEMO__/lumen-web', NULL, 1, 1),
	('proj_atlas', '__DEMO__/atlas-cli', NULL, 1, 1),
	('proj_harbor', '__DEMO__/harbor-docs', NULL, 1, 1);

INSERT INTO project_directory (project_id, directory, time_created) VALUES
	('proj_northwind', '__DEMO__/northwind-api', 1),
	('proj_lumen', '__DEMO__/lumen-web', 1),
	('proj_atlas', '__DEMO__/atlas-cli', 1),
	('proj_harbor', '__DEMO__/harbor-docs', 1);

INSERT INTO session_v2 (id, project_id, parent_id, fork_session_id, fork_boundary, slug, directory, title, time_created, time_updated) VALUES
	('ses_7a6e02d1f4bc', 'proj_northwind', NULL, NULL, NULL, 'bump-go-toolchain', '__DEMO__/northwind-api', 'Bump Go to 1.27 and fix lint', 21, 21),
	('ses_9d1e4c7a0b36', 'proj_northwind', NULL, NULL, NULL, 'auth-rate-limit', '__DEMO__/northwind-api', 'Add rate limiting to auth endpoints', 205, 205),
	('ses_9d1e4c8f5a02', 'proj_northwind', 'ses_9d1e4c7a0b36', NULL, NULL, 'explore-middleware', '__DEMO__/northwind-api', 'Explore middleware stack (@explore)', 199, 199),
	('ses_9d1e4d31c7f8', 'proj_northwind', NULL, 'ses_9d1e4c7a0b36', '{"type":"before","messageID":"msg_a3"}', 'rate-limit-redis', '__DEMO__/northwind-api', 'Rate limit: redis backend', 150, 150),
	('ses_2c4b8f0a9e15', 'proj_northwind', NULL, NULL, NULL, 'flaky-webhook-test', '__DEMO__/northwind-api', 'Fix flaky webhook retry test', 320, 320),
	('ses_2c4b8fa71d02', 'proj_northwind', 'ses_2c4b8f0a9e15', NULL, NULL, 'trace-retry-backoff', '__DEMO__/northwind-api', 'Trace retry backoff (@explore)', 301, 301),
	('ses_4e90b7c2a1d6', 'proj_northwind', NULL, NULL, NULL, 'remove-new-checkout', '__DEMO__/northwind-api', 'Remove the new_checkout flag', 1500, 1500),
	('ses_5b1f9e2c7a04', 'proj_lumen', NULL, NULL, NULL, 'tailwind-settings', '__DEMO__/lumen-web', 'Migrate settings page to Tailwind v4', 96, 96),
	('ses_5b1f9ea0d112', 'proj_lumen', 'ses_5b1f9e2c7a04', NULL, NULL, 'find-css-modules', '__DEMO__/lumen-web', 'Find css module imports (@explore)', 92, 92),
	('ses_8f02a6c4d9e1', 'proj_lumen', NULL, NULL, NULL, 'dark-mode-flash', '__DEMO__/lumen-web', 'Dark mode toggle flashes on load', 245, 245),
	('ses_e03c6a8d5b19', 'proj_atlas', NULL, NULL, NULL, 'status-json', '__DEMO__/atlas-cli', 'Add --json output to status command', 70, 70),
	('ses_b8d27f4e0c63', 'proj_harbor', NULL, NULL, NULL, 'deploy-guide', '__DEMO__/harbor-docs', 'Rewrite deployment guide', 180, 180);

INSERT INTO session_message (id, session_id, type, seq, time_created, time_updated, data) VALUES
	('msg_c1', 'ses_7a6e02d1f4bc', 'user', 1, 22, 22, '{"text":"bump the toolchain to go 1.27 and fix whatever lint breaks"}'),
	('msg_c2', 'ses_7a6e02d1f4bc', 'assistant', 2, 19, 19, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[{"type":"text","text":"go.mod and mise.toml now target 1.27. golangci-lint reports 3 unused params in handlers/billing.go."}]}'),
	('msg_c3', 'ses_7a6e02d1f4bc', 'assistant', 3, 14, 14, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Renamed the params to _ and reran lint. Clean."}]}'),
	('msg_c4', 'ses_7a6e02d1f4bc', 'assistant', 4, 6, 6, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"go vet is clean and go test ./... passes with 412 tests. Ready for review."}]}'),
	('msg_a1', 'ses_9d1e4c7a0b36', 'user', 1, 205, 205, '{"text":"add rate limiting to /auth/login and /auth/reset, 10 requests per minute per IP"}'),
	('msg_a2', 'ses_9d1e4c7a0b36', 'assistant', 2, 203, 203, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Reading the router first to see what sits in front of those handlers."}]}'),
	('msg_t1', 'ses_9d1e4c7a0b36', 'assistant', 3, 199, 199, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"tool","name":"bash"}]}'),
	('msg_a3', 'ses_9d1e4c7a0b36', 'assistant', 4, 196, 196, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Login and reset are mounted without any limiter. Adding a token bucket middleware and applying it to both routes."}]}'),
	('msg_a4', 'ses_9d1e4c7a0b36', 'user', 5, 174, 174, '{"text":"default of 10 is fine but make it configurable through the environment"}'),
	('msg_a5', 'ses_9d1e4c7a0b36', 'assistant', 6, 171, 171, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Added AUTH_RATE_LIMIT_PER_MIN with a default of 10. Wired in router.go."}]}'),
	('msg_a6', 'ses_9d1e4c7a0b36', 'user', 7, 12, 12, '{"text":"also send Retry-After on 429 responses"}'),
	('msg_a7', 'ses_9d1e4c7a0b36', 'assistant', 8, 9, 9, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Retry-After is computed from the bucket refill time. The auth_test.go suite covers the header."}]}'),
	('msg_s1', 'ses_9d1e4c8f5a02', 'assistant', 1, 198, 198, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[{"type":"text","text":"Mounts: /auth/* behind withAuth, /api/* behind withTenant. No rate limiter in the chain."}]}'),
	('msg_s2', 'ses_9d1e4c8f5a02', 'assistant', 2, 192, 192, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[{"type":"text","text":"internal/cache already has a Redis client. Reusable for counters."}]}'),
	('msg_f1', 'ses_9d1e4d31c7f8', 'user', 1, 150, 150, '{"text":"same limiter but keep the counters in redis so it works across replicas"}'),
	('msg_f2', 'ses_9d1e4d31c7f8', 'assistant', 2, 147, 147, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Done. ratelimit.NewRedis increments with a Lua script that sets the expiry in the same call. Fails open when Redis is unreachable and logs a warning."}]}'),
	('msg_f3', 'ses_9d1e4d31c7f8', 'user', 3, 64, 64, '{"text":"fail closed for /auth/reset, keep login fail open"}'),
	('msg_f4', 'ses_9d1e4d31c7f8', 'assistant', 4, 61, 61, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"reset now fails closed with 503. Added a test with a dead Redis address."}]}'),
	('msg_b1', 'ses_2c4b8f0a9e15', 'user', 1, 320, 320, '{"text":"the stripe webhook retry test fails about 1 in 10 runs, look into it"}'),
	('msg_bs1', 'ses_2c4b8fa71d02', 'assistant', 1, 300, 300, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[{"type":"text","text":"backoff.go:41 adds up to 20 percent jitter from math/rand. Nothing seeds it in tests."}]}'),
	('msg_bs2', 'ses_2c4b8fa71d02', 'assistant', 2, 296, 296, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[{"type":"text","text":"The test asserts on the third attempt, and that timing moves with the jitter."}]}'),
	('msg_b3', 'ses_2c4b8f0a9e15', 'assistant', 2, 293, 293, '{"model":{"id":"claude-opus-5"},"content":[{"type":"text","text":"Switching the test to the fake clock so the jitter becomes deterministic."}]}'),
	('msg_b4', 'ses_2c4b8f0a9e15', 'user', 3, 280, 280, '{"text":"does the fake clock also cover the jitter"}'),
	('msg_b5', 'ses_2c4b8f0a9e15', 'assistant', 4, 277, 277, '{"model":{"id":"claude-opus-5"},"content":[{"type":"text","text":"Yes. The jitter source is injected and pinned to zero in the test."}]}'),
	('msg_b6', 'ses_2c4b8f0a9e15', 'assistant', 5, 251, 251, '{"model":{"id":"claude-opus-5"},"content":[{"type":"text","text":"200 of 200 runs pass now. Removed the real sleep as well."}]}'),
	('msg_d1', 'ses_4e90b7c2a1d6', 'user', 1, 1500, 1500, '{"text":"remove the new_checkout flag and its branches"}'),
	('msg_d2', 'ses_4e90b7c2a1d6', 'assistant', 2, 1494, 1494, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Removed the flag from 9 files. Two tests depended on it, both updated."}]}'),
	('msg_l1', 'ses_5b1f9e2c7a04', 'user', 1, 96, 96, '{"text":"move the settings page off css modules and onto tailwind v4"}'),
	('msg_l2', 'ses_5b1f9e2c7a04', 'assistant', 2, 93, 93, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Converted SettingsForm and SettingsNav. Same breakpoints, three custom utilities dropped."}]}'),
	('msg_l3', 'ses_5b1f9e2c7a04', 'assistant', 3, 41, 41, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Visual diff shows a 2px shift on the nav separator. Switched margin to gap-0.5 and it matches."}]}'),
	('msg_ls1', 'ses_5b1f9ea0d112', 'assistant', 1, 91, 91, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[{"type":"text","text":"14 files import *.module.css. Nine of them live under components/settings."}]}'),
	('msg_l4', 'ses_8f02a6c4d9e1', 'user', 1, 245, 245, '{"text":"dark mode toggle flashes light on first paint"}'),
	('msg_l5', 'ses_8f02a6c4d9e1', 'assistant', 2, 239, 239, '{"model":{"id":"claude-opus-5"},"content":[{"type":"text","text":"The theme is read in useEffect, after hydration. Moved the read into an inline script in head."}]}'),
	('msg_e1', 'ses_e03c6a8d5b19', 'user', 1, 70, 70, '{"text":"add a --json flag to atlas status with the same fields as the table"}'),
	('msg_e2', 'ses_e03c6a8d5b19', 'assistant', 2, 68, 68, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"Added a StatusReport struct with json tags. The table renders from the same struct now."}]}'),
	('msg_e3', 'ses_e03c6a8d5b19', 'assistant', 3, 52, 52, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"text","text":"--json works. Exit code stays 0 when degraded and becomes 2 when down."}]}'),
	('msg_h1', 'ses_b8d27f4e0c63', 'user', 1, 180, 180, '{"text":"rewrite the deployment guide for the new helm chart, keep it short"}'),
	('msg_h2', 'ses_b8d27f4e0c63', 'assistant', 2, 176, 176, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[{"type":"text","text":"Draft ready: prerequisites, install, upgrade, rollback. 140 lines, down from 410."}]}');

UPDATE session_v2 SET
	time_created = (CAST(strftime('%s','now') AS INTEGER) - time_created * 60) * 1000,
	time_updated = (CAST(strftime('%s','now') AS INTEGER) - time_updated * 60) * 1000;

UPDATE session_message SET
	time_created = (CAST(strftime('%s','now') AS INTEGER) - time_created * 60) * 1000,
	time_updated = (CAST(strftime('%s','now') AS INTEGER) - time_updated * 60) * 1000;
