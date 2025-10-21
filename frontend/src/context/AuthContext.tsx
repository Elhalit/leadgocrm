"use client";

import React from "react";
import api from "@/lib/api";

type User = {
  username: string;
  role: string;
  user_id?: number | string;
  exp?: number;
};

type AuthContextType = {
  token: string | null;
  user: User | null;
  isAuthenticated: boolean;
  login: (username: string, password: string) => Promise<void>;
  logout: () => void;
};

const AuthContext = React.createContext<AuthContextType | undefined>(undefined);

function parseJwt(token: string): User | null {
  try {
    const parts = token.split(".");
    if (parts.length < 2) return null;
    // base64url decode
    const payload = parts[1].replace(/-/g, "+").replace(/_/g, "/");
    const json = decodeURIComponent(
      atob(payload)
        .split("")
        .map(function (c) {
          return "%" + ("00" + c.charCodeAt(0).toString(16)).slice(-2);
        })
        .join("")
    );
    const data = JSON.parse(json);
    const user: User = {
      username: data.username || data.sub || "",
      role: data.role || data.user_role || "",
      user_id: data.user_id || data.sub,
      exp: data.exp,
    };
    return user;
  } catch {
    // If parsing fails, return null
    return null;
  }
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [token, setToken] = React.useState<string | null>(() => {
    if (typeof window === "undefined") return null;
    return sessionStorage.getItem("token");
  });

  const [user, setUser] = React.useState<User | null>(() => {
    if (typeof window === "undefined") return null;
    const t = sessionStorage.getItem("token");
    return t ? parseJwt(t) : null;
  });

  React.useEffect(() => {
    if (token) {
      api.defaults.headers.common["Authorization"] = `Bearer ${token}`;
      const u = parseJwt(token);
      setUser(u);
    } else {
      delete api.defaults.headers.common["Authorization"];
      setUser(null);
    }
  }, [token]);

  const login = React.useCallback(async (username: string, password: string) => {
    const res = await api.post("/api/v1/auth/login", { username, password }, { withCredentials: true });
    const t = res.data?.token;
    if (!t) throw new Error("Login did not return a token");
    setToken(t);
    try {
      sessionStorage.setItem("token", t);
    } catch {
      // ignore storage errors
    }
  }, []);

  const logout = React.useCallback(() => {
    setToken(null);
    try {
      sessionStorage.removeItem("token");
    } catch {
      // ignore
    }
    // remove header
    delete api.defaults.headers.common["Authorization"];
  }, []);

  const value: AuthContextType = React.useMemo(
    () => ({ token, user, isAuthenticated: !!token, login, logout }),
    [token, user, login, logout]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = React.useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within an AuthProvider");
  return ctx;
}
