import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createRouter as createTanStackRouter } from "@tanstack/react-router";
import { routeTree } from "./routeTree.gen";

// src/routes/
// ├── __root.tsx             # 순수 <Outlet /> 및 전역 Provider만 배치 (공통 UI 제거)
// ├── _authenticated.tsx     # 헤더/사이드바가 있는 레이아웃 + 로그인 체크(onBeforeLoad)
// ├── _authenticated/
// │   ├── dashboard.tsx      # 레이아웃 적용됨 (/dashboard)
// │   └── profile.tsx        # 레이아웃 적용됨 (/profile)
// └── login.tsx              # 레이아웃 적용 안 됨 (/login)

export function getRouter() {
	const queryClient = new QueryClient({
		defaultOptions: {
			queries: {
				retry: 1,
			},
		},
	});
	const router = createTanStackRouter({
		routeTree,
		context: {
			queryClient,
		},
		scrollRestoration: true,
		defaultPreload: "intent",
		defaultPreloadStaleTime: 0,
		Wrap: ({ children }) => (
			<QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
		),
	});

	return router;
}

declare module "@tanstack/react-router" {
	interface Register {
		router: ReturnType<typeof getRouter>;
	}
}
