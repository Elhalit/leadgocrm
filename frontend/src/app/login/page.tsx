"use client";

import React from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";

export default function LoginPage() {
  const { login, isAuthenticated } = useAuth();
  const router = useRouter();
  const [username, setUsername] = React.useState("");
  const [password, setPassword] = React.useState("");
  const [error, setError] = React.useState<string | null>(null);

  React.useEffect(() => {
    if (isAuthenticated) {
      router.push("/admin/rules");
    }
  }, [isAuthenticated, router]);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      await login(username, password);
      router.push("/admin/rules");
    } catch (unknownErr: unknown) {
      // Attempt to extract a helpful message from common error shapes
      const extractMessage = (e: unknown) => {
        if (!e) return "Login failed";
        // Axios-like error with response.data.error
        const obj = e as { response?: { data?: { error?: string } }; message?: string };
        return obj.response?.data?.error ?? obj.message ?? "Login failed";
      };
      setError(extractMessage(unknownErr));
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center p-4">
      <div className="max-w-md w-full bg-white p-6 rounded shadow">
        <h2 className="text-2xl font-semibold mb-4">Sign in</h2>
        {error && <div className="mb-4 text-red-600">{error}</div>}
        <form onSubmit={onSubmit}>
          <div className="mb-4">
            <label className="block text-sm font-medium">Username</label>
            <input className="mt-1 block w-full" value={username} onChange={(e) => setUsername(e.target.value)} required />
          </div>
          <div className="mb-4">
            <label className="block text-sm font-medium">Password</label>
            <input type="password" className="mt-1 block w-full" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </div>
          <div className="flex items-center justify-between">
            <button type="submit" className="px-4 py-2 bg-blue-600 text-white rounded">Login</button>
          </div>
        </form>
      </div>
    </div>
  );
}
