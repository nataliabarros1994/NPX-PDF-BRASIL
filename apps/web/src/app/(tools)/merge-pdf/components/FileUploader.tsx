// app/merge-pdf/components/FileUploader.tsx

'use client';

import { useCallback } from 'react';
import { useDropzone } from 'react-dropzone';
import { Upload, FileText } from 'lucide-react';
import { useMergePdf } from '@/lib/stores/useMergePdf';
import { FILE_LIMITS, canAddMoreFiles, getRemainingSpace } from '@/lib/validators/fileValidation';
import { formatFileSize } from '@/lib/utils/formatFileSize';
import { usePlan } from '@/hooks/usePlan';

export function FileUploader() {
  const { files, addFiles } = useMergePdf();
  const plan = usePlan();
  const limits = FILE_LIMITS[plan];

  const onDrop = useCallback(
    (acceptedFiles: File[]) => {
      if (acceptedFiles.length > 0) {
        addFiles(acceptedFiles);
      }
    },
    [addFiles]
  );

  const canAdd = canAddMoreFiles(files, plan);
  const remainingSpace = getRemainingSpace(files, plan);
  const remainingFiles = limits.maxFiles - files.length;

  const { getRootProps, getInputProps, isDragActive, isDragReject } =
    useDropzone({
      onDrop,
      accept: { 'application/pdf': ['.pdf'] },
      maxFiles: remainingFiles,
      maxSize: Math.min(limits.maxFileSize, remainingSpace),
      disabled: !canAdd,
      multiple: true,
    });

  return (
    <div
      {...getRootProps()}
      className={`
        border-2 border-dashed rounded-xl p-8 text-center cursor-pointer transition-all
        ${isDragActive && !isDragReject ? 'border-primary bg-primary/5 scale-[1.02]' : ''}
        ${isDragReject ? 'border-destructive bg-destructive/5' : ''}
        ${!isDragActive && !isDragReject ? 'border-muted-foreground/25 hover:border-primary/50 hover:bg-muted/50' : ''}
        ${!canAdd ? 'opacity-50 cursor-not-allowed' : ''}
      `}
    >
      <input {...getInputProps()} />

      <div className="flex flex-col items-center gap-4">
        <div
          className={`
            w-16 h-16 rounded-full flex items-center justify-center transition-colors
            ${isDragActive ? 'bg-primary/10 text-primary' : 'bg-muted text-muted-foreground'}
          `}
        >
          {isDragActive ? (
            <FileText className="w-8 h-8" />
          ) : (
            <Upload className="w-8 h-8" />
          )}
        </div>

        {!canAdd ? (
          <div>
            <p className="text-lg font-medium text-muted-foreground">
              Limite de arquivos atingido
            </p>
            <p className="text-sm text-muted-foreground mt-1">
              Remova alguns arquivos ou faça upgrade para Premium
            </p>
          </div>
        ) : isDragActive && !isDragReject ? (
          <div>
            <p className="text-lg font-medium text-primary">
              Solte os arquivos aqui
            </p>
          </div>
        ) : isDragReject ? (
          <div>
            <p className="text-lg font-medium text-destructive">
              Arquivo não suportado
            </p>
            <p className="text-sm text-destructive/80 mt-1">
              Só aceitamos arquivos PDF
            </p>
          </div>
        ) : (
          <div>
            <p className="text-lg font-medium">Arraste seus PDFs aqui</p>
            <p className="text-muted-foreground mt-1">ou clique para selecionar</p>
          </div>
        )}

        <div className="text-sm text-muted-foreground space-y-1">
          <p>Formato aceito: PDF</p>
          <p>
            Tamanho máximo: {formatFileSize(limits.maxFileSize)} por arquivo
          </p>
          <p className="font-medium">
            {files.length}/{limits.maxFiles} arquivos
          </p>
        </div>
      </div>
    </div>
  );
}
