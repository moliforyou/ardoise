import { test, expect } from '@playwright/test';
import {
	uniqueUser,
	register,
	registerViaApi,
	loginViaApi,
	createGroupViaApi,
	addGroupMemberViaApi,
	createGroupExpenseViaApi,
} from './helpers';

test('empty groups page shows no groups message', async ({ page }) => {
	const user = uniqueUser();
	await register(page, user);
	await page.goto('/groups');
	await expect(page.getByText('No groups yet. Create one above.')).toBeVisible({ timeout: 15_000 });
});

test('create group appears in list', async ({ page }) => {
	const user = uniqueUser();
	await register(page, user);
	await page.goto('/groups');
	await expect(page.getByText('No groups yet. Create one above.')).toBeVisible({ timeout: 15_000 });
	await page.getByRole('button', { name: '+ CREATE GROUP' }).click();
	await page.fill('[placeholder="Group name…"]', 'E2E Test Group');
	await page.getByRole('button', { name: 'CREATE' }).click();
	await expect(page.getByText('E2E Test Group')).toBeVisible();
});

test('rename group updates the name', async ({ page }) => {
	const user = uniqueUser();
	await register(page, user);
	await page.goto('/groups');
	await expect(page.getByText('No groups yet. Create one above.')).toBeVisible({ timeout: 15_000 });

	await page.getByRole('button', { name: '+ CREATE GROUP' }).click();
	await page.fill('[placeholder="Group name…"]', 'Old Name');
	await page.getByRole('button', { name: 'CREATE' }).click();
	await expect(page.getByText('Old Name')).toBeVisible();

	await page.getByText('Old Name').first().click();
	await page.waitForURL(/\/groups\/.+/);

	await page.getByRole('button', { name: 'RENAME' }).click();
	await page.fill('[placeholder="New name…"]', 'Renamed Group');
	await page.getByRole('button', { name: 'SAVE' }).click();

	await expect(page.getByText('Renamed Group')).toBeVisible();
});

test('delete group redirects to /groups and removes it from list', async ({ page }) => {
	const user = uniqueUser();
	await register(page, user);
	await page.goto('/groups');
	await expect(page.getByText('No groups yet. Create one above.')).toBeVisible({ timeout: 15_000 });

	await page.getByRole('button', { name: '+ CREATE GROUP' }).click();
	await page.fill('[placeholder="Group name…"]', 'To Be Deleted');
	await page.getByRole('button', { name: 'CREATE' }).click();
	await expect(page.getByText('To Be Deleted')).toBeVisible();

	await page.getByText('To Be Deleted').first().click();
	await page.waitForURL(/\/groups\/.+/);

	page.once('dialog', (dialog) => dialog.accept());
	await page.getByRole('button', { name: 'DELETE' }).click();

	await page.waitForURL('/groups');
	await expect(page).toHaveURL('/groups');
	await expect(page.getByText('To Be Deleted')).not.toBeVisible();
});

test('leave group redirects to /groups', async ({ page }) => {
	const user = uniqueUser();
	await register(page, user);
	await page.goto('/groups');
	await expect(page.getByText('No groups yet. Create one above.')).toBeVisible({ timeout: 15_000 });

	await page.getByRole('button', { name: '+ CREATE GROUP' }).click();
	await page.fill('[placeholder="Group name…"]', 'Group To Leave');
	await page.getByRole('button', { name: 'CREATE' }).click();
	await expect(page.getByText('Group To Leave')).toBeVisible();

	await page.getByText('Group To Leave').first().click();
	await page.waitForURL(/\/groups\/.+/);

	await expect(page.getByRole('button', { name: 'REMOVE' })).not.toBeVisible();

	page.once('dialog', (dialog) => dialog.accept());
	await page.getByRole('button', { name: 'LEAVE' }).click();

	await page.waitForURL('/groups');
	await expect(page).toHaveURL('/groups');
});

test('leave group with outstanding balance shows error', async ({ page }) => {
	const user = uniqueUser();
	const friend = uniqueUser();

	await registerViaApi(friend);
	await register(page, user);
	const token = await loginViaApi(user);
	const groupID = await createGroupViaApi(token, 'Balance Group');
	await addGroupMemberViaApi(token, groupID, friend);
	await createGroupExpenseViaApi(token, groupID, [user.id, friend.id], 2000);

	await page.goto(`/groups/${groupID}`);
	await page.waitForURL(/\/groups\/.+/);
	await expect(page.getByRole('button', { name: 'LEAVE' })).toBeVisible({ timeout: 10_000 });

	page.once('dialog', (dialog) => dialog.accept());
	await page.getByRole('button', { name: 'LEAVE' }).click();

	await expect(page.getByText(/outstanding/i)).toBeVisible({ timeout: 5_000 });
	await expect(page).toHaveURL(/\/groups\/.+/);
});

test('add member via username search', async ({ page }) => {
	const owner = uniqueUser();
	const newMember = uniqueUser();

	await registerViaApi(newMember);
	await register(page, owner);

	await page.goto('/groups');
	await expect(page.getByText('No groups yet. Create one above.')).toBeVisible({ timeout: 15_000 });
	await page.getByRole('button', { name: '+ CREATE GROUP' }).click();
	await page.fill('[placeholder="Group name…"]', 'Member Search Group');
	await page.getByRole('button', { name: 'CREATE' }).click();
	await page.getByText('Member Search Group').first().click();
	await page.waitForURL(/\/groups\/.+/);

	await page.fill('[placeholder="Enter username…"]', newMember.id);
	await page.getByRole('button', { name: '+ ADD' }).click();

	await expect(page.getByRole('alert').getByText(`Invitation sent to ${newMember.id}.`)).toBeVisible();
});

test('balances tab shows net balances and suggested transfers', async ({ page }) => {
	const user = uniqueUser();
	const friend = uniqueUser();
	await registerViaApi(friend);
	await register(page, user);
	const token = await loginViaApi(user);
	const groupID = await createGroupViaApi(token, 'Balance Tab Group');
	await addGroupMemberViaApi(token, groupID, friend);
	await createGroupExpenseViaApi(token, groupID, [user.id, friend.id], 2000);

	await page.goto(`/groups/${groupID}`);
	await page.waitForURL(/\/groups\/.+/);

	await page.getByRole('button', { name: 'balances' }).click();

	await expect(page.getByText('Net Balances')).toBeVisible({ timeout: 10_000 });

	await expect(page.getByText('Suggested Transfers')).toBeVisible();
	await expect(page.getByRole('link', { name: 'SETTLE', exact: true })).toBeVisible();

	await page.getByRole('link', { name: 'SETTLE', exact: true }).click();
	await page.waitForURL(/\/settle/);
	await expect(page.getByLabel('Amount ($)')).toHaveValue('10.00', { timeout: 15_000 });
});
