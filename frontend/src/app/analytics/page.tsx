"use client";

import React, { useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import StatusPieChart from "@/components/analytics/StatusPieChart";
import LeadFlowChart from "@/components/analytics/LeadFlowChart";

export default function AnalyticsPage() {
  const { isAuthenticated, user } = useAuth();
  const router = useRouter();
  const [interval, setInterval] = useState<"day" | "week" | "month">("day");

  if (!isAuthenticated) {
    if (typeof window !== "undefined") router.push("/login");
    return <div>Redirecting to login...</div>;
  }

  return (
    <div className="p-6 space-y-6">
      <h1 className="text-2xl font-semibold">Analytics</h1>

      <section className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="card p-4">
          <h2 className="text-lg font-medium">Status Distribution</h2>
          <StatusPieChart />
        </div>

        <div className="card p-4">
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-medium">Lead Flow Over Time</h2>
            <select className="border rounded px-2 py-1" value={interval} onChange={(e) => setInterval(e.target.value as any)}>
              <option value="day">Daily</option>
              <option value="week">Weekly</option>
              <option value="month">Monthly</option>
            </select>
          </div>
          <LeadFlowChart interval={interval} />
        </div>
      </section>
    </div>
  );
}
