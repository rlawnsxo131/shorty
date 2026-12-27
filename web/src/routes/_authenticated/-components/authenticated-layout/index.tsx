import type { ComponentProps } from "react";
import { ContextProvider } from "./context";
import { Header } from "./header";
import { Main } from "./main";
import { Root } from "./root";
import { Sidebar } from "./sidebar";
import { Workspace } from "./workspace";

function AuthenticatedLayoutBase(props: ComponentProps<typeof Root>) {
	return (
		<ContextProvider>
			<Root {...props} />
		</ContextProvider>
	);
}

export const AuthenticatedLayout = Object.assign(AuthenticatedLayoutBase, {
	Sidebar,
	Workspace,
	Header,
	Main,
});
