import { Link } from "@tanstack/react-router";
import { BoxesLinked, ChartColumn, Link as LinkIcon } from "lucide-react";
import type { ComponentProps } from "react";
import { ThemeToggleButton } from "#/features/theme/components/theme-toggle-button";
import { useAuthenticatedLayoutState } from "../context";
import styles from "./index.module.css";

export type SidebarProps = ComponentProps<"aside">;

export function Sidebar({ ...props }: SidebarProps) {
	const { sidebarCollapsed } = useAuthenticatedLayoutState();

	return (
		<aside
			className={styles.Sidebar}
			{...props}
			data-collapsed={sidebarCollapsed}
		>
			<div className={styles.brand} data-collapsed={sidebarCollapsed}>
				<Link className={styles.logo} to="/">
					<BoxesLinked />
				</Link>
			</div>
			<div className={styles["sidebar-content"]}>
				<ul>
					<li>
						<Link to="/link" activeProps={{ className: styles["active-link"] }}>
							<LinkIcon />
							<span data-collapsed={sidebarCollapsed}>링크</span>
						</Link>
					</li>
					<li>
						<Link
							to="/stats"
							activeProps={{ className: styles["active-link"] }}
						>
							<ChartColumn />
							<span data-collapsed={sidebarCollapsed}>통계</span>
						</Link>
					</li>
				</ul>
			</div>
			<div className={styles.footer}>
				<ThemeToggleButton />
			</div>
		</aside>
	);
}
