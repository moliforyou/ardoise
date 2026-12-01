import { describe, expect, test } from 'bun:test';
import { formatCents } from './utils';

describe('formatCents', () => {
	test('formats cents as dollars', () => {
		expect(formatCents(0)).toBe('$0.00');
		expect(formatCents(500)).toBe('$5.00');
		expect(formatCents(123456)).toBe('$1,234.56');
	});

	test('keeps the minus sign on a negative balance', () => {
		expect(formatCents(-500)).toBe('-$5.00');
	});
});
