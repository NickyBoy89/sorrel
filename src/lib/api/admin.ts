import z from "zod";
import { EnrollmentStatus, User } from "$lib/system";
import { getSessionToken } from "$lib/session";
import { Api } from ".";
import { Invite } from "./auth";

export type AddUserInput = {
	first_name: string;
	last_name: string;
	consent: boolean;
};

const adminHeaders = (): Record<string, string> => {
	const token = getSessionToken();
	if (token === null) {
		throw new Error("Please sign in to continue.");
	}
	return {
		"Content-Type": "application/json",
		Authorization: `Bearer ${token}`,
	};
};

export class AdminApi extends Api {
	async createInvite(): Promise<Invite> {
		return this.requestJson("/api/admin/invites", {
			method: "POST",
			headers: adminHeaders(),
		}).then((data) => Invite.parse(data));
	}

	async listInvites(): Promise<Array<Invite>> {
		return this.requestJson("/api/admin/invites", {
			headers: { Authorization: `Bearer ${getSessionToken() ?? ""}` },
		}).then((data) => z.array(Invite).parse(data));
	}

	async listUsers(): Promise<Array<User>> {
		return this.requestJson("/api/admin/users", {
			headers: { Authorization: `Bearer ${getSessionToken() ?? ""}` },
		}).then((data) => z.array(User).parse(data));
	}

	async addUser(input: AddUserInput): Promise<User> {
		return this.requestJson("/api/admin/users", {
			method: "POST",
			headers: adminHeaders(),
			body: JSON.stringify(input),
		}).then((data) => User.parse(data));
	}

	async setUserStatus(userId: number, status: EnrollmentStatus): Promise<User> {
		return this.requestJson(`/api/admin/users/${userId}/status`, {
			method: "PATCH",
			headers: adminHeaders(),
			body: JSON.stringify({ status }),
		}).then((data) => User.parse(data));
	}
}
