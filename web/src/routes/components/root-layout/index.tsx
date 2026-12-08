import { Header } from "./header";
import { Main } from "./main";
import { Root } from "./root";
import { Sidebar } from "./sidebar";
import { Workspace } from "./workspace";

export const RootLayout = Object.assign(Root, {
	Sidebar,
	Workspace,
	Header,
	Main,
});
