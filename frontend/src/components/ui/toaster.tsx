"use client";

import React from "react";
import { Toaster } from "react-hot-toast";

// Simple wrapper around react-hot-toast's Toaster to keep the app consistent
export default function AppToaster() {
  return (
    <Toaster
      position="top-right"
      toastOptions={{
        duration: 4000,
        style: {
          borderRadius: '8px',
          padding: '8px 12px',
        },
      }}
    />
  );
}
