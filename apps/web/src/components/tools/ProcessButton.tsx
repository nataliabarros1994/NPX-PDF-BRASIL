/**
 * Process Button Component
 *
 * Primary action button for triggering PDF processing operations.
 * Shows loading state with spinner during processing.
 *
 * Features:
 * - Full-width responsive button
 * - Loading state with spinner animation
 * - Disabled state with helper text
 * - Custom labels for different tools
 * - Active press animation
 *
 * @example
 * <ProcessButton
 *   onClick={handleMerge}
 *   disabled={files.length === 0}
 *   loading={isProcessing}
 *   label="Unir PDFs"
 *   loadingLabel="Unindo arquivos..."
 * />
 */
'use client';

import { Loader2, Zap } from 'lucide-react';

/**
 * Props for ProcessButton component
 */
interface ProcessButtonProps {
  /** Click handler to start processing */
  onClick: () => void;
  /** Whether button should be disabled */
  disabled?: boolean;
  /** Whether processing is in progress */
  loading?: boolean;
  /** Button text when idle (default: "Processar") */
  label?: string;
  /** Button text when loading (default: "Processando...") */
  loadingLabel?: string;
}

export function ProcessButton({
  onClick,
  disabled = false,
  loading = false,
  label = 'Processar',
  loadingLabel = 'Processando...',
}: ProcessButtonProps) {
  return (
    <div className="mt-6">
      <button
        onClick={onClick}
        disabled={disabled || loading}
        className={`
          w-full py-4 px-6 rounded-xl font-semibold text-lg
          flex items-center justify-center gap-2
          transition-all duration-200
          ${disabled || loading
            ? 'bg-gray-200 text-gray-400 cursor-not-allowed'
            : 'bg-blue-600 text-white hover:bg-blue-700 active:scale-[0.98] shadow-lg shadow-blue-600/25'
          }
        `}
      >
        {loading ? (
          <>
            <Loader2 className="w-5 h-5 animate-spin" />
            <span>{loadingLabel}</span>
          </>
        ) : (
          <>
            <Zap className="w-5 h-5" />
            <span>{label}</span>
          </>
        )}
      </button>

      {disabled && !loading && (
        <p className="text-center text-sm text-gray-500 mt-2">
          Adicione arquivos para continuar
        </p>
      )}
    </div>
  );
}
