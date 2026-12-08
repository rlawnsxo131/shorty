import { Link } from "@tanstack/react-router";
import { type ComponentProps, useState } from "react";
import { Button } from "#/components/button/Button";
import styles from "./index.module.css";

export type SidebarProps = ComponentProps<"aside">;

export function Sidebar({ children, ...props }: SidebarProps) {
	const [collapsed, setCollapsed] = useState(false);

	return (
		<aside className={styles.Sidebar} {...props} data-collapsed={collapsed}>
			{/* 여기 작업중이었음 */}
			<div className={styles.brand}>
				<Link className={styles.logo} to="/">
					Shorty
				</Link>
			</div>
			<div className={styles["sidebar-content"]}>
				{/* 여기에 nav ul 로 링크 */}
				<ul>
					<li>1234567</li>
				</ul>
				{children}
			</div>

			{/* 이 트리거를 이쁘게 만들자 */}
			<Button
				className={styles["sidebar-trigger"]}
				onClick={() => setCollapsed((prev) => !prev)}
			>
				click
			</Button>
		</aside>
	);
}
