"use client";

import React from "react";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import type { Lead } from "./types";
import { useAuth } from "@/context/AuthContext";
import { ChevronUp, ChevronDown, ArrowUpDown } from "lucide-react";

// Simple Pagination UI component
function PaginationControls({ currentPage, totalPages, onPageChange }: { currentPage: number; totalPages: number; onPageChange: (p: number) => void }) {
  return (
    <div className="flex items-center justify-between mt-4">
      <div className="text-sm text-gray-600">Page {currentPage} of {totalPages}</div>
      <div className="flex items-center gap-2">
        <button className="px-2 py-1 border rounded" onClick={() => onPageChange(1)} disabled={currentPage === 1}>First</button>
        <button className="px-2 py-1 border rounded" onClick={() => onPageChange(Math.max(1, currentPage - 1))} disabled={currentPage === 1}>Prev</button>
        <button className="px-2 py-1 border rounded" onClick={() => onPageChange(Math.min(totalPages, currentPage + 1))} disabled={currentPage >= totalPages}>Next</button>
        <button className="px-2 py-1 border rounded" onClick={() => onPageChange(totalPages)} disabled={currentPage >= totalPages}>Last</button>
      </div>
    </div>
  );
}

type PaginatedLeads = {
  data: Lead[];
  pagination: {
    totalRecords: number;
    currentPage: number;
    pageSize: number;
    totalPages: number;
  };
};

async function fetchLeads(params: { page: number; pageSize: number; assignedPersonnelID?: number | null; sortBy?: string; sortOrder?: string; search?: string }) {
  const { page, pageSize, assignedPersonnelID, sortBy, sortOrder, search } = params;
  const axiosParams: Record<string, unknown> = { page, pageSize };
  if (typeof assignedPersonnelID !== "undefined") axiosParams.assignedPersonnelID = assignedPersonnelID;
  if (sortBy) axiosParams.sortBy = sortBy;
  if (sortOrder) axiosParams.sortOrder = sortOrder;
  if (typeof search !== "undefined" && search !== null && String(search).length > 0) axiosParams.search = search;
  const res = await api.get<PaginatedLeads>("/api/v1/leads", { params: axiosParams });
  return res.data;
}

export default function LeadsTable() {
  const { user } = useAuth();
  const userId = typeof user?.user_id === "number" ? user.user_id as number : Number(user?.user_id || NaN);
  const [page, setPage] = React.useState(1);
  const [pageSize] = React.useState(10);
  // Default 'My Leads' to true for salespeople, false for admins
  const [filterMyLeads, setFilterMyLeads] = React.useState<boolean>(() => user?.role === "salesperson");

  // If user role becomes available after mount, ensure default is applied and page resets
  React.useEffect(() => {
    if (!user) return;
    if (user.role === "salesperson") {
      setFilterMyLeads(true);
      setPage(1);
    } else if (user.role === "admin") {
      setFilterMyLeads(false);
      setPage(1);
    }
  }, [user]);

  const assignedPersonnelID = filterMyLeads && !Number.isNaN(userId) ? userId : undefined;

  // Sorting and search
  const [sortBy, setSortBy] = React.useState<string>("created_at");
  const [sortOrder, setSortOrder] = React.useState<string>("desc");
  const [search, setSearch] = React.useState<string>("");
  const [debouncedSearch, setDebouncedSearch] = React.useState<string>(search);

  // debounce search
  React.useEffect(() => {
    const t = setTimeout(() => setDebouncedSearch(search), 350);
    return () => clearTimeout(t);
  }, [search]);

  // If relevance was selected but search is cleared, revert to default sort
  React.useEffect(() => {
    if (!debouncedSearch && sortBy === 'relevance') {
      setSortBy('created_at');
      setSortOrder('desc');
      setPage(1);
    }
  }, [debouncedSearch, sortBy]);

  const { data, error, isLoading } = useQuery<PaginatedLeads, Error>({
    queryKey: ["leads", page, pageSize, assignedPersonnelID, sortBy, sortOrder, debouncedSearch],
    queryFn: () => fetchLeads({ page, pageSize, assignedPersonnelID, sortBy, sortOrder, search: debouncedSearch }),
  });

  if (isLoading) return <div className="p-6">Loading leads...</div>;
  if (error) return <div className="p-6 text-red-600">Failed to load leads</div>;

  const leads: Lead[] = data?.data ?? [];
  const pagination = data?.pagination ?? { totalRecords: 0, currentPage: page, pageSize, totalPages: 1 };

  return (
    <div className="bg-white rounded shadow overflow-hidden">
      <div className="p-4 border-b">
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-semibold">Leads</h2>
          <div className="flex items-center gap-4">
            <div className="text-sm text-gray-500">Showing {pagination.totalRecords} leads</div>
            <button className={`px-3 py-1 rounded ${filterMyLeads ? 'bg-blue-600 text-white' : 'bg-gray-100'}`} onClick={() => { setFilterMyLeads(v => !v); setPage(1); }}>
              My Leads
            </button>
          </div>
        </div>
        <div className="mt-3 flex items-center gap-3">
          <input
            placeholder="Search leads by name, phone or email..."
            value={search}
            onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            className="px-3 py-2 border rounded w-full max-w-md"
          />
          <select
            value={sortBy}
            onChange={(e) => {
              const v = e.target.value;
              setSortBy(v);
              if (v === 'relevance') setSortOrder('desc');
              setPage(1);
            }}
            className="px-2 py-1 border rounded"
            aria-label="Sort"
          >
            <option value="created_at">Date</option>
            <option value="name_surname">Name</option>
            {debouncedSearch ? <option value="relevance">Relevance</option> : null}
          </select>
        </div>
      </div>
      <div className="p-4 overflow-x-auto">
        <table className="w-full table-auto">
          <thead>
            <tr>
              <th className="text-left p-3 cursor-pointer" onClick={() => { if (sortBy === 'name_surname') { setSortOrder(prev => prev === 'asc' ? 'desc' : 'asc'); } else { setSortBy('name_surname'); setSortOrder('asc'); } setPage(1); }}>
                <div className="flex items-center gap-2">Name {sortBy === 'name_surname' ? (sortOrder === 'asc' ? <ChevronUp className="h-4 w-4" /> : <ChevronDown className="h-4 w-4" />) : <ArrowUpDown className="h-4 w-4 opacity-50" />}</div>
              </th>
              <th className="text-left p-3 cursor-pointer" onClick={() => { if (sortBy === 'created_at') { setSortOrder(prev => prev === 'asc' ? 'desc' : 'asc'); } else { setSortBy('created_at'); setSortOrder('desc'); } setPage(1); }}>
                <div className="flex items-center gap-2">Date {sortBy === 'created_at' ? (sortOrder === 'asc' ? <ChevronUp className="h-4 w-4" /> : <ChevronDown className="h-4 w-4" />) : <ArrowUpDown className="h-4 w-4 opacity-50" />}</div>
              </th>
              <th className="text-left p-3">Project</th>
              <th className="text-left p-3">Status</th>
              <th className="text-left p-3">Assigned To</th>
              {debouncedSearch && sortBy === 'relevance' ? <th className="text-left p-3">Relevance</th> : null}
              <th className="text-left p-3">Actions</th>
            </tr>
          </thead>
          <tbody>
            {leads.map((lead) => {
              const name = lead.NameSurname ?? lead.name_surname ?? "(No name)";
              const created = lead.created_at ? new Date(lead.created_at).toLocaleString() : "-";
              const project = lead.project?.name ?? "-";
              const status = lead.status?.name ?? "-";
              const assigned = lead.assigned_personnel?.name ?? "-";
              return (
                <tr key={lead.id} className="border-t">
                  <td className="p-3">{name}</td>
                  <td className="p-3">{created}</td>
                  <td className="p-3">{project}</td>
                  <td className="p-3">{status}</td>
                  <td className="p-3">{assigned}</td>
                  {debouncedSearch && sortBy === 'relevance' ? (
                    <td className="p-3">{typeof lead.relevance_score === 'number' ? lead.relevance_score.toFixed(3) : '-'}</td>
                  ) : null}
                  <td className="p-3">
                    <button className="px-3 py-1 rounded bg-blue-600 text-white" disabled>
                      View
                    </button>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        <PaginationControls currentPage={pagination.currentPage} totalPages={pagination.totalPages} onPageChange={(p) => setPage(p)} />
      </div>
    </div>
  );
}
