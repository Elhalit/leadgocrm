"use client";

import React from "react";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { ResponsiveContainer, LineChart, Line, XAxis, YAxis, Tooltip, CartesianGrid } from "recharts";

type Point = { date: string; count: number };

export default function LeadFlowChart({ interval = "day" }: { interval?: "day" | "week" | "month" }) {
  const { data, isLoading, error } = useQuery<Point[]>({
    queryKey: ["analytics","leadFlow", interval],
    queryFn: async () => {
      const res = await api.get(`/api/v1/analytics/lead-flow-over-time?interval=${interval}`);
      return res.data;
    }
  });

  if (isLoading) return <div>Loading lead flow...</div>;
  if (error) return <div className="text-red-600">Failed to load lead flow</div>;

  const formatted = (data || []).map(d => ({ ...d, date: new Date(d.date).toLocaleDateString() }));

  return (
    <div className="w-full h-96">
      <ResponsiveContainer>
        <LineChart data={formatted}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="date" />
          <YAxis />
          <Tooltip />
          <Line type="monotone" dataKey="count" stroke="#3B82F6" strokeWidth={2} dot={false} />
        </LineChart>
      </ResponsiveContainer>
    </div>
  );
}
