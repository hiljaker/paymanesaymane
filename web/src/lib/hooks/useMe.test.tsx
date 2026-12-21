import type { ReactNode } from "react";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { renderHook, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { isUnauthorizedError, meQueryKey, useMe } from "./useMe";

const userFixture = {
  id: "11111111-1111-4111-8111-111111111111",
  email: "orang@example.test",
  createdAt: "2026-12-20T00:00:00Z",
  updatedAt: "2026-12-20T00:00:00Z",
};

const server = setupServer(
  http.get("http://localhost:8080/api/v1/auth/session", () =>
    HttpResponse.json({ data: { authenticated: true, user: userFixture } }),
  ),
);

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

function createWrapper() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;
  };
}

describe("useMe", () => {
  it("loads the session profile from the public session endpoint", async () => {
    const { result } = renderHook(() => useMe(), { wrapper: createWrapper() });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual(userFixture);
    expect(meQueryKey).toEqual(["me"]);
  });

  it("maps a guest response to an unauthorized error without a 401 network failure", async () => {
    server.use(
      http.get("http://localhost:8080/api/v1/auth/session", () =>
        HttpResponse.json({ data: { authenticated: false, user: null } }),
      ),
    );

    const { result } = renderHook(() => useMe(), { wrapper: createWrapper() });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(isUnauthorizedError(result.current.error)).toBe(true);
    expect(isUnauthorizedError(new Error("bukan api"))).toBe(false);
  });
});
