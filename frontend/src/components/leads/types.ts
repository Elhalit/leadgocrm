export type Project = { id: number; name: string };
export type Personnel = { id: number; name: string; email?: string };
export type LeadStatus = { id: number; name: string };

export type Lead = {
  id: number;
  name_surname?: string | null; // API uses NameSurname, but we will map
  NameSurname?: string | null; // accept server casing if present
  created_at: string;
  project?: Project | null;
  status?: LeadStatus | null;
  assigned_personnel?: Personnel | null; // in API may be AssignedPersonnel
  AssignedPersonnel?: Personnel | null;
  relevance_score?: number | null;
};
