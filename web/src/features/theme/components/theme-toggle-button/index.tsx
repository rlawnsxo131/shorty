import { Moon, Sun } from "lucide-react";
import { useEffect, useState } from "react";
import { IconButton } from "#/components/icon-button";
import { THEME_KEY, THEME_VALUE } from "../../model";
import { ThemeUsecase } from "../../usecase";

export function ThemeToggleButton() {
	const [theme, setTheme] = useState(ThemeUsecase.getResolvedTheme());

	const handleToggle = () => {
		const nextTheme =
			ThemeUsecase.getResolvedTheme() === THEME_VALUE.dark
				? THEME_VALUE.light
				: THEME_VALUE.dark;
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

	return (
		<IconButton onClick={handleToggle}>
			{theme === "light" ? <Sun /> : <Moon />}
		</IconButton>
	);
}
