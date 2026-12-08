import type { ComponentProps } from "react";
import styles from "./index.module.css";

type MainProps = ComponentProps<"main">;

export function Main({ children, ...props }: MainProps) {
	return (
		<main className={styles.Main} {...props}>
			{children}
		</main>
	);
}
