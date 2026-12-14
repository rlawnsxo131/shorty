import { createContext, useEffect, useState } from "react";
import { THEME_KEY, THEME_VALUE, type Theme } from "../model";
import { ThemeUsecase } from "../usecase";

// @TODO 여기 작업중이었음
const StateContext = createContext<{ theme: Theme } | null>(null);
const ActionContext = createContext<{ toggleTheme: () => void } | null>(null);

export function ThemeProvider() {
	const [theme, setTheme] = useState(ThemeUsecase.getResolvedTheme());

	const toggleTheme = () => {
		const nextTheme = ThemeUsecase.getNextTheme();
		setTheme(nextTheme);
		ThemeUsecase.applyTheme(nextTheme, true);
	};

	useEffect(() => {
		const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");

		const handleSystemChange = (e: MediaQueryListEvent) => {
			if (!localStorage.getItem(THEME_KEY)) {
				const nextTheme = e.matches ? THEME_VALUE.dark : THEME_VALUE.light;
				ThemeUsecase.applyTheme(nextTheme);
				setTheme(nextTheme);
			}
		};

		mediaQuery.addEventListener("change", handleSystemChange);
		return () => mediaQuery.removeEventListener("change", handleSystemChange);
	}, []);
}
