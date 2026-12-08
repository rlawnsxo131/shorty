import "./__root.css";
import "./__root.value.css";
import "./__root.theme.css";

import { TanStackDevtools } from "@tanstack/react-devtools";
import type { QueryClient } from "@tanstack/react-query";
import {
	createRootRouteWithContext,
	Link,
	Outlet,
	redirect,
	useLocation,
} from "@tanstack/react-router";
import { TanStackRouterDevtoolsPanel } from "@tanstack/react-router-devtools";
import { isAxiosError } from "axios";
import { useState } from "react";
import { authQueries } from "#/api/tanstack";
import { Button } from "#/components/button/Button";
import styles from "./__root.module.css";
import { RootLayout } from "./components/root-layout";

type RouterContext = {
	queryClient: QueryClient;
};

export const Route = createRootRouteWithContext<RouterContext>()({
	component: RootComponent,
	beforeLoad: async ({ context, location }) => {
		console.log(context.queryClient);
		console.log(location.href);
		// if (location.pathname === "/login") {
		// 	return;
		// }
		// try {
		// 	// 1. 캐시에 유저 정보가 있으면 재사용, 없으면 API(/me 등) 호출
		// 	const user = await context.queryClient.query(authQueries.me());
		// 	// 3. 하위 라우트(loader, component)에서 context.user로 바로 쓸 수 있게 반환
		// 	return { user };
		// } catch (error) {
		// 	// 4. API 에러(401 Unauthorized 등) 발생 시 비로그인으로 간주하고 리다이렉트
		// 	if (isAxiosError(error)) {
		// 		throw redirect({
		// 			to: "/login",
		// 			search: {
		// 				// 로그인 성공 후 원래 가려던 페이지로 돌려보내기 위한 파라미터
		// 				redirect: location.href,
		// 			},
		// 		});
		// 	}
		// 	throw error;
		// }
	},
});

function RootComponent() {
	const { pathname } = useLocation();

	const [collapsed, setCollapsed] = useState(false);

	return (
		<>
			<RootLayout
			// className="dark"
			>
				<RootLayout.Sidebar />
				<RootLayout.Workspace>
					<RootLayout.Header>header</RootLayout.Header>
					<RootLayout.Main>main</RootLayout.Main>
				</RootLayout.Workspace>
			</RootLayout>
			<TanStackDevtools
				plugins={[
					{
						name: "TanStack Router",
						render: <TanStackRouterDevtoolsPanel />,
					},
				]}
			/>
		</>
	);
}
