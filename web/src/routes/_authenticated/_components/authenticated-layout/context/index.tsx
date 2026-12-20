import { createContext, useCallback, useContext, useState } from "react";

const StateContext = createContext<{ sidebarCollapsed: boolean } | null>(null);
const ActionContext = createContext<{
	toggleSidebar: () => void;
} | null>(null);

export function ContextProvider({ children }: { children: React.ReactNode }) {
	const [sidebarCollapsed, setSidebarCollapsed] = useState(false);

	const toggleSidebar = useCallback(() => {
		setSidebarCollapsed((prev) => !prev);
	}, []);

	return (
		<StateContext.Provider value={{ sidebarCollapsed }}>
			<ActionContext.Provider value={{ toggleSidebar }}>
				{children}
			</ActionContext.Provider>
		</StateContext.Provider>
	);
}

export function useAuthenticatedLayoutState() {
	const context = useContext(StateContext);
	if (!context) {
		throw new Error(
			"useAuthenticatedLayoutState must be used within a ContextProvider",
		);
	}
	return context;
}

export function useAuthenticatedLayoutAction() {
	const context = useContext(ActionContext);
	if (!context) {
		throw new Error(
			"useAuthenticatedLayoutAction must be used within a ContextProvider",
		);
	}
	return context;
}
