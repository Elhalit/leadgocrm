"use client";

import React from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import api from "@/lib/api";
import RuleForm from "./RuleForm";
import { Loader2 } from "lucide-react";
import { AssignmentRule } from "./types";
import AlertDialog from "@/components/ui/alert-dialog";
import { useToast } from "@/components/ui/use-toast";
import { extractErrorMessage } from "@/lib/utils";

async function fetchRules() {
  const res = await api.get("/api/v1/assignment-rules");
  return res.data;
}

// ...use shared AssignmentRule type from ./types

export default function RulesTable() {
  const queryClient = useQueryClient();
  const [showCreate, setShowCreate] = React.useState(false);
  const [editingRule, setEditingRule] = React.useState<AssignmentRule | null>(null);
  const [deletingRule, setDeletingRule] = React.useState<AssignmentRule | null>(null);
  const toast = useToast();
  const pendingDeletionsRef = React.useRef(new Map<number, { timerId: number; rule: AssignmentRule; toastId?: string | number }>());
  const [pendingDeleteIds, setPendingDeleteIds] = React.useState<Set<number>>(new Set());

  const markPending = React.useCallback((id: number) => {
    setPendingDeleteIds((prev) => {
      const next = new Set(prev);
      next.add(id);
      return next;
    });
  }, []);

  const unmarkPending = React.useCallback((id: number) => {
    setPendingDeleteIds((prev) => {
      const next = new Set(prev);
      next.delete(id);
      return next;
    });
  }, []);
  const { data, error, isLoading } = useQuery<AssignmentRule[]>({ queryKey: ["assignmentRules"], queryFn: fetchRules });

  // Cleanup pending timers on unmount
  React.useEffect(() => {
    const entries = pendingDeletionsRef.current;
    return () => {
      entries.forEach((entry) => {
        try {
          clearTimeout(entry.timerId as unknown as number);
        } catch {
          // ignore
        }
      });
      entries.clear();
      // clear visual pending state on unmount
      setPendingDeleteIds(new Set());
    };
  }, []);

  if (isLoading) return <div>Loading...</div>;
  if (error) return <div>Error loading rules</div>;

  return (
    <div className="bg-white rounded shadow overflow-hidden">
      <div className="p-4 flex justify-end">
        <button onClick={() => setShowCreate(true)} className="px-4 py-2 bg-green-600 text-white rounded">Create Rule</button>
      </div>
      <table className="w-full table-auto">
        <thead>
          <tr>
            <th className="text-left p-3">Project</th>
            <th className="text-left p-3">Lead Type</th>
            <th className="text-left p-3">Personnel</th>
            <th className="text-left p-3">Weight</th>
            <th className="text-left p-3">Active</th>
            <th className="text-left p-3">Actions</th>
          </tr>
        </thead>
        <tbody>
          {(data ?? []).map((r) => {
            const isPending = pendingDeleteIds.has(r.id);
            return (
              <tr key={r.id} className={`border-t ${isPending ? "opacity-50" : ""}`}>
                <td className={`p-3 ${isPending ? "line-through" : ""}`}>{r.project?.name ?? r.project_id}</td>
                <td className={`p-3 ${isPending ? "line-through" : ""}`}>{r.lead_type}</td>
                <td className={`p-3 ${isPending ? "line-through" : ""}`}>{r.personnel?.name ?? r.personnel_id}</td>
                <td className={`p-3 ${isPending ? "line-through" : ""}`}>{r.distribution_weight}</td>
                <td className={`p-3 ${isPending ? "line-through" : ""}`}>{r.active ? "Yes" : "No"}</td>
                <td className="p-3">
                  {isPending ? (
                    <span className="flex items-center gap-2 text-sm italic text-gray-500" role="status" aria-live="polite">
                      <Loader2 className="inline-block animate-spin h-4 w-4 text-gray-500" aria-hidden="true" />
                      <span>Pending deletion…</span>
                    </span>
                  ) : (
                    <>
                      <button
                        className="mr-2 px-3 py-1 rounded bg-blue-600 text-white"
                        onClick={() => {
                          setEditingRule(r);
                          setShowCreate(true);
                        }}
                      >
                        Edit
                      </button>
                      <button
                        className="px-3 py-1 rounded bg-red-600 text-white"
                        onClick={() => {
                          setDeletingRule(r);
                        }}
                      >
                        Delete
                      </button>
                    </>
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
        {showCreate && (
          <div className="fixed inset-0 bg-black/40 flex items-center justify-center">
            <div className="bg-white rounded p-6 w-[680px]">
              <RuleForm
                rule={editingRule}
                onSaved={() => {
                  setShowCreate(false);
                  setEditingRule(null);
                  queryClient.invalidateQueries({ queryKey: ["assignmentRules"] });
                }}
                onCancel={() => {
                  setShowCreate(false);
                  setEditingRule(null);
                }}
              />
              <div className="mt-4 text-right">
                <button className="px-3 py-1 mr-2" onClick={() => setShowCreate(false)}>Cancel</button>
              </div>
            </div>
          </div>
        )}
        <AlertDialog
          open={!!deletingRule}
          onOpenChange={(open) => { if (!open) setDeletingRule(null); }}
          title={"Delete Assignment Rule"}
          description={"Are you sure you want to delete this assignment rule? You will have a short window to undo this action."}
          confirmLabel={"Delete"}
          confirmIntent={"danger"}
          onConfirm={() => {
            if (!deletingRule) return;
            const toDelete = deletingRule;
            // Close the dialog immediately
            setDeletingRule(null);

            // Mark as pending (visual state) and schedule the actual delete after a short delay to allow Undo
            markPending(toDelete.id);

            // Schedule the actual delete after a short delay to allow Undo
            const DELETE_DELAY_MS = 5000;
            const timerId = window.setTimeout(async () => {
              try {
                await api.delete(`/api/v1/assignment-rules/${toDelete.id}`);
                // Dismiss the undo toast if still visible
                try { toast.dismiss(pendingDeletionsRef.current.get(toDelete.id)?.toastId); } catch {}
                // Remove pending visual state
                unmarkPending(toDelete.id);
                toast.success("Rule deleted", "The assignment rule was removed.");
                // Ensure data is fresh (remove the deleted item)
                queryClient.invalidateQueries({ queryKey: ["assignmentRules"] });
              } catch (err: unknown) {
                console.error("Failed to delete rule", err);
                const msg = extractErrorMessage(err);
                toast.error("Failed to delete rule", msg);
                // Re-sync to restore the item if deletion did not complete
                queryClient.invalidateQueries({ queryKey: ["assignmentRules"] });
                // Make sure visual pending state cleared on error
                unmarkPending(toDelete.id);
              } finally {
                pendingDeletionsRef.current.delete(toDelete.id);
              }
            }, DELETE_DELAY_MS) as unknown as number;

            // Store pending deletion so it can be undone
            pendingDeletionsRef.current.set(toDelete.id, { timerId, rule: toDelete });

            // Show an undoable toast
            // Schedule undoable toast and store toast id
            const toastId = toast.undoable(
              "Rule scheduled for deletion",
              () => {
                const pending = pendingDeletionsRef.current.get(toDelete.id);
                if (!pending) return;
                // Cancel the scheduled delete
                clearTimeout(pending.timerId as unknown as number);
                pendingDeletionsRef.current.delete(toDelete.id);
                // Remove pending visual state
                unmarkPending(toDelete.id);
                toast.success("Deletion undone", "The assignment rule was restored.");
              },
              { description: "Undo within 5 seconds", duration: DELETE_DELAY_MS }
            );

            // Update toast id in the pending entry so the timeout can dismiss it when completed
            const existing = pendingDeletionsRef.current.get(toDelete.id);
            if (existing) existing.toastId = toastId as string | number | undefined;
          }}
        />
    </div>
  );
}
