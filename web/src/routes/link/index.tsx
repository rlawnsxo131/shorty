import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/link/")({
	component: RouteComponent,
});

function RouteComponent() {
	return <div>Hello "/link/"!</div>;
}
