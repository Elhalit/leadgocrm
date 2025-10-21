import axios from "axios";

const client = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8088",
  withCredentials: true,
});

// Attach token from sessionStorage if present (client-only)
if (typeof window !== "undefined") {
  try {
    const t = sessionStorage.getItem("token");
    if (t) {
      client.defaults.headers.common["Authorization"] = `Bearer ${t}`;
    }
  } catch {
    // ignore
  }
}

export default client;
