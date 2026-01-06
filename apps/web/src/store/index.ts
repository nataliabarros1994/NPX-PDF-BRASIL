import { create } from 'zustand';
import type { PDFFile, UsageLimits } from '@/types';
import type { User, Job } from '@/lib/api';

// File store for managing uploaded files
interface FileStore {
  files: PDFFile[];
  addFiles: (newFiles: PDFFile[]) => void;
  removeFile: (id: string) => void;
  updateFile: (id: string, updates: Partial<PDFFile>) => void;
  reorderFiles: (files: PDFFile[]) => void;
  clearFiles: () => void;
}

export const useFileStore = create<FileStore>((set) => ({
  files: [],
  addFiles: (newFiles) =>
    set((state) => ({ files: [...state.files, ...newFiles] })),
  removeFile: (id) =>
    set((state) => ({ files: state.files.filter((f) => f.id !== id) })),
  updateFile: (id, updates) =>
    set((state) => ({
      files: state.files.map((f) => (f.id === id ? { ...f, ...updates } : f)),
    })),
  reorderFiles: (files) => set({ files }),
  clearFiles: () => set({ files: [] }),
}));

// Job store for managing processing jobs
interface JobStore {
  currentJob: Job | null;
  jobHistory: Job[];
  setCurrentJob: (job: Job | null) => void;
  updateCurrentJob: (updates: Partial<Job>) => void;
  addToHistory: (job: Job) => void;
  clearHistory: () => void;
}

export const useJobStore = create<JobStore>((set) => ({
  currentJob: null,
  jobHistory: [],
  setCurrentJob: (job) => set({ currentJob: job }),
  updateCurrentJob: (updates) =>
    set((state) => ({
      currentJob: state.currentJob
        ? { ...state.currentJob, ...updates }
        : null,
    })),
  addToHistory: (job) =>
    set((state) => ({ jobHistory: [job, ...state.jobHistory].slice(0, 10) })),
  clearHistory: () => set({ jobHistory: [] }),
}));

// User store for authentication state
interface UserStore {
  user: User | null;
  isLoading: boolean;
  limits: UsageLimits;
  setUser: (user: User | null) => void;
  setLoading: (loading: boolean) => void;
  setLimits: (limits: UsageLimits) => void;
  logout: () => void;
}

const defaultLimits: UsageLimits = {
  filesPerOperation: 3,
  fileSizeMB: 15,
  operationsPerDay: 5,
  remainingOperations: 5,
};

export const useUserStore = create<UserStore>((set) => ({
  user: null,
  isLoading: true,
  limits: defaultLimits,
  setUser: (user) => set({ user }),
  setLoading: (isLoading) => set({ isLoading }),
  setLimits: (limits) => set({ limits }),
  logout: () => set({ user: null, limits: defaultLimits }),
}));
