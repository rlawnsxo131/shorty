import type { ComponentProps } from "react";
import styles from "./index.module.css";

type WorkspaceProps = ComponentProps<"div">;

export function Workspace({ children, ...props }: WorkspaceProps) {
	return (
		<div className={styles.Workspace} {...props}>
			{children}
		</div>
	);
}
