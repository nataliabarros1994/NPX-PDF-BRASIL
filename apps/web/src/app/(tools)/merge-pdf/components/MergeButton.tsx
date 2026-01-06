// app/merge-pdf/components/MergeButton.tsx

'use client';

import { Loader2, Layers, Upload, Cog, CheckCircle } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import { useMergePdf } from '@/lib/stores/useMergePdf';

// Determina a fase atual baseado no progresso
function getPhaseInfo(progress: number): { label: string; icon: React.ReactNode } {
  if (progress <= 40) {
    return {
      label: 'Enviando arquivos...',
      icon: <Upload className="w-4 h-4 mr-2 animate-pulse" />,
    };
  }
  if (progress <= 95) {
    return {
      label: 'Processando PDFs...',
      icon: <Cog className="w-4 h-4 mr-2 animate-spin" />,
    };
  }
  return {
    label: 'Finalizando...',
    icon: <CheckCircle className="w-4 h-4 mr-2" />,
  };
}

export function MergeButton() {
  const { files, isProcessing, progress, mergePdfs } = useMergePdf();

  const canMerge = files.length >= 2 && !isProcessing;
  const phase = getPhaseInfo(progress);

  return (
    <div className="space-y-4">
      {/* Progress bar during processing */}
      {isProcessing && (
        <div className="space-y-3">
          <div className="flex items-center justify-between text-sm">
            <span className="flex items-center text-muted-foreground">
              {phase.icon}
              {phase.label}
            </span>
            <span className="font-medium tabular-nums">{progress}%</span>
          </div>
          <Progress value={progress} className="h-2" />
          <p className="text-xs text-muted-foreground text-center">
            Não feche esta página durante o processamento
          </p>
        </div>
      )}

      {/* Merge button */}
      <Button
        onClick={mergePdfs}
        disabled={!canMerge}
        size="lg"
        className="w-full text-lg py-6"
      >
        {isProcessing ? (
          <>
            <Loader2 className="w-5 h-5 mr-2 animate-spin" />
            Unindo PDFs...
          </>
        ) : (
          <>
            <Layers className="w-5 h-5 mr-2" />
            Unir {files.length > 0 ? `${files.length} PDFs` : 'PDFs'}
          </>
        )}
      </Button>

      {/* Helper text */}
      {files.length < 2 && !isProcessing && (
        <p className="text-center text-sm text-muted-foreground">
          Adicione pelo menos 2 arquivos para unir
        </p>
      )}
    </div>
  );
}
