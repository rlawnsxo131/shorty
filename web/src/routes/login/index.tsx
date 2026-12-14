import { createFileRoute } from "@tanstack/react-router";
import { Button } from "#/components/button";
import styles from "./index.module.css";

export const Route = createFileRoute("/login/")({
	component: RouteComponent,
	beforeLoad: ({ context }) => {
		// if (context.auth.isAuthenticated) {
		//   throw redirect({ to: '/' })
		// }
	},
});

function RouteComponent() {
	return (
		<div className={styles.Login}>
			<form className={styles.form}>
				<input />
				<input />
				<Button>로그인</Button>
			</form>
		</div>
	);
}
