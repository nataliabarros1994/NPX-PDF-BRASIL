// File validation utilities for PDF tools
// Limits based on user plan (free/premium)

export const FILE_LIMITS = {
  free: {
    maxFiles: 3,
    maxTotalSize: 15 * 1024 * 1024, // 15 MB
    maxFileSize: 10 * 1024 * 1024,  // 10 MB per file
  },
  premium: {
    maxFiles: 50,
    maxTotalSize: 100 * 1024 * 1024, // 100 MB
    maxFileSize: 50 * 1024 * 1024,   // 50 MB per file
  },
} as const;

export type UserPlan = 'free' | 'premium';

export interface ValidationResult {
  valid: boolean;
  error?: string;
  errorCode?: string;
}

/**
 * Validates files against plan limits
 */
export function validateFiles(
  files: File[],
  plan: UserPlan = 'free'
): ValidationResult {
  const limits = FILE_LIMITS[plan];

  // 1. Check file count
  if (files.length > limits.maxFiles) {
    return {
      valid: false,
      error: `Máximo de ${limits.maxFiles} arquivos no plano ${plan === 'free' ? 'gratuito' : 'premium'}.`,
      errorCode: 'max_files',
    };
  }

  // 2. Check total size
  const totalSize = files.reduce((sum, f) => sum + f.size, 0);
  if (totalSize > limits.maxTotalSize) {
    const maxMB = limits.maxTotalSize / (1024 * 1024);
    return {
      valid: false,
      error: `Seus arquivos excedem ${maxMB} MB. Remova alguns ou comprima-os primeiro.`,
      errorCode: 'max_size',
    };
  }

  // 3. Check individual file size
  const oversizedFile = files.find(f => f.size > limits.maxFileSize);
  if (oversizedFile) {
    const maxMB = limits.maxFileSize / (1024 * 1024);
    return {
      valid: false,
      error: `"${oversizedFile.name}" excede ${maxMB} MB. Comprima o arquivo primeiro.`,
      errorCode: 'max_file_size',
    };
  }

  // 4. Validate file type (PDF only for merge)
  const invalidFile = files.find(
    f => !f.type.includes('pdf') && !f.name.toLowerCase().endsWith('.pdf')
  );
  if (invalidFile) {
    return {
      valid: false,
      error: `"${invalidFile.name}" não é um PDF válido.`,
      errorCode: 'invalid_type',
    };
  }

  return { valid: true };
}

/**
 * Validates adding new files to existing list
 */
export function validateAddFiles(
  existingFiles: File[],
  newFiles: File[],
  plan: UserPlan = 'free'
): ValidationResult {
  const allFiles = [...existingFiles, ...newFiles];
  return validateFiles(allFiles, plan);
}

/**
 * Get limits for a specific plan
 */
export function getLimits(plan: UserPlan) {
  return FILE_LIMITS[plan];
}

/**
 * Format file size to human-readable string
 */
export function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

/**
 * Calculate total size of files
 */
export function calculateTotalSize(files: File[]): number {
  return files.reduce((sum, f) => sum + f.size, 0);
}
