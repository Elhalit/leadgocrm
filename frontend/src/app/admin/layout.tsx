"use client";

import React from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, user, logout } = useAuth();
  const router = useRouter();

  React.useEffect(() => {
    if (!isAuthenticated) {
      router.replace("/login");
    }
  }, [isAuthenticated, router]);

  // While checking, don't render children to avoid flashing protected content.
  if (!isAuthenticated) {
    return <div className="min-h-screen flex items-center justify-center">Redirecting to login...</div>;
  }

  return (
    <div className="min-h-screen">
      <header className="bg-gray-50 border-b p-4 flex items-center justify-between">
        <div className="font-semibold">Admin</div>
        <div className="flex items-center gap-4">
          <div className="text-sm">{user?.username} ({user?.role})</div>
          <button
            className="px-3 py-1 bg-red-600 text-white rounded"
            onClick={() => {
              logout();
              router.push("/login");
            }}
          >
            Logout
          </button>
        </div>
      </header>
      <main className="p-6">{children}</main>
    </div>
  );
}
