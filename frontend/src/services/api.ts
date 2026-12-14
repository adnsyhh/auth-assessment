
const API_URL = "http://localhost:8080/api";

async function request(endpoint: string, options: RequestInit = {}) {
  const response = await fetch(`${API_URL}${endpoint}`, {
    ...options,
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...options.headers,
    },
  });

  const data = await response.json().catch(() => ({}));

  if (!response.ok) {
    throw new Error(data.error || "Something went wrong");
  }

  return data;
}

export const api = {
  register: (payload: {
    email: string;
    username: string;
    password: string;
  }) =>
    request("/auth/register", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  login: (payload: { login: string; password: string }) =>
    request("/auth/login", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  logout: () =>
    request("/auth/logout", {
      method: "POST",
    }),

  getProfile: () => request("/profile"),

  getUsers: () => request("/admin/users"),

  forceLogout: (userId: string) =>
    request(`/admin/users/${userId}/force-logout`, {
      method: "POST",
    }),
};
