'use client';

import { useState, useCallback } from 'react';
import { api, UploadedFile } from '@/lib/api';
import { useFileStore } from '@/store';

interface UploadProgress {
  [fileName: string]: {
    progress: number;
    status: 'pending' | 'uploading' | 'success' | 'error';
    error?: string;
    file?: UploadedFile;
  };
}

interface UseFileUploadReturn {
  uploadProgress: UploadProgress;
  isUploading: boolean;
  uploadFiles: (files: File[]) => Promise<UploadedFile[]>;
  uploadSingleFile: (file: File) => Promise<UploadedFile | null>;
  clearProgress: () => void;
}

export function useFileUpload(): UseFileUploadReturn {
  const [uploadProgress, setUploadProgress] = useState<UploadProgress>({});
  const [isUploading, setIsUploading] = useState(false);
  const { addFiles } = useFileStore();

  const uploadSingleFile = useCallback(async (file: File): Promise<UploadedFile | null> => {
    setUploadProgress(prev => ({
      ...prev,
      [file.name]: { progress: 0, status: 'uploading' }
    }));

    try {
      // Simulate progress (since fetch doesn't support progress natively)
      const progressInterval = setInterval(() => {
        setUploadProgress(prev => {
          const current = prev[file.name];
          if (current && current.progress < 90) {
            return {
              ...prev,
              [file.name]: { ...current, progress: current.progress + 10 }
            };
          }
          return prev;
        });
      }, 100);

      const response = await api.uploadFile(file);
      clearInterval(progressInterval);

      if (response.success && response.data) {
        setUploadProgress(prev => ({
          ...prev,
          [file.name]: { progress: 100, status: 'success', file: response.data }
        }));
        return response.data;
      } else {
        setUploadProgress(prev => ({
          ...prev,
          [file.name]: {
            progress: 0,
            status: 'error',
            error: response.error?.message || 'Erro ao enviar arquivo'
          }
        }));
        return null;
      }
    } catch (error) {
      setUploadProgress(prev => ({
        ...prev,
        [file.name]: {
          progress: 0,
          status: 'error',
          error: 'Erro de conexão'
        }
      }));
      return null;
    }
  }, []);

  const uploadFiles = useCallback(async (files: File[]): Promise<UploadedFile[]> => {
    setIsUploading(true);
    const uploaded: UploadedFile[] = [];

    // Initialize progress for all files
    const initialProgress: UploadProgress = {};
    files.forEach(file => {
      initialProgress[file.name] = { progress: 0, status: 'pending' };
    });
    setUploadProgress(initialProgress);

    // Upload files sequentially to avoid overwhelming the server
    for (const file of files) {
      const result = await uploadSingleFile(file);
      if (result) {
        uploaded.push(result);
        // Add to store with the file metadata
        addFiles([{
          id: result.id,
          file: file,
          name: result.originalName,
          size: result.sizeBytes,
          status: 'uploaded',
          uploadProgress: 100,
          pageCount: result.pageCount,
        }]);
      }
    }

    setIsUploading(false);
    return uploaded;
  }, [uploadSingleFile, addFiles]);

  const clearProgress = useCallback(() => {
    setUploadProgress({});
  }, []);

  return {
    uploadProgress,
    isUploading,
    uploadFiles,
    uploadSingleFile,
    clearProgress,
  };
}
