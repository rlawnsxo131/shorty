import type { ComponentProps } from "react";
import { ContextProvider } from "./context";
import { Header } from "./header";
import { Main } from "./main";
import { Root } from "./root";
import { Sidebar } from "./sidebar";
import { Workspace } from "./workspace";

function RootLayoutBase(props: ComponentProps<typeof Root>) {
	return (
		<ContextProvider>
			<Root {...props} />
		</ContextProvider>
	);
}

export const RootLayout = Object.assign(RootLayoutBase, {
	Sidebar,
	Workspace,
	Header,
	Main,
});
