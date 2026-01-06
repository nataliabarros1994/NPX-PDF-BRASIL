// components/tools/ToolTemplate.tsx
// Template reutilizavel para todas as ferramentas PDF

'use client';

import { useState, useCallback, useMemo } from 'react';
import { useDropzone, Accept } from 'react-dropzone';
import {
  DndContext,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  DragEndEvent,
} from '@dnd-kit/core';
import {
  arrayMove,
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import {
  Upload,
  FileText,
  GripVertical,
  X,
  Loader2,
  Download,
  RefreshCw,
  Clock,
  CheckCircle,
  AlertCircle,
  Cog,
  Image,
  FileSpreadsheet,
  Presentation,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Progress } from '@/components/ui/progress';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { formatFileSize } from '@/lib/utils/formatFileSize';

// ============================================================================
// Types
// ============================================================================

export interface ToolFile {
  id: string;
  file: File;
  name: string;
  size: number;
  status: 'pending' | 'uploading' | 'uploaded' | 'error';
  uploadProgress?: number;
  uploadedId?: string; // ID retornado pelo backend apos upload
  errorMessage?: string;
}

export type ProcessingPhase = 'idle' | 'uploading' | 'processing' | 'completed' | 'failed';

export interface ProcessingState {
  phase: ProcessingPhase;
  progress: number;
  currentFile?: number;
  totalFiles?: number;
  error?: string;
  resultUrl?: string;
  resultFileName?: string;
  expiresAt?: string;
}

export interface ToolTemplateProps {
  // Metadata
  toolId: string;
  toolName: string;
  toolDescription: string;

  // File constraints
  accept: Accept;
  maxFiles?: number;
  maxFileSize?: number; // em bytes
  minFiles?: number;

  // Features
  allowReorder?: boolean;
  showFileCount?: boolean;

  // Custom config panel (opcional)
  configPanel?: React.ReactNode;

  // Processing callbacks
  onUploadFile: (file: File) => Promise<{ id: string; pageCount?: number }>;
  onProcess: (fileIds: string[], config?: Record<string, unknown>) => Promise<{ jobId: string }>;
  onPollStatus: (jobId: string) => Promise<{
    status: 'queued' | 'processing' | 'completed' | 'failed';
    progress: number;
    downloadUrl?: string;
    fileName?: string;
    expiresAt?: string;
    error?: string;
  }>;

  // Config state (opcional - gerenciado externamente)
  config?: Record<string, unknown>;

  // Labels customizaveis
  labels?: {
    uploadTitle?: string;
    uploadSubtitle?: string;
    processButton?: string;
    processingText?: string;
    successTitle?: string;
    successSubtitle?: string;
    downloadButton?: string;
    resetButton?: string;
  };
}

// ============================================================================
// File Icon Helper
// ============================================================================

function getFileIcon(mimeType: string) {
  if (mimeType.includes('pdf')) return FileText;
  if (mimeType.includes('image')) return Image;
  if (mimeType.includes('spreadsheet') || mimeType.includes('excel')) return FileSpreadsheet;
  if (mimeType.includes('presentation') || mimeType.includes('powerpoint')) return Presentation;
  return FileText;
}

// ============================================================================
// Sortable File Item Component
// ============================================================================

interface SortableFileItemProps {
  file: ToolFile;
  index: number;
  onRemove: (id: string) => void;
  showHandle: boolean;
  disabled: boolean;
}

function SortableFileItem({ file, index, onRemove, showHandle, disabled }: SortableFileItemProps) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: file.id, disabled });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  };

  const FileIcon = getFileIcon(file.file.type);

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`
        flex items-center gap-3 p-3 bg-card border rounded-lg
        ${isDragging ? 'shadow-lg border-primary z-10 opacity-90' : 'shadow-sm'}
        ${file.status === 'error' ? 'border-destructive bg-destructive/5' : ''}
        ${file.status === 'uploading' ? 'opacity-70' : ''}
      `}
    >
      {/* Drag handle */}
      {showHandle && (
        <button
          {...attributes}
          {...listeners}
          className="p-1 text-muted-foreground hover:text-foreground cursor-grab active:cursor-grabbing disabled:cursor-not-allowed disabled:opacity-50"
          disabled={disabled}
          aria-label="Arrastar para reordenar"
        >
          <GripVertical className="w-5 h-5" />
        </button>
      )}

      {/* Order number */}
      <div className="flex-shrink-0 w-7 h-7 rounded-full bg-primary/10 flex items-center justify-center">
        <span className="text-sm font-semibold text-primary">{index + 1}</span>
      </div>

      {/* File icon */}
      <div className="w-10 h-10 bg-muted rounded-lg flex items-center justify-center flex-shrink-0">
        {file.status === 'uploading' ? (
          <Loader2 className="w-5 h-5 text-primary animate-spin" />
        ) : (
          <FileIcon className="w-5 h-5 text-muted-foreground" />
        )}
      </div>

      {/* File info */}
      <div className="flex-1 min-w-0">
        <p className="font-medium truncate">{file.name}</p>
        <div className="flex items-center gap-2 text-sm text-muted-foreground">
          <span>{formatFileSize(file.size)}</span>
          {file.status === 'uploading' && file.uploadProgress !== undefined && (
            <>
              <span>•</span>
              <span>{file.uploadProgress}%</span>
            </>
          )}
          {file.status === 'uploaded' && (
            <>
              <span>•</span>
              <CheckCircle className="w-3 h-3 text-green-600" />
            </>
          )}
        </div>
        {file.errorMessage && (
          <p className="text-sm text-destructive mt-1">{file.errorMessage}</p>
        )}
      </div>

      {/* Remove button */}
      <Button
        variant="ghost"
        size="sm"
        onClick={() => onRemove(file.id)}
        disabled={disabled}
        className="flex-shrink-0 h-8 w-8 p-0 text-muted-foreground hover:text-destructive hover:bg-destructive/10"
        aria-label={`Remover ${file.name}`}
      >
        <X className="w-4 h-4" />
      </Button>
    </div>
  );
}

// ============================================================================
// Phase Info Helper
// ============================================================================

function getPhaseInfo(phase: ProcessingPhase, progress: number) {
  switch (phase) {
    case 'uploading':
      return {
        label: 'Enviando arquivos...',
        icon: <Upload className="w-4 h-4 mr-2 animate-pulse" />,
      };
    case 'processing':
      return {
        label: 'Processando...',
        icon: <Cog className="w-4 h-4 mr-2 animate-spin" />,
      };
    case 'completed':
      return {
        label: 'Concluido!',
        icon: <CheckCircle className="w-4 h-4 mr-2 text-green-600" />,
      };
    case 'failed':
      return {
        label: 'Erro',
        icon: <AlertCircle className="w-4 h-4 mr-2 text-destructive" />,
      };
    default:
      return { label: '', icon: null };
  }
}

// ============================================================================
// Main ToolTemplate Component
// ============================================================================

export function ToolTemplate({
  toolId,
  toolName,
  toolDescription,
  accept,
  maxFiles = 50,
  maxFileSize = 50 * 1024 * 1024, // 50MB default
  minFiles = 1,
  allowReorder = false,
  showFileCount = true,
  configPanel,
  onUploadFile,
  onProcess,
  onPollStatus,
  config,
  labels = {},
}: ToolTemplateProps) {
  // State
  const [files, setFiles] = useState<ToolFile[]>([]);
  const [processing, setProcessing] = useState<ProcessingState>({
    phase: 'idle',
    progress: 0,
  });

  // Default labels
  const {
    uploadTitle = 'Arraste seus arquivos aqui',
    uploadSubtitle = 'ou clique para selecionar',
    processButton = 'Processar',
    processingText = 'Processando...',
    successTitle = 'Processado com sucesso!',
    successSubtitle = 'Seu arquivo esta pronto para download',
    downloadButton = 'Baixar arquivo',
    resetButton = 'Processar novos',
  } = labels;

  // Sensors for dnd-kit
  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  const fileIds = useMemo(() => files.map(f => f.id), [files]);

  // File handlers
  const handleFilesSelected = useCallback((acceptedFiles: File[]) => {
    const newFiles: ToolFile[] = acceptedFiles.map(file => ({
      id: `file-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,
      file,
      name: file.name,
      size: file.size,
      status: 'pending' as const,
    }));

    setFiles(prev => [...prev, ...newFiles].slice(0, maxFiles));
    setProcessing({ phase: 'idle', progress: 0 });
  }, [maxFiles]);

  const removeFile = useCallback((id: string) => {
    setFiles(prev => prev.filter(f => f.id !== id));
  }, []);

  const handleDragEnd = useCallback((event: DragEndEvent) => {
    const { active, over } = event;

    if (over && active.id !== over.id) {
      setFiles(prev => {
        const oldIndex = prev.findIndex(f => f.id === active.id);
        const newIndex = prev.findIndex(f => f.id === over.id);
        return arrayMove(prev, oldIndex, newIndex);
      });
    }
  }, []);

  // Dropzone config
  const {
    getRootProps,
    getInputProps,
    isDragActive,
    isDragReject,
  } = useDropzone({
    onDrop: handleFilesSelected,
    accept,
    maxFiles: maxFiles - files.length,
    maxSize: maxFileSize,
    disabled: processing.phase !== 'idle' || files.length >= maxFiles,
    multiple: maxFiles > 1,
  });

  // Process files
  const handleProcess = useCallback(async () => {
    if (files.length < minFiles) return;

    const POLL_INTERVAL = 1500;
    const MAX_ATTEMPTS = 120;

    try {
      // Phase 1: Upload files (0-40%)
      setProcessing({ phase: 'uploading', progress: 5 });
      const uploadedIds: string[] = [];
      const progressPerFile = 35 / files.length;

      for (let i = 0; i < files.length; i++) {
        const file = files[i];

        setFiles(prev =>
          prev.map(f =>
            f.id === file.id ? { ...f, status: 'uploading' as const, uploadProgress: 0 } : f
          )
        );

        try {
          const result = await onUploadFile(file.file);
          uploadedIds.push(result.id);

          setFiles(prev =>
            prev.map(f =>
              f.id === file.id
                ? { ...f, status: 'uploaded' as const, uploadProgress: 100, uploadedId: result.id }
                : f
            )
          );
        } catch (error) {
          setFiles(prev =>
            prev.map(f =>
              f.id === file.id
                ? { ...f, status: 'error' as const, errorMessage: 'Falha no upload' }
                : f
            )
          );
          throw new Error('upload_failed');
        }

        setProcessing(prev => ({
          ...prev,
          progress: Math.round(5 + (i + 1) * progressPerFile),
          currentFile: i + 1,
          totalFiles: files.length,
        }));
      }

      // Phase 2: Start job (40-50%)
      setProcessing(prev => ({ ...prev, phase: 'processing', progress: 45 }));
      const { jobId } = await onProcess(uploadedIds, config);
      setProcessing(prev => ({ ...prev, progress: 50 }));

      // Phase 3: Poll status (50-95%)
      let attempts = 0;
      let completed = false;

      while (!completed && attempts < MAX_ATTEMPTS) {
        await new Promise(resolve => setTimeout(resolve, POLL_INTERVAL));
        attempts++;

        const status = await onPollStatus(jobId);

        if (status.progress) {
          const mappedProgress = 50 + Math.round(status.progress * 0.45);
          setProcessing(prev => ({
            ...prev,
            progress: Math.min(mappedProgress, 95),
          }));
        }

        if (status.status === 'completed') {
          completed = true;
          setProcessing({
            phase: 'completed',
            progress: 100,
            resultUrl: status.downloadUrl,
            resultFileName: status.fileName || `${toolId}-result.pdf`,
            expiresAt: status.expiresAt,
          });
          return;
        }

        if (status.status === 'failed') {
          throw new Error(status.error || 'processing_failed');
        }
      }

      if (!completed) {
        throw new Error('timeout');
      }
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Erro desconhecido';
      setProcessing({
        phase: 'failed',
        progress: 0,
        error: errorMessage,
      });
    }
  }, [files, minFiles, onUploadFile, onProcess, onPollStatus, config, toolId]);

  // Download result
  const handleDownload = useCallback(async () => {
    if (!processing.resultUrl) return;

    try {
      const response = await fetch(processing.resultUrl, { credentials: 'include' });
      if (!response.ok) throw new Error('Download failed');

      const blob = await response.blob();
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = processing.resultFileName || 'download.pdf';
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.URL.revokeObjectURL(url);
    } catch {
      window.open(processing.resultUrl, '_blank');
    }
  }, [processing.resultUrl, processing.resultFileName]);

  // Reset
  const handleReset = useCallback(() => {
    setFiles([]);
    setProcessing({ phase: 'idle', progress: 0 });
  }, []);

  // Computed values
  const canProcess = files.length >= minFiles && processing.phase === 'idle';
  const isProcessing = processing.phase === 'uploading' || processing.phase === 'processing';
  const isCompleted = processing.phase === 'completed';
  const isFailed = processing.phase === 'failed';
  const phaseInfo = getPhaseInfo(processing.phase, processing.progress);

  const acceptedExtensions = Object.values(accept).flat().join(', ');

  // ============================================================================
  // Render: Success View
  // ============================================================================

  if (isCompleted) {
    const isExpired = processing.expiresAt
      ? new Date(processing.expiresAt) <= new Date()
      : false;

    return (
      <Card className="max-w-4xl mx-auto border-green-200 bg-green-50/50">
        <CardContent className="pt-6">
          <div className="text-center mb-6">
            <div className="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
              <CheckCircle className="w-8 h-8 text-green-600" />
            </div>
            <h3 className="text-xl font-bold text-green-800">{successTitle}</h3>
            <p className="text-green-600 mt-1">{successSubtitle}</p>
          </div>

          <div className="bg-white rounded-lg p-4 mb-4 shadow-sm">
            <div className="flex items-center gap-3">
              <div className="w-12 h-12 bg-red-50 rounded-lg flex items-center justify-center flex-shrink-0">
                <FileText className="w-6 h-6 text-red-600" />
              </div>
              <div className="flex-1 min-w-0">
                <p className="font-medium truncate">{processing.resultFileName}</p>
                <p className="text-sm text-muted-foreground">Arquivo processado</p>
              </div>
            </div>
          </div>

          {processing.expiresAt && (
            <div
              className={`flex items-center gap-2 text-sm rounded-lg p-3 mb-4 ${
                isExpired ? 'text-red-700 bg-red-50' : 'text-amber-700 bg-amber-50'
              }`}
            >
              <Clock className="w-4 h-4 flex-shrink-0" />
              <span>
                {isExpired
                  ? 'Este link expirou. Processe os arquivos novamente.'
                  : 'Este arquivo expira em breve. Baixe agora!'}
              </span>
            </div>
          )}

          <div className="space-y-3">
            <Button
              onClick={handleDownload}
              disabled={isExpired}
              size="lg"
              className="w-full text-lg py-6 bg-green-600 hover:bg-green-700"
            >
              <Download className="w-5 h-5 mr-2" />
              {downloadButton}
            </Button>

            <Button
              variant="outline"
              size="lg"
              onClick={handleReset}
              className="w-full"
            >
              <RefreshCw className="w-4 h-4 mr-2" />
              {resetButton}
            </Button>
          </div>
        </CardContent>
      </Card>
    );
  }

  // ============================================================================
  // Render: Main View
  // ============================================================================

  return (
    <Card className="max-w-4xl mx-auto">
      <CardContent className="pt-6 space-y-6">
        {/* Error Alert */}
        {isFailed && processing.error && (
          <Alert variant="destructive">
            <AlertCircle className="h-4 w-4" />
            <AlertTitle>Erro ao processar</AlertTitle>
            <AlertDescription className="flex items-center justify-between">
              <span>{processing.error}</span>
              <Button variant="outline" size="sm" onClick={handleReset}>
                Tentar novamente
              </Button>
            </AlertDescription>
          </Alert>
        )}

        {/* Upload Zone */}
        <div
          {...getRootProps()}
          className={`
            border-2 border-dashed rounded-xl p-8 text-center cursor-pointer transition-all
            ${isDragActive && !isDragReject ? 'border-primary bg-primary/5 scale-[1.02]' : ''}
            ${isDragReject ? 'border-destructive bg-destructive/5' : ''}
            ${!isDragActive && !isDragReject ? 'border-muted-foreground/25 hover:border-primary/50 hover:bg-muted/50' : ''}
            ${isProcessing || files.length >= maxFiles ? 'opacity-50 cursor-not-allowed' : ''}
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

            {files.length >= maxFiles ? (
              <div>
                <p className="text-lg font-medium text-muted-foreground">
                  Limite de arquivos atingido
                </p>
              </div>
            ) : isDragActive && !isDragReject ? (
              <div>
                <p className="text-lg font-medium text-primary">Solte os arquivos aqui</p>
              </div>
            ) : isDragReject ? (
              <div>
                <p className="text-lg font-medium text-destructive">Arquivo nao suportado</p>
              </div>
            ) : (
              <div>
                <p className="text-lg font-medium">{uploadTitle}</p>
                <p className="text-muted-foreground mt-1">{uploadSubtitle}</p>
              </div>
            )}

            <div className="text-sm text-muted-foreground space-y-1">
              <p>Formatos aceitos: {acceptedExtensions}</p>
              <p>Tamanho maximo: {formatFileSize(maxFileSize)} por arquivo</p>
              {showFileCount && (
                <p className="font-medium">
                  {files.length}/{maxFiles} arquivos
                </p>
              )}
            </div>
          </div>
        </div>

        {/* File List */}
        {files.length > 0 && (
          <div>
            <div className="flex items-center justify-between mb-3">
              <h3 className="font-medium">
                {files.length} arquivo{files.length > 1 ? 's' : ''} selecionado
                {files.length > 1 ? 's' : ''}
              </h3>
              {allowReorder && files.length > 1 && (
                <p className="text-sm text-muted-foreground">Arraste para reordenar</p>
              )}
            </div>

            <DndContext
              sensors={sensors}
              collisionDetection={closestCenter}
              onDragEnd={handleDragEnd}
            >
              <SortableContext items={fileIds} strategy={verticalListSortingStrategy}>
                <div className="space-y-2">
                  {files.map((file, index) => (
                    <SortableFileItem
                      key={file.id}
                      file={file}
                      index={index}
                      onRemove={removeFile}
                      showHandle={allowReorder && files.length > 1}
                      disabled={isProcessing}
                    />
                  ))}
                </div>
              </SortableContext>
            </DndContext>
          </div>
        )}

        {/* Config Panel */}
        {configPanel && files.length > 0 && !isProcessing && (
          <div className="p-4 bg-muted/50 rounded-lg">{configPanel}</div>
        )}

        {/* Progress / Process Button */}
        {files.length > 0 && (
          <div className="space-y-4">
            {isProcessing && (
              <div className="space-y-3">
                <div className="flex items-center justify-between text-sm">
                  <span className="flex items-center text-muted-foreground">
                    {phaseInfo.icon}
                    {phaseInfo.label}
                    {processing.currentFile && processing.totalFiles && (
                      <span className="ml-1">
                        ({processing.currentFile}/{processing.totalFiles})
                      </span>
                    )}
                  </span>
                  <span className="font-medium tabular-nums">{processing.progress}%</span>
                </div>
                <Progress value={processing.progress} className="h-2" />
                <p className="text-xs text-muted-foreground text-center">
                  Nao feche esta pagina durante o processamento
                </p>
              </div>
            )}

            <Button
              onClick={handleProcess}
              disabled={!canProcess}
              size="lg"
              className="w-full text-lg py-6"
            >
              {isProcessing ? (
                <>
                  <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                  {processingText}
                </>
              ) : (
                <>
                  <Cog className="w-5 h-5 mr-2" />
                  {processButton} {files.length > 0 && `(${files.length})`}
                </>
              )}
            </Button>

            {files.length < minFiles && !isProcessing && (
              <p className="text-center text-sm text-muted-foreground">
                Adicione pelo menos {minFiles} arquivo{minFiles > 1 ? 's' : ''}
              </p>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  );
}

export default ToolTemplate;
