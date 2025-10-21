"use client";

import React from "react";
import RulesTable from "@/components/assignment-rules/RulesTable";

export default function RulesPage() {
  return (
    <div className="p-8">
      <header className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Assignment Rules</h1>
      </header>
      <main>
        <RulesTable />
      </main>
    </div>
  );
}
