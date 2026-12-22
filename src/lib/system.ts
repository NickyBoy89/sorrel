import z from "zod";

export const EnrollmentStatus = z.enum(["active", "paused"]);
export type EnrollmentStatus = z.infer<typeof EnrollmentStatus>;

export const User = z.object({
  id: z.number(),
  display_name: z.string(),
  first_name: z.string().default(""),
  last_name: z.string().default(""),
  is_admin: z.boolean().default(false),
  enrollment_status: EnrollmentStatus.default("active"),
});
export type User = z.infer<typeof User>;

export type MemberDetails = {
	first_name: string;
	last_name: string;
	consent: boolean;
};
