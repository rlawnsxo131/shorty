import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_authenticated/link/")({
	component: RouteComponent,
});

function RouteComponent() {
	return <div>Hello "/link/"!</div>;
}
