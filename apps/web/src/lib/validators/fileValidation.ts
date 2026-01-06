// lib/validators/fileValidation.ts

import type { UserPlan, FileLimits, ValidationResult } from '@/lib/types/merge.types';

export const FILE_LIMITS: Record<UserPlan, FileLimits> = {
  free: {
    maxFiles: 3,
    maxTotalSize: 15 * 1024 * 1024, // 15 MB
    maxFileSize: 10 * 1024 * 1024,  // 10 MB por arquivo
    maxOperationsPerDay: 5,
  },
  premium: {
    maxFiles: 50,
    maxTotalSize: 100 * 1024 * 1024, // 100 MB
    maxFileSize: 50 * 1024 * 1024,   // 50 MB por arquivo
    maxOperationsPerDay: -1, // Ilimitado
  },
};

export function validateFiles(
  files: File[],
  plan: UserPlan
): ValidationResult {
  const limits = FILE_LIMITS[plan];

  // 1. Validar quantidade
  if (files.length > limits.maxFiles) {
    return {
      valid: false,
      error: 'max_files',
    };
  }

  if (files.length === 0) {
    return {
      valid: false,
      error: 'no_files',
    };
  }

  // 2. Validar tamanho total
  const totalSize = files.reduce((sum, f) => sum + f.size, 0);
  if (totalSize > limits.maxTotalSize) {
    return {
      valid: false,
      error: 'max_total_size',
    };
  }

  // 3. Validar tamanho individual
  const oversizedFile = files.find((f) => f.size > limits.maxFileSize);
  if (oversizedFile) {
    return {
      valid: false,
      error: 'max_file_size',
    };
  }

  // 4. Validar tipo
  const invalidFile = files.find(
    (f) => !f.type.includes('pdf') && !f.name.toLowerCase().endsWith('.pdf')
  );
  if (invalidFile) {
    return {
      valid: false,
      error: 'invalid_type',
    };
  }

  // 5. Validar pelo menos 2 arquivos para merge
  if (files.length < 2) {
    return {
      valid: false,
      error: 'min_files',
    };
  }

  return { valid: true };
}

export function canAddMoreFiles(currentFiles: File[], plan: UserPlan): boolean {
  return currentFiles.length < FILE_LIMITS[plan].maxFiles;
}

export function getRemainingSpace(currentFiles: File[], plan: UserPlan): number {
  const limits = FILE_LIMITS[plan];
  const currentSize = currentFiles.reduce((sum, f) => sum + f.size, 0);
  return Math.max(0, limits.maxTotalSize - currentSize);
}
