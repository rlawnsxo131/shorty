import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";
import { isAxiosError } from "axios";
import { authQueries } from "#/features/auth/tanstack";
import { AuthenticatedLayout } from "#/routes/_authenticated/_components/authenticated-layout";

export const Route = createFileRoute("/_authenticated")({
	component: RouteComponent,
	beforeLoad: async ({ context, location }) => {
		if (location.pathname === "/login") {
			return;
		}
		try {
			// 캐시에 유저 정보가 있으면 재사용, 없으면 API(/me 등) 호출
			const user = await context.queryClient.query(authQueries.me());
			// 하위 라우트(loader, component)에서 context.user로 바로 쓸 수 있게 반환
			return { user };
		} catch (error) {
			if (isAxiosError(error)) {
				console.log(error);
				throw redirect({
					to: "/login",
					search: {
						// 로그인 성공 후 원래 가려던 페이지로 돌려보내기 위한 파라미터
						redirect: location.href,
					},
				});
			}
			throw error;
		}
	},
});

function RouteComponent() {
	return (
		<AuthenticatedLayout>
			<AuthenticatedLayout.Sidebar />
			<AuthenticatedLayout.Workspace>
				<AuthenticatedLayout.Header />
				<AuthenticatedLayout.Main>
					<Outlet />
				</AuthenticatedLayout.Main>
			</AuthenticatedLayout.Workspace>
		</AuthenticatedLayout>
	);
}
