// Error messages mapping for user-friendly display
// All messages in Portuguese (Brazilian)

export const ERROR_MESSAGES: Record<string, string> = {
  // Validation errors
  invalid_type: 'Só aceitamos arquivos PDF. Verifique o formato dos arquivos.',
  max_files: 'Você atingiu o limite de arquivos. Remova alguns ou faça upgrade para Premium.',
  max_size: 'Seus arquivos excedem o tamanho permitido. Tente comprimir alguns PDFs.',
  max_file_size: 'Um dos arquivos é muito grande. Comprima-o antes de enviar.',
  min_files: 'Selecione pelo menos 2 arquivos para unir.',

  // Processing errors
  corrupted_pdf: 'Um dos arquivos está corrompido ou não pode ser lido. Tente outro PDF.',
  processing_failed: 'Não conseguimos unir os PDFs. Tente novamente em alguns instantes.',
  timeout: 'O processamento está demorando muito. Tente com arquivos menores.',
  password_protected: 'Um dos arquivos está protegido por senha. Remova a proteção antes de enviar.',

  // Rate limit
  rate_limit: 'Você atingiu o limite de 5 operações por dia. Volte amanhã ou faça upgrade.',
  daily_limit_exceeded: 'Limite diário atingido. Assine Premium para operações ilimitadas.',

  // Network errors
  network_error: 'Erro de conexão. Verifique sua internet e tente novamente.',
  server_error: 'Nossos servidores estão com problemas. Tente novamente em alguns minutos.',
  upload_failed: 'Falha ao enviar arquivo. Verifique sua conexão e tente novamente.',

  // Authentication
  unauthorized: 'Sessão expirada. Faça login novamente.',
  forbidden: 'Você não tem permissão para esta ação.',

  // Default
  default: 'Algo deu errado. Por favor, tente novamente.',
  unknown: 'Erro desconhecido. Entre em contato com o suporte.',
};

/**
 * Get user-friendly error message from error code
 */
export function getErrorMessage(errorCode?: string): string {
  if (!errorCode) return ERROR_MESSAGES.default;
  return ERROR_MESSAGES[errorCode] || ERROR_MESSAGES.default;
}

/**
 * Get error message from API response
 */
export function getApiErrorMessage(response: {
  error?: string;
  message?: string;
  code?: string;
}): string {
  // Try to get message from different response formats
  if (response.code) {
    return getErrorMessage(response.code);
  }
  if (response.error && ERROR_MESSAGES[response.error]) {
    return ERROR_MESSAGES[response.error];
  }
  if (response.message) {
    return response.message;
  }
  return ERROR_MESSAGES.default;
}
