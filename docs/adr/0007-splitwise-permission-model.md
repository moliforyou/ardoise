---
status: proposed
date: 2026-12-01
---

# Copy Splitwise's permission model

## Context and problem statement

Any logged-in user can update or delete any expense, delete any group, and read any group's expenses by its ID. The application layer receives the caller's ID but ignores it. The owner wants ardoise to behave like Splitwise. This record writes Splitwise's rules down with their sources so the code and the tests can follow one table.

## Splitwise's rules

| Action | Who may do it in Splitwise | Source |
| --- | --- | --- |
| View an expense | Anyone involved in the expense, or any member of the group it belongs to. | [Why can other people edit or delete expenses that I add?][edit] |
| Create an expense in a group | Any group member. | [Can I set a "group admin"…?][admin] |
| Create an expense outside a group | Either friend. Only the people involved can see or change it. | [Why can other people edit or delete expenses that I add?][edit] |
| Edit an expense, including who paid | Anyone involved in the expense, or any member of its group. The creator has no extra rights. | [edit], [admin] |
| Delete an expense | Same as edit. | [edit], [privacy] |
| Restore a deleted expense | Anyone who was on the expense, from the activity feed. | [How can I restore a deleted expense?][restore] |
| Rename a group | Any member. Splitwise has no group admin. | [admin] |
| Delete a group | Any member. It deletes the group for everyone. | [How do I delete or undelete a group?][group-delete] |
| Restore a deleted group | Any member. It restores the group with its expenses and payments. | [group-delete] |
| Add a member | Any member. | [admin] |
| Remove a member, or leave | Any member, and only when that member's balance in the group is 0. | [How do I remove a person from a group?][remove] |
| Record a payment | Either side of the payment. A payment is an expense record, so the edit and delete rules above apply. | [remove], [Splitwise API][api] |

Splitwise justifies the open edit and delete rules with history. Staff say every change is kept in the activity feed, and a wrong delete is undone "in one tap" ([edit], [restore]). Requests for admin-only editing were declined ([admin]).

[edit]: https://feedback.splitwise.com/knowledgebase/articles/89944-why-can-other-people-edit-or-delete-expenses-that-
[admin]: https://feedback.splitwise.com/knowledgebase/articles/264547-can-i-set-a-group-admin-or-set-different-permis
[privacy]: https://www.splitwise.com/privacy
[restore]: https://feedback.splitwise.com/knowledgebase/articles/298437-how-do-i-restore-un-delete-an-expense
[group-delete]: https://feedback.splitwise.com/knowledgebase/articles/193457-how-do-i-restore-un-delete-a-deleted-group
[remove]: https://feedback.splitwise.com/knowledgebase/articles/386282-why-can-t-i-remove-a-group-member-with-a-non-zero
[api]: https://dev.splitwise.com/

## What ardoise lacks

- **History.** Ardoise has no activity feed. The audit log was removed in commit `5fbd069`.
- **Soft delete.** `ExpenseRepository.Delete` and `GroupRepository.Delete` run `DELETE FROM`, so a deleted expense or group is gone.
- **Restore.** No restore endpoint exists.
- **Membership checks.** `ListExpensesByGroup`, `UpdateExpense`, `DeleteExpense`, and `DeleteGroup` do not look at the caller.

Ardoise already matches Splitwise in two places. A member with a non-zero balance cannot be removed, and a settlement is stored as an expense.

## Considered options

1. Copy the table and add the history Splitwise relies on: soft delete, restore, and an activity feed.
2. Copy the table for view, create, and edit. Keep delete stricter until history exists: an expense can be deleted only by its payer, and a group can be deleted only when every balance in it is 0.
3. Copy the table as written, without history.

## Decision outcome

Pending the owner's choice.
