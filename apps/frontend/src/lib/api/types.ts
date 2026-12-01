// PascalCase fields mirror Go structs that have no json tags.

export interface User {
	ID: string;
	DisplayName: string;
	IsActive: boolean;
}

export interface Group {
	ID: string;
	Name: string;
	Members: string[];
}

export interface FriendBalance {
	FriendID: string;
	NetCents: number; // positive = they owe you, negative = you owe them
}

export interface SettlementSuggestion {
	From: string;
	To: string;
	Amount: number; // cents
}

export interface ExpenseSplit {
	user_id: string;
	amount_cents: number;
}

export interface ExpenseItem {
	id: string;
	group_id?: string;
	description: string;
	total_cents: number;
	payer: string;
	created_at: string;
	splits: ExpenseSplit[];
}

export interface BalancesResponse {
	net_balances: Record<string, number>;
	suggested_settlements: SettlementSuggestion[];
}

export interface Paginated<T> {
	data: T[];
	next_cursor: string;
}

export interface LoginResponse {
	token: string;
}

export interface CreateGroupResponse {
	status: string;
	group_id: string;
}

export interface Invitation {
	ID: string;
	GroupID: string;
	GroupName: string;
	InviterID: string;
	InviteeID: string;
	CreatedAt: string;
}

export type SplitType = 'EQUAL' | 'EXACT' | 'PERCENTAGE' | 'SHARES';

export interface SplitInput {
	user_id: string;
	value?: number;
}
