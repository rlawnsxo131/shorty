import { CircleUser, GripVertical } from "lucide-react";
import type { ComponentProps } from "react";
import { IconButton } from "#/components/icon-button";
import { useAuthenticatedLayoutAction } from "../context";
import styles from "./index.module.css";

type HeaderProps = ComponentProps<"header">;

export function Header({ children, ...props }: HeaderProps) {
	const { toggleSidebar } = useAuthenticatedLayoutAction();

	return (
		<header className={styles.Header} {...props}>
			<button
				type="button"
				className={styles["sidebar-trigger"]}
				onClick={toggleSidebar}
			>
				<GripVertical />
			</button>
			<IconButton className={styles.user}>
				<CircleUser />
			</IconButton>
			{children}
		</header>
	);
}
