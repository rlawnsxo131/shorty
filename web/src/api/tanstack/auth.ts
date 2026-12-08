import { queryOptions } from "@tanstack/react-query";
import { httpClient } from "../http";

const ROOT_KEY = "auth";

export const authQueries = {
	me: () =>
		queryOptions({
			queryKey: [ROOT_KEY, "me"],
			queryFn: () => httpClient.get(`/${ROOT_KEY}/me`),
		}),
};
