import { defineConfig, devices } from '@playwright/test';

const port = Number(process.env['WEB_PORT'] ?? 5173);

export default defineConfig({
	testDir: './e2e',
	fullyParallel: false,
	forbidOnly: !!process.env['CI'],
	retries: 0,
	use: {
		baseURL: `http://localhost:${port}`,
		trace: 'retain-on-failure',
	},
	projects: [
		{ name: 'chromium', use: { ...devices['Desktop Chrome'] } },
	],
	webServer: {
		command: `bun run dev --port ${port} --strictPort`,
		url: `http://localhost:${port}`,
		reuseExistingServer: !process.env['CI'],
		timeout: 30_000,
	},
});
