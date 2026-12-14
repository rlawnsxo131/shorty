import { queryOptions } from "@tanstack/react-query";
import { httpClient } from "#/api/http";

const ROOT_KEY = "link";

export const linkQueries = {
	detail: (linkID: number) =>
		queryOptions({
			queryKey: [ROOT_KEY, "detail", linkID],
			queryFn: () => httpClient.get(`/${ROOT_KEY}/${linkID}`),
		}),
};
