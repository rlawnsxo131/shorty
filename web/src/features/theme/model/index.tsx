export const THEME_KEY = "theme";
export const THEME_VALUE = {
	light: "light",
	dark: "dark",
} as const;

export type Theme = keyof typeof THEME_VALUE;
