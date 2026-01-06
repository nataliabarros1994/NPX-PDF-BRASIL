/**
 * PDF Brasil - TypeScript Types
 */

// File types
export interface PDFFile {
  id: string;
  file: File;
  name: string;
  size: number;
  preview?: string;
  uploadProgress?: number;
  pageCount?: number;
  status: 'pending' | 'uploading' | 'uploaded' | 'error';
  errorMessage?: string;
}

// Tool types
export type ToolType =
  | 'merge'
  | 'split'
  | 'compress'
  | 'rotate'
  | 'pdf-to-jpg'
  | 'jpg-to-pdf';

export interface Tool {
  id: ToolType;
  name: string;
  description: string;
  slug: string;
  icon: string;
  acceptedTypes: string[];
  maxFiles: number;
}

// Job types
export type JobStatus = 'queued' | 'processing' | 'completed' | 'failed';

export interface Job {
  id: string;
  type: ToolType;
  status: JobStatus;
  progress: number;
  inputFiles: string[];
  outputFileId?: string;
  downloadUrl?: string;
  expiresAt?: Date;
  error?: string;
  createdAt: Date;
  updatedAt: Date;
}

// User types
export interface User {
  id: string;
  email: string;
  name?: string;
  isPremium: boolean;
  premiumUntil?: Date;
  createdAt: Date;
}

// Usage limits
export interface UsageLimits {
  filesPerOperation: number;
  fileSizeMB: number;
  operationsPerDay: number;
  remainingOperations: number;
}

// API response types
export interface ApiError {
  code: string;
  message: string;
  details?: Record<string, unknown>;
}

export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: ApiError;
}

// Component props
export interface ToolPageProps {
  tool: Tool;
}

export interface FileUploaderProps {
  accept: Record<string, string[]>;
  maxFiles: number;
  maxSize: number;
  onFilesAdded: (files: PDFFile[]) => void;
  disabled?: boolean;
}

export interface FileListProps {
  files: PDFFile[];
  onRemove: (id: string) => void;
  onReorder?: (files: PDFFile[]) => void;
  sortable?: boolean;
}

export interface ProcessButtonProps {
  onClick: () => void;
  loading?: boolean;
  disabled?: boolean;
  children: React.ReactNode;
}

export interface DownloadCardProps {
  job: Job;
  onDownload: () => void;
}
