// lib/stores/useMergePdf.ts

import { create } from 'zustand';
import type { MergeStore } from '@/lib/types/merge.types';
import { validateFiles } from '@/lib/validators/fileValidation';
import { getErrorMessage } from '@/lib/utils/errorMessages';
import { getUserPlan } from '@/hooks/usePlan';
import { api } from '@/lib/api';

// Polling interval in ms
const POLL_INTERVAL = 1500;
const MAX_POLL_ATTEMPTS = 120; // 3 minutes max

export const useMergePdf = create<MergeStore>((set, get) => ({
  // Estado inicial
  files: [],
  isProcessing: false,
  progress: 0,
  error: null,
  resultUrl: null,
  fileName: null,
  expiresAt: null,
  autoDownload: false,

  // Adicionar arquivos
  addFiles: (newFiles: File[]) => {
    const { files } = get();
    const plan = getUserPlan();
    const allFiles = [...files, ...newFiles];

    // Validar
    const validation = validateFiles(allFiles, plan);
    if (!validation.valid) {
      set({ error: getErrorMessage(validation.error, plan) });
      return;
    }

    set({ files: allFiles, error: null });
  },

  // Remover arquivo
  removeFile: (index: number) => {
    const { files } = get();
    const newFiles = files.filter((_, i) => i !== index);
    set({ files: newFiles, error: null });
  },

  // Reordenar arquivos
  reorderFiles: (fromIndex: number, toIndex: number) => {
    const { files } = get();
    const newFiles = [...files];
    const [removed] = newFiles.splice(fromIndex, 1);
    newFiles.splice(toIndex, 0, removed);
    set({ files: newFiles });
  },

  // Processar merge - Fluxo completo: upload -> job -> polling -> download
  mergePdfs: async () => {
    const { files, autoDownload } = get();
    const plan = getUserPlan();

    // Validar antes de enviar
    const validation = validateFiles(files, plan);
    if (!validation.valid) {
      set({ error: getErrorMessage(validation.error, plan) });
      return;
    }

    set({ isProcessing: true, progress: 0, error: null });

    try {
      // FASE 1: Upload dos arquivos (0-40%)
      set({ progress: 5 });
      const fileIds: string[] = [];
      const progressPerFile = 35 / files.length;

      for (let i = 0; i < files.length; i++) {
        const file = files[i];
        const uploadResponse = await api.uploadFile(file);

        if (!uploadResponse.success || !uploadResponse.data) {
          throw new Error(uploadResponse.error?.message || 'upload_failed');
        }

        fileIds.push(uploadResponse.data.id);
        set({ progress: Math.round(5 + (i + 1) * progressPerFile) });
      }

      // FASE 2: Iniciar job de merge (40-50%)
      set({ progress: 45 });
      const mergeResponse = await api.mergePdfs(fileIds);

      if (!mergeResponse.success || !mergeResponse.data) {
        throw new Error(mergeResponse.error?.message || 'processing_failed');
      }

      const jobId = mergeResponse.data.jobId;
      set({ progress: 50 });

      // FASE 3: Polling do status do job (50-95%)
      let attempts = 0;
      let jobCompleted = false;

      while (!jobCompleted && attempts < MAX_POLL_ATTEMPTS) {
        await new Promise((resolve) => setTimeout(resolve, POLL_INTERVAL));
        attempts++;

        const statusResponse = await api.getJobStatus(jobId);

        if (!statusResponse.success || !statusResponse.data) {
          throw new Error(statusResponse.error?.message || 'processing_failed');
        }

        const job = statusResponse.data;

        // Atualizar progresso baseado no status do job
        if (job.progress) {
          // Mapear progresso do job (0-100) para nossa escala (50-95)
          const mappedProgress = 50 + Math.round(job.progress * 0.45);
          set({ progress: Math.min(mappedProgress, 95) });
        }

        if (job.status === 'completed') {
          jobCompleted = true;

          // Sucesso!
          const downloadUrl = job.downloadUrl || api.getDownloadUrl(jobId);
          const fileName = job.result?.fileName || 'merged.pdf';

          set({
            resultUrl: downloadUrl,
            fileName: fileName,
            expiresAt: job.expiresAt || null,
            isProcessing: false,
            progress: 100,
            error: null,
          });

          // Download automático se habilitado
          if (autoDownload && downloadUrl) {
            triggerDownload(downloadUrl, fileName);
          }

          return;
        }

        if (job.status === 'failed') {
          throw new Error(job.error || 'processing_failed');
        }
      }

      // Timeout se exceder tentativas
      if (!jobCompleted) {
        throw new Error('timeout');
      }
    } catch (err) {
      console.error('Merge error:', err);
      const errorCode = err instanceof Error ? err.message : 'default';
      set({
        error: getErrorMessage(errorCode, plan),
        isProcessing: false,
        progress: 0,
      });
    }
  },

  // Resetar estado
  reset: () => {
    set({
      files: [],
      isProcessing: false,
      progress: 0,
      error: null,
      resultUrl: null,
      fileName: null,
      expiresAt: null,
    });
  },

  // Toggle download automático
  setAutoDownload: (value: boolean) => {
    set({ autoDownload: value });
  },
}));

// Helper para trigger de download
function triggerDownload(url: string, fileName: string) {
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  link.style.display = 'none';
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}
