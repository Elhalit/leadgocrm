"use client";

import { toast } from "react-hot-toast";

export function useToast() {
  const success = (title: string, description?: string) => {
    const message = description ? `${title} — ${description}` : title;
    toast.success(message);
  };

  const error = (title: string, description?: string) => {
    const message = description ? `${title} — ${description}` : title;
    toast.error(message);
  };

  const undoable = (
    title: string,
    onUndo: () => void,
    opts?: { description?: string; duration?: number; undoLabel?: string }
  ) => {
    const { description, duration = 5000, undoLabel = "Undo" } = opts ?? {};
    const id = toast.custom(
      (t) => (
        <div className="bg-white p-3 rounded shadow flex items-center justify-between gap-4">
          <div>
            <div className="font-medium">{title}</div>
            {description && <div className="text-sm text-gray-600">{description}</div>}
          </div>
          <div className="flex items-center gap-2">
            <button
              className="px-3 py-1 rounded border"
              onClick={() => {
                try {
                  onUndo();
                } finally {
                  toast.dismiss(t.id);
                }
              }}
            >
              {undoLabel}
            </button>
          </div>
        </div>
      ),
      { duration }
    );
    return id;
  };

  const dismiss = (id?: string | number) => {
    try {
      if (typeof id === "undefined") {
        toast.dismiss();
      } else {
        // react-hot-toast type expects string; convert any id to string
        toast.dismiss(String(id));
      }
    } catch {
      // ignore
    }
  };

  return { success, error, undoable, dismiss };
}
