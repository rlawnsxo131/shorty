import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_authenticated/master/")({
	component: RouteComponent,
});

function RouteComponent() {
	return <div>Hello "/master/"!</div>;
}
