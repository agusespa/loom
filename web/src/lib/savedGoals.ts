import type { Goals } from './api.ts';

// The goals as last loaded, shown at launch by Goals and Profile while they ask the server for the latest.
const SAVED = 'loom:goals';

export function restoreGoals(): Goals | null {
	try {
		return JSON.parse(localStorage.getItem(SAVED) ?? 'null');
	} catch {
		localStorage.removeItem(SAVED);
		return null;
	}
}

export function saveGoals(goals: Goals) {
	localStorage.setItem(SAVED, JSON.stringify(goals));
}
