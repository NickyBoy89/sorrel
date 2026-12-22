const SESSION_TOKEN_KEY = "sessionToken";

const storage = (): Storage | null => (typeof window === "undefined" ? null : window.localStorage);

export const getSessionToken = (): string | null => storage()?.getItem(SESSION_TOKEN_KEY) ?? null;

export const getStoredMemberId = (): number | null => {
	const raw = storage()?.getItem("userId");
	if (raw == null) return null;
	const parsed = Number.parseInt(raw);
	return Number.isNaN(parsed) ? null : parsed;
};

export const setSession = (token: string, memberId: number): void => {
	const store = storage();
	if (store === null) return;
	store.setItem(SESSION_TOKEN_KEY, token);
	store.setItem("userId", memberId.toString());
};

export const clearSession = (): void => {
	const store = storage();
	if (store === null) return;
	store.removeItem(SESSION_TOKEN_KEY);
	store.removeItem("userId");
};

export const hasSession = (): boolean => getSessionToken() !== null && getStoredMemberId() !== null;
