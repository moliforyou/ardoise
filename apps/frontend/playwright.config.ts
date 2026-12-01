import { defineConfig, devices } from '@playwright/test';

const port = Number(process.env['WEB_PORT'] ?? 5173);
const externalURL = process.env['WEB_URL'];

export default defineConfig({
	testDir: './e2e',
	fullyParallel: false,
	forbidOnly: !!process.env['CI'],
	retries: 0,
	use: {
		baseURL: externalURL ?? `http://127.0.0.1:${port}`,
		trace: 'retain-on-failure',
	},
	projects: [
		{ name: 'chromium', use: { ...devices['Desktop Chrome'] } },
	],
	webServer: externalURL
		? undefined
		: {
				command: `bun run dev --host 127.0.0.1 --port ${port} --strictPort`,
				url: `http://127.0.0.1:${port}`,
				reuseExistingServer: !process.env['CI'],
				timeout: 30_000,
			},
});
