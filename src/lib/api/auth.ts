import z from "zod";
import { User } from "$lib/system";
import { getSessionToken } from "$lib/session";
import { Api } from ".";

export const Invite = z.object({
	code: z.string(),
	expires_at: z.string(),
});
export type Invite = z.infer<typeof Invite>;

const AuthResponse = z.object({
	user: User,
	session_token: z.string(),
});
export type AuthResponse = z.infer<typeof AuthResponse>;

export type RegisterInput = {
	invite_code: string;
	first_name: string;
	last_name: string;
	consent: boolean;
};

const jsonHeaders = (): Record<string, string> => ({
	"Content-Type": "application/json",
});

export class AuthApi extends Api {
	async validateInvite(code: string): Promise<void> {
		await this.request("/api/invites/validate", {
			method: "POST",
			headers: jsonHeaders(),
			body: JSON.stringify({ code }),
		});
	}

	async register(input: RegisterInput): Promise<AuthResponse> {
		return this.requestJson("/api/register", {
			method: "POST",
			headers: jsonHeaders(),
			body: JSON.stringify(input),
		}).then((data) => AuthResponse.parse(data));
	}

	async login(lastName: string, memberId: number): Promise<AuthResponse> {
		return this.requestJson("/api/auth/member/login", {
			method: "POST",
			headers: jsonHeaders(),
			body: JSON.stringify({ last_name: lastName, member_id: memberId }),
		}).then((data) => AuthResponse.parse(data));
	}

	async me(): Promise<User> {
		return this.requestJson("/api/auth/member/me", {
			headers: { Authorization: `Bearer ${getSessionToken() ?? ""}` },
		}).then((data) => User.parse(data));
	}

	async logout(): Promise<void> {
		const token = getSessionToken();
		if (token === null) return;
		await this.request("/api/auth/member/logout", {
			method: "POST",
			headers: { Authorization: `Bearer ${token}` },
		});
	}
}
