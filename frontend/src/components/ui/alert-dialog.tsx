"use client";

import React from "react";

// Shadcn-style AlertDialog replacement.
// Keeps a simple single-file API but follows shadcn naming & styling conventions.
type AlertDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title?: React.ReactNode;
  description?: React.ReactNode;
  confirmLabel?: string;
  cancelLabel?: string;
  onConfirm: () => Promise<void> | void;
  confirmIntent?: "danger" | "primary";
};

export default function AlertDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel = "Confirm",
  cancelLabel = "Cancel",
  onConfirm,
  confirmIntent = "danger",
}: AlertDialogProps) {
  const [isProcessing, setIsProcessing] = React.useState(false);

  React.useEffect(() => {
    if (!open) setIsProcessing(false);
  }, [open]);

  if (!open) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center">
      <div className="fixed inset-0 bg-black/50" onClick={() => onOpenChange(false)} />
      <div className="relative z-10 w-full max-w-md bg-white rounded-lg shadow-lg overflow-hidden">
        <div className="p-6">
          {title && <h3 className="text-lg font-semibold">{title}</h3>}
          {description && <p className="mt-2 text-sm text-gray-600">{description}</p>}
          <div className="mt-6 flex justify-end gap-3">
            <button
              type="button"
              className="px-3 py-1 rounded bg-gray-100 text-sm"
              onClick={() => onOpenChange(false)}
              disabled={isProcessing}
            >
              {cancelLabel}
            </button>
            <button
              type="button"
              className={`px-3 py-1 rounded text-white text-sm ${confirmIntent === "danger" ? "bg-red-600 hover:bg-red-700" : "bg-blue-600 hover:bg-blue-700"}`}
              onClick={async () => {
                try {
                  setIsProcessing(true);
                  await onConfirm();
                  onOpenChange(false);
                } finally {
                  setIsProcessing(false);
                }
              }}
              disabled={isProcessing}
            >
              {isProcessing ? "Processing..." : confirmLabel}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
