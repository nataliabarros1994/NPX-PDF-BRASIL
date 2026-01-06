// lib/utils/errorMessages.ts

import type { UserPlan } from '@/lib/types/merge.types';
import { FILE_LIMITS } from '@/lib/validators/fileValidation';

type ErrorCode =
  | 'max_files'
  | 'max_total_size'
  | 'max_file_size'
  | 'invalid_type'
  | 'min_files'
  | 'no_files'
  | 'corrupted_pdf'
  | 'processing_failed'
  | 'timeout'
  | 'password_protected'
  | 'rate_limit'
  | 'network_error'
  | 'server_error'
  | 'upload_failed'
  | 'unauthorized'
  | 'default';

/**
 * Get user-friendly error message based on error code and plan
 */
export function getErrorMessage(
  errorCode: string | undefined,
  plan: UserPlan = 'free'
): string {
  const limits = FILE_LIMITS[plan];
  const maxFilesMB = Math.round(limits.maxFileSize / (1024 * 1024));
  const maxTotalMB = Math.round(limits.maxTotalSize / (1024 * 1024));

  const messages: Record<ErrorCode, string> = {
    // Validation errors
    max_files: `Máximo de ${limits.maxFiles} arquivos no plano ${plan === 'free' ? 'gratuito' : 'premium'}.`,
    max_total_size: `Seus arquivos excedem ${maxTotalMB} MB. Remova alguns ou comprima-os.`,
    max_file_size: `Um arquivo excede ${maxFilesMB} MB. Comprima-o antes de enviar.`,
    invalid_type: 'Só aceitamos arquivos PDF. Verifique o formato.',
    min_files: 'Selecione pelo menos 2 arquivos para unir.',
    no_files: 'Nenhum arquivo selecionado.',

    // Processing errors
    corrupted_pdf: 'Um dos arquivos está corrompido. Tente outro PDF.',
    processing_failed: 'Não conseguimos unir os PDFs. Tente novamente.',
    timeout: 'O processamento está demorando muito. Tente com arquivos menores.',
    password_protected: 'Um dos arquivos está protegido por senha.',

    // Rate limit
    rate_limit:
      plan === 'free'
        ? 'Você atingiu o limite de 5 operações por dia. Volte amanhã ou faça upgrade.'
        : 'Muitas requisições. Aguarde um momento.',

    // Network errors
    network_error: 'Erro de conexão. Verifique sua internet.',
    server_error: 'Nossos servidores estão com problemas. Tente mais tarde.',
    upload_failed: 'Falha ao enviar arquivo. Tente novamente.',

    // Auth
    unauthorized: 'Sessão expirada. Faça login novamente.',

    // Default
    default: 'Algo deu errado. Por favor, tente novamente.',
  };

  return messages[errorCode as ErrorCode] || messages.default;
}
