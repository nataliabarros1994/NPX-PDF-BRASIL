/**
 * File Uploader Component
 *
 * Reusable drag-and-drop file upload component using react-dropzone.
 * Used across all PDF tool pages for file input.
 *
 * Features:
 * - Drag and drop support
 * - Click to select files
 * - File type validation via accept prop
 * - Max file size validation
 * - Max files limit validation
 * - Visual feedback for drag states (active, reject)
 * - Disabled state support
 *
 * Visual states:
 * - Default: Gray dashed border
 * - Drag active: Blue border and background
 * - Drag reject: Red border and background
 * - Disabled: Reduced opacity
 *
 * @example
 * <FileUploader
 *   accept={{ 'application/pdf': ['.pdf'] }}
 *   maxFiles={20}
 *   maxSize={50 * 1024 * 1024}
 *   onFilesSelected={(files) => handleFiles(files)}
 * />
 */
'use client';

import { useCallback } from 'react';
import { useDropzone, Accept } from 'react-dropzone';
import { Upload, FileText, Image, FileSpreadsheet, Presentation } from 'lucide-react';

/**
 * Props for the FileUploader component
 */
interface FileUploaderProps {
  /** Accepted file types in react-dropzone Accept format */
  accept: Accept;
  /** Maximum number of files allowed (default: 50) */
  maxFiles?: number;
  /** Maximum file size in bytes (default: 15MB) */
  maxSize?: number;
  /** Callback when files are selected/dropped */
  onFilesSelected: (files: File[]) => void;
  /** Whether the uploader is disabled */
  disabled?: boolean;
}

const FILE_ICONS: Record<string, React.ElementType> = {
  'application/pdf': FileText,
  'image/jpeg': Image,
  'image/png': Image,
  'image/webp': Image,
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document': FileText,
  'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet': FileSpreadsheet,
  'application/vnd.openxmlformats-officedocument.presentationml.presentation': Presentation,
};

export function FileUploader({
  accept,
  maxFiles = 50,
  maxSize = 15 * 1024 * 1024, // 15MB default
  onFilesSelected,
  disabled = false,
}: FileUploaderProps) {
  const onDrop = useCallback((acceptedFiles: File[]) => {
    if (acceptedFiles.length > 0) {
      onFilesSelected(acceptedFiles);
    }
  }, [onFilesSelected]);

  const {
    getRootProps,
    getInputProps,
    isDragActive,
    isDragReject,
  } = useDropzone({
    onDrop,
    accept,
    maxFiles,
    maxSize,
    disabled,
    multiple: maxFiles > 1,
  });

  // Get accepted file extensions for display
  const acceptedExtensions = Object.values(accept).flat().join(', ');

  return (
    <div
      {...getRootProps()}
      className={`
        border-2 border-dashed rounded-xl p-8 text-center cursor-pointer transition-colors
        ${isDragActive && !isDragReject ? 'border-blue-500 bg-blue-50' : ''}
        ${isDragReject ? 'border-red-500 bg-red-50' : ''}
        ${!isDragActive && !isDragReject ? 'border-gray-300 hover:border-blue-400 hover:bg-gray-50' : ''}
        ${disabled ? 'opacity-50 cursor-not-allowed' : ''}
      `}
    >
      <input {...getInputProps()} />

      <div className="flex flex-col items-center gap-4">
        <div className={`
          w-16 h-16 rounded-full flex items-center justify-center
          ${isDragActive ? 'bg-blue-100 text-blue-600' : 'bg-gray-100 text-gray-400'}
        `}>
          <Upload className="w-8 h-8" />
        </div>

        {isDragActive && !isDragReject ? (
          <div>
            <p className="text-lg font-medium text-blue-600">Solte os arquivos aqui</p>
          </div>
        ) : isDragReject ? (
          <div>
            <p className="text-lg font-medium text-red-600">Arquivo não suportado</p>
          </div>
        ) : (
          <div>
            <p className="text-lg font-medium text-gray-700">
              Arraste e solte seus arquivos aqui
            </p>
            <p className="text-gray-500 mt-1">
              ou clique para selecionar
            </p>
          </div>
        )}

        <div className="text-sm text-gray-400">
          <p>Formatos aceitos: {acceptedExtensions}</p>
          <p>Tamanho máximo: {Math.round(maxSize / 1024 / 1024)}MB por arquivo</p>
          {maxFiles > 1 && <p>Máximo de {maxFiles} arquivos</p>}
        </div>
      </div>
    </div>
  );
}
