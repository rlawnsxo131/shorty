import { Link } from "@tanstack/react-router";
import { ChartColumn, Link as LinkIcon, Moon } from "lucide-react";
import type { ComponentProps } from "react";
import { IconButton } from "#/components/icon-button";
import { useRootLayoutState } from "../context";
import styles from "./index.module.css";

export type SidebarProps = ComponentProps<"aside">;

export function Sidebar({ children, ...props }: SidebarProps) {
	const { sidebarCollapsed } = useRootLayoutState();

	return (
		<aside
			className={styles.Sidebar}
			{...props}
			data-collapsed={sidebarCollapsed}
		>
			{/* @TODO 여기 작업중이었음 */}
			<div className={styles.brand} data-collapsed={sidebarCollapsed}>
				<Link className={styles.logo} to="/">
					{sidebarCollapsed ? "Sh" : "Shorty"}
				</Link>
			</div>
			<div className={styles["sidebar-content"]}>
				{/* 여기에 nav ul 로 링크 */}
				<ul>
					<li>
						<Link to="/link">
							<LinkIcon />
							<span data-collapsed={sidebarCollapsed}>링크</span>
						</Link>
					</li>
					<li>
						<Link to="/">
							<ChartColumn />
							<span data-collapsed={sidebarCollapsed}>통계</span>
						</Link>
					</li>
				</ul>
				{children}
			</div>
			<div className={styles.footer}>
				<IconButton>
					<Moon />
				</IconButton>
			</div>
		</aside>
	);
}
