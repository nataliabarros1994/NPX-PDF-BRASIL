/**
 * Download Card Component
 *
 * Success state display after PDF processing completes.
 * Shows file info and download button.
 *
 * Features:
 * - Success celebration UI with icon
 * - File information (name, size, page count)
 * - Expiration countdown warning
 * - Primary download button
 * - Reset button for new files
 *
 * File retention:
 * - Free tier: 1 hour
 * - Premium: 24 hours
 *
 * @example
 * <DownloadCard
 *   downloadUrl="/api/download/abc123"
 *   fileName="merged.pdf"
 *   fileSize={1024000}
 *   pageCount={15}
 *   expiresAt="2024-01-05T12:00:00Z"
 *   onReset={() => resetForm()}
 * />
 */
'use client';

import { Download, RefreshCw, Clock, FileText } from 'lucide-react';

/**
 * Props for DownloadCard component
 */
interface DownloadCardProps {
  /** URL to download the processed file */
  downloadUrl: string;
  /** Display name for the file (default: "arquivo.pdf") */
  fileName?: string;
  /** File size in bytes */
  fileSize?: number;
  /** Number of pages in the PDF */
  pageCount?: number;
  /** ISO date string when file expires */
  expiresAt?: string;
  /** Callback to reset and process new files */
  onReset: () => void;
}

export function DownloadCard({
  downloadUrl,
  fileName = 'arquivo.pdf',
  fileSize,
  pageCount,
  expiresAt,
  onReset,
}: DownloadCardProps) {
  const formatFileSize = (bytes: number) => {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
  };

  const formatTimeRemaining = (expiresAt: string) => {
    const expires = new Date(expiresAt);
    const now = new Date();
    const diffMs = expires.getTime() - now.getTime();
    const diffMins = Math.floor(diffMs / 60000);

    if (diffMins < 60) return `${diffMins} minuto${diffMins !== 1 ? 's' : ''}`;
    const diffHours = Math.floor(diffMins / 60);
    return `${diffHours} hora${diffHours !== 1 ? 's' : ''}`;
  };

  return (
    <div className="bg-green-50 border border-green-200 rounded-xl p-6">
      {/* Success header */}
      <div className="text-center mb-6">
        <div className="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <FileText className="w-8 h-8 text-green-600" />
        </div>
        <h3 className="text-xl font-bold text-green-800">
          Arquivo pronto!
        </h3>
        <p className="text-green-600 mt-1">
          Seu arquivo foi processado com sucesso
        </p>
      </div>

      {/* File info */}
      <div className="bg-white rounded-lg p-4 mb-4">
        <div className="flex items-center gap-3">
          <div className="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center">
            <FileText className="w-6 h-6 text-blue-600" />
          </div>
          <div className="flex-1 min-w-0">
            <p className="font-medium text-gray-900 truncate">{fileName}</p>
            <div className="flex items-center gap-2 text-sm text-gray-500">
              {fileSize && <span>{formatFileSize(fileSize)}</span>}
              {pageCount && (
                <>
                  <span>•</span>
                  <span>{pageCount} página{pageCount > 1 ? 's' : ''}</span>
                </>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Expiration warning */}
      {expiresAt && (
        <div className="flex items-center gap-2 text-sm text-amber-700 bg-amber-50 rounded-lg p-3 mb-4">
          <Clock className="w-4 h-4 flex-shrink-0" />
          <span>
            Este arquivo expira em {formatTimeRemaining(expiresAt)}.
            Baixe agora!
          </span>
        </div>
      )}

      {/* Action buttons */}
      <div className="space-y-3">
        <a
          href={downloadUrl}
          download={fileName}
          className="
            w-full py-4 px-6 rounded-xl font-semibold text-lg
            flex items-center justify-center gap-2
            bg-green-600 text-white hover:bg-green-700
            transition-colors shadow-lg shadow-green-600/25
          "
        >
          <Download className="w-5 h-5" />
          <span>Baixar arquivo</span>
        </a>

        <button
          onClick={onReset}
          className="
            w-full py-3 px-6 rounded-xl font-medium
            flex items-center justify-center gap-2
            bg-white text-gray-700 border border-gray-300
            hover:bg-gray-50 transition-colors
          "
        >
          <RefreshCw className="w-4 h-4" />
          <span>Processar novos arquivos</span>
        </button>
      </div>
    </div>
  );
}
