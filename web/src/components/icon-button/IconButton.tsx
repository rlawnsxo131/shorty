import classNames from "classnames";
import type { ComponentProps } from "react";
import styles from "./IconButton.module.css";

type IconButtonProps = ComponentProps<"button">;

export function IconButton({
	children,
	className,
	type = "button",
	...props
}: IconButtonProps) {
	return (
		<button
			type={type}
			className={classNames(styles.IconButton, className)}
			{...props}
		>
			{children}
		</button>
	);
}
