import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_authenticated/link/$id/")({
	component: RouteComponent,
});

function RouteComponent() {
	const { id } = Route.useParams();
	return <div>Hello /link/{id}!</div>;
}
