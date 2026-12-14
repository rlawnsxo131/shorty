import { THEME_KEY, THEME_VALUE, type Theme } from "../model";

function getResolvedTheme(): Theme {
	const saved = localStorage.getItem(THEME_KEY);

	if (saved === "light" || saved === "dark") {
		return saved;
	}

	return window.matchMedia("(prefers-color-scheme: dark)").matches
		? "dark"
		: "light";
}

export class ThemeUsecase {
	private constructor() {}

	public static getResolvedTheme() {
		return getResolvedTheme();
	}

	public static getNextTheme() {
		return getResolvedTheme() === THEME_VALUE.dark
			? THEME_VALUE.light
			: THEME_VALUE.dark;
	}

	public static applyTheme(theme: Theme, persist = false): void {
		const root = document.documentElement;
		root.classList.remove("light", "dark");
		root.classList.add(theme);
		if (persist) {
			localStorage.setItem(THEME_KEY, theme);
		}
	}

	public static init() {
		const resolvedTheme = getResolvedTheme();
		document.documentElement.classList.add(resolvedTheme);
	}
}
