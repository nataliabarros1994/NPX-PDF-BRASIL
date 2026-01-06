// lib/types/merge.types.ts

export type UserPlan = 'free' | 'premium';

export interface User {
  id: string;
  email: string;
  plan: UserPlan;
  operationsToday: number;
}

export interface FileLimits {
  maxFiles: number;
  maxTotalSize: number;
  maxFileSize: number;
  maxOperationsPerDay: number;
}

export interface MergeStore {
  // Estado
  files: File[];
  isProcessing: boolean;
  progress: number;
  error: string | null;
  resultUrl: string | null;
  fileName: string | null;
  expiresAt: string | null;
  autoDownload: boolean;

  // Ações
  addFiles: (files: File[]) => void;
  removeFile: (index: number) => void;
  reorderFiles: (fromIndex: number, toIndex: number) => void;
  mergePdfs: () => Promise<void>;
  reset: () => void;
  setAutoDownload: (value: boolean) => void;
}

export interface MergeApiResponse {
  success: boolean;
  fileUrl?: string;
  fileName?: string;
  fileSize?: number;
  expiresAt?: string;
  error?: string;
  message?: string;
}

export interface ValidationResult {
  valid: boolean;
  error?: string;
}
