import classNames from "classnames";
import type { ComponentProps } from "react";
import styles from "./index.module.css";

type RootProps = ComponentProps<"div">;

export function Root({ children, className, ...props }: RootProps) {
	return (
		<div className={classNames(styles.Root, className)} {...props}>
			{children}
		</div>
	);
}
