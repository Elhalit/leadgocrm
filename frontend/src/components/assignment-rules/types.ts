export type Project = {
  id: number;
  name: string;
};

export type Personnel = {
  id: number;
  name: string;
  email?: string;
};

export type AssignmentRule = {
  id: number;
  project_id?: number | null;
  project?: Project | null;
  lead_type: string;
  personnel_id?: number | null;
  personnel?: Personnel | null;
  distribution_weight: number;
  active: boolean;
};
