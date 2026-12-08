import type { ComponentProps } from "react";
import styles from "./index.module.css";

type HeaderProps = ComponentProps<"header">;

export function Header({ children, ...props }: HeaderProps) {
	return (
		<header className={styles.Header} {...props}>
			{children}
		</header>
	);
}
