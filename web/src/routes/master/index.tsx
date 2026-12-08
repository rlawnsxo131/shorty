import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/master/")({
	component: RouteComponent,
});

function RouteComponent() {
	return <div>Hello "/master/"!</div>;
}
