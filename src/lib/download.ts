export const sanitizeFilename = (name: string, extension: string): string => {
	const slug = name
		.trim()
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, "-")
		.replace(/^-+|-+$/g, "");
	return `${slug || "recipe"}${extension}`;
};

export const downloadBlob = (blob: Blob, filename: string): void => {
	const url = URL.createObjectURL(blob);
	const link = document.createElement("a");
	link.href = url;
	link.download = filename;
	document.body.appendChild(link);
	link.click();
	link.remove();
	window.setTimeout(() => URL.revokeObjectURL(url), 0);
};

export const downloadText = (
	text: string,
	filename: string,
	type = "application/json",
): void => {
	downloadBlob(new Blob([text], { type }), filename);
};
