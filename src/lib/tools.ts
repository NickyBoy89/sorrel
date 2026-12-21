export const toJsDate = (dateString: string): Date => {
	const [year, monthNumber, day] = dateString.split("T")[0].split("-");
	return new Date(
		Number.parseInt(year),
		Number.parseInt(monthNumber) - 1,
		Number.parseInt(day),
	);
};

export const errorMessage = (error: unknown): string =>
	error instanceof Error ? error.message : String(error);

export const toDateInputValue = (date: Date): string => {
	const year = date.getFullYear();
	const month = `${date.getMonth() + 1}`.padStart(2, "0");
	const day = `${date.getDate()}`.padStart(2, "0");
	return `${year}-${month}-${day}`;
};

export const formatMenuDate = (date: Date): string =>
	`${date.getDate()} ${new Intl.DateTimeFormat("en-US", { month: "long" }).format(date)} ${date.getFullYear()}`;
