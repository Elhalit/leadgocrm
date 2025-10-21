"use client";

import React, { useEffect, useState } from "react";
import api from "@/lib/api";
import { AssignmentRule, Project, Personnel } from "./types";
import { useToast } from "@/components/ui/use-toast";
import { extractErrorMessage } from "@/lib/utils";

type Props = {
  onSaved?: (updated?: AssignmentRule) => void;
  onCancel?: () => void;
  rule?: AssignmentRule | null;
};

export default function RuleForm({ onSaved, onCancel, rule }: Props) {
  const toast = useToast();
  const [projects, setProjects] = useState<Project[]>([]);
  const [personnel, setPersonnel] = useState<Personnel[]>([]);
  const [leadType, setLeadType] = useState<string>(rule?.lead_type ?? "");
  const [projectID, setProjectID] = useState<number | undefined>(rule?.project_id ?? undefined);
  const [personnelID, setPersonnelID] = useState<number | undefined>(rule?.personnel_id ?? undefined);
  const [weight, setWeight] = useState<number>(rule?.distribution_weight ?? 1);
  const [active, setActive] = useState<boolean>(rule?.active ?? true);
  const [isSaving, setIsSaving] = useState(false);

  useEffect(() => {
    // fetch projects and personnel
    async function loadLookups() {
      try {
        const [projRes, perRes] = await Promise.all([
          api.get("/api/v1/lookups/projects"),
          api.get("/api/v1/lookups/personnel"),
        ]);
        setProjects(projRes.data || []);
        setPersonnel(perRes.data || []);
      } catch (err) {
        console.error(err);
      }
    }
    loadLookups();
  }, []);

  // Update local state if the rule prop changes (open edit)
  useEffect(() => {
    setLeadType(rule?.lead_type ?? "");
    setProjectID(rule?.project_id ?? undefined);
    setPersonnelID(rule?.personnel_id ?? undefined);
    setWeight(rule?.distribution_weight ?? 1);
    setActive(rule?.active ?? true);
  }, [rule]);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setIsSaving(true);
    try {
      const payload: Partial<AssignmentRule> = {
        project_id: projectID ?? undefined,
        lead_type: leadType,
        personnel_id: personnelID ?? undefined,
        distribution_weight: weight,
        active,
      };
      if (rule?.id) {
        const res = await api.put(`/api/v1/assignment-rules/${rule.id}`, payload);
        toast.success("Rule updated", "The assignment rule was updated successfully.");
        if (onSaved) onSaved(res.data);
      } else {
        const res = await api.post("/api/v1/assignment-rules", payload);
        toast.success("Rule created", "The assignment rule was created successfully.");
        if (onSaved) onSaved(res.data);
      }
    } catch (err: unknown) {
      console.error("Failed to save rule", err);
      const msg = extractErrorMessage(err);
      toast.error("Failed to save rule", msg);
      // Could surface an error UI; for now keep simple
    } finally {
      setIsSaving(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="p-4">
      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium">Project</label>
          <select className="mt-1 block w-full" value={projectID ?? ""} onChange={(e) => setProjectID(e.target.value ? Number(e.target.value) : undefined)}>
            <option value="">Select project</option>
            {projects.map((p) => (
              <option key={p.id} value={p.id}>{p.name}</option>
            ))}
          </select>
        </div>
        <div>
          <label className="block text-sm font-medium">Lead Type</label>
          <input className="mt-1 block w-full" value={leadType} onChange={(e) => setLeadType(e.target.value)} />
        </div>
        <div>
          <label className="block text-sm font-medium">Personnel</label>
          <select className="mt-1 block w-full" value={personnelID ?? ""} onChange={(e) => setPersonnelID(e.target.value ? Number(e.target.value) : undefined)}>
            <option value="">Select personnel</option>
            {personnel.map((p) => (
              <option key={p.id} value={p.id}>{p.name}</option>
            ))}
          </select>
        </div>
        <div>
          <label className="block text-sm font-medium">Weight</label>
          <input type="number" className="mt-1 block w-full" value={weight} onChange={(e) => setWeight(Number(e.target.value))} />
        </div>
      </div>
      <div className="mt-4 flex items-center justify-between">
        <div>
          <label className="inline-flex items-center gap-2">
            <input type="checkbox" checked={active} onChange={(e) => setActive(e.target.checked)} />
            <span className="text-sm">Active</span>
          </label>
        </div>
        <div>
          <button type="button" className="px-3 py-1 mr-2" onClick={() => { if (onCancel) onCancel(); }} disabled={isSaving}>Cancel</button>
          <button type="submit" className="px-4 py-2 bg-blue-600 text-white rounded" disabled={isSaving}>{isSaving ? "Saving..." : "Save"}</button>
        </div>
      </div>
    </form>
  );
}
