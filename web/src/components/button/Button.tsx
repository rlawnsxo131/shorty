import classNames from "classnames";
import type { ComponentProps } from "react";
import styles from "./Button.module.css";

type ButtonProps = ComponentProps<"button"> & {
	size?: "sm" | "md" | "lg";
};

export function Button({
	children,
	className,
	type = "button",
	size = "md",
	...props
}: ButtonProps) {
	return (
		<button
			type={type}
			className={classNames(styles.Button, className)}
			data-size={size}
			{...props}
		>
			{children}
		</button>
	);
}
