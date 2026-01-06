/**
 * Merge PDF Tool Component
 *
 * Main tool component for the PDF merge functionality.
 * Uses Zustand store (useMergePdf) for state management.
 *
 * Features:
 * - Drag and drop file upload
 * - Sortable file list with drag-to-reorder
 * - Auto-download toggle option
 * - Error handling with dismissible alerts
 * - Success view with download button
 *
 * Component flow:
 * 1. FileUploader - Accept PDF files
 * 2. FileList - Display and reorder files
 * 3. MergeButton - Process files
 * 4. SuccessView - Show result when complete
 *
 * @returns Merge PDF tool interface
 */
'use client';

import { Card, CardContent } from '@/components/ui/card';
import { Switch } from '@/components/ui/switch';
import { Label } from '@/components/ui/label';
import { useMergePdf } from '@/lib/stores/useMergePdf';
import { FileUploader } from './FileUploader';
import { FileList } from './FileList';
import { MergeButton } from './MergeButton';
import { SuccessView } from './SuccessView';
import { ErrorAlert } from './ErrorAlert';

/**
 * MergePdfTool - Main merge PDF tool component
 *
 * Responsive layout:
 * - Card container with max-width 4xl
 * - Centered on page with auto margins
 *
 * @returns Card component with merge tool interface
 */
export function MergePdfTool() {
  const {
    files,
    error,
    resultUrl,
    autoDownload,
    setAutoDownload,
    reset,
  } = useMergePdf();

  // Se tem resultado, mostrar tela de sucesso
  if (resultUrl) {
    return <SuccessView />;
  }

  return (
    <Card className="max-w-4xl mx-auto">
      <CardContent className="pt-6 space-y-6">
        {/* Erro */}
        {error && <ErrorAlert error={error} onDismiss={() => reset()} />}

        {/* Upload */}
        <FileUploader />

        {/* Lista de Arquivos */}
        {files.length > 0 && (
          <>
            <FileList />

            {/* Configurações */}
            <div className="flex items-center justify-between p-4 bg-muted/50 rounded-lg">
              <div className="space-y-0.5">
                <Label htmlFor="auto-download" className="text-sm font-medium">
                  Download automático
                </Label>
                <p className="text-xs text-muted-foreground">
                  Baixar arquivo assim que estiver pronto
                </p>
              </div>
              <Switch
                id="auto-download"
                checked={autoDownload}
                onCheckedChange={setAutoDownload}
              />
            </div>

            {/* Botão de Merge */}
            <MergeButton />
          </>
        )}
      </CardContent>
    </Card>
  );
}
