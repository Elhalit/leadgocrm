"use client";

import React from "react";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { ResponsiveContainer, PieChart, Pie, Cell, Tooltip, Legend } from "recharts";

type Slice = { name: string; count: number };

const COLORS = ["#10B981", "#EF4444", "#3B82F6", "#F59E0B", "#9CA3AF"];

export default function StatusPieChart() {
  const { data, isLoading, error } = useQuery<Slice[]>({
    queryKey: ["analytics","statusDistribution"],
    queryFn: async () => {
      const res = await api.get("/api/v1/analytics/status-distribution");
      return res.data;
    }
  });

  if (isLoading) return <div>Loading status distribution...</div>;
  if (error) return <div className="text-red-600">Failed to load status distribution</div>;

  const total = (data || []).reduce((s, v) => s + (v.count || 0), 0);

  return (
    <div className="w-full h-96">
      <ResponsiveContainer>
        <PieChart>
          <Pie
            dataKey="count"
            data={data}
            nameKey="name"
            cx="50%"
            cy="50%"
            outerRadius={80}
            label={(entry: any) => `${entry.name} (${Math.round((entry.count / (total || 1)) * 100)}%)`}
          >
            {(data || []).map((entry, index) => (
              <Cell key={entry.name} fill={COLORS[index % COLORS.length]} />
            ))}
          </Pie>
          <Tooltip formatter={(value: any) => [value, "Count"]} />
          <Legend />
        </PieChart>
      </ResponsiveContainer>
    </div>
  );
}
