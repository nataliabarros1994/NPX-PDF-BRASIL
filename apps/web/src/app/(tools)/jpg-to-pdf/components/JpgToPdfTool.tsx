// app/(tools)/jpg-to-pdf/components/JpgToPdfTool.tsx

'use client';

import { useState } from 'react';
import { Label } from '@/components/ui/label';
import { ToolTemplate } from '@/components/tools/ToolTemplate';
import { useToolProcessor } from '@/hooks/useToolProcessor';

type PageSize = 'a4' | 'letter' | 'original' | 'fit';
type Orientation = 'portrait' | 'landscape';

const PAGE_SIZE_OPTIONS: { value: PageSize; label: string; description: string }[] = [
  { value: 'a4', label: 'A4', description: '210 x 297 mm' },
  { value: 'letter', label: 'Carta', description: '216 x 279 mm' },
  { value: 'original', label: 'Original', description: 'Tamanho da imagem' },
  { value: 'fit', label: 'Ajustar', description: 'Imagem preenche a pagina' },
];

const ORIENTATION_OPTIONS: { value: Orientation; label: string; description: string }[] = [
  { value: 'portrait', label: 'Retrato', description: 'Vertical' },
  { value: 'landscape', label: 'Paisagem', description: 'Horizontal' },
];

export function JpgToPdfTool() {
  const [pageSize, setPageSize] = useState<PageSize>('a4');
  const [orientation, setOrientation] = useState<Orientation>('portrait');

  const { uploadFile, processFiles, pollStatus } = useToolProcessor('image-to-pdf');

  const configPanel = (
    <div className="space-y-4">
      <div className="space-y-2">
        <Label>Tamanho da pagina</Label>
        <div className="grid grid-cols-4 gap-2">
          {PAGE_SIZE_OPTIONS.map((option) => (
            <button
              key={option.value}
              type="button"
              onClick={() => setPageSize(option.value)}
              className={`
                p-3 rounded-lg border-2 text-center transition-all
                ${pageSize === option.value
                  ? 'border-primary bg-primary/5'
                  : 'border-muted hover:border-muted-foreground/50'
                }
              `}
            >
              <p className="font-semibold text-sm">{option.label}</p>
              <p className="text-xs text-muted-foreground">{option.description}</p>
            </button>
          ))}
        </div>
      </div>

      {pageSize !== 'original' && pageSize !== 'fit' && (
        <div className="space-y-2">
          <Label>Orientacao</Label>
          <div className="grid grid-cols-2 gap-2">
            {ORIENTATION_OPTIONS.map((option) => (
              <button
                key={option.value}
                type="button"
                onClick={() => setOrientation(option.value)}
                className={`
                  p-3 rounded-lg border-2 text-center transition-all
                  ${orientation === option.value
                    ? 'border-primary bg-primary/5'
                    : 'border-muted hover:border-muted-foreground/50'
                  }
                `}
              >
                <p className="font-semibold">{option.label}</p>
                <p className="text-xs text-muted-foreground">{option.description}</p>
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );

  const handleProcess = async (fileIds: string[]) => {
    return processFiles(fileIds, { pageSize, orientation });
  };

  return (
    <ToolTemplate
      toolId="image-to-pdf"
      toolName="Imagem para PDF"
      toolDescription="Converta suas imagens em um PDF"
      accept={{
        'image/jpeg': ['.jpg', '.jpeg'],
        'image/png': ['.png'],
        'image/webp': ['.webp'],
        'image/gif': ['.gif'],
        'image/bmp': ['.bmp'],
      }}
      maxFiles={50}
      minFiles={1}
      allowReorder={true}
      configPanel={configPanel}
      onUploadFile={uploadFile}
      onProcess={handleProcess}
      onPollStatus={pollStatus}
      labels={{
        uploadTitle: 'Arraste suas imagens aqui',
        uploadSubtitle: 'ou clique para selecionar (JPG, PNG, WEBP)',
        processButton: 'Converter para PDF',
        processingText: 'Convertendo...',
        successTitle: 'Imagens convertidas com sucesso!',
        successSubtitle: 'Seu PDF esta pronto',
        downloadButton: 'Baixar PDF',
        resetButton: 'Converter outras imagens',
      }}
    />
  );
}
