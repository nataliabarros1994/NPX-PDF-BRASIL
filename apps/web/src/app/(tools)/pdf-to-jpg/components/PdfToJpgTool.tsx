// app/(tools)/pdf-to-jpg/components/PdfToJpgTool.tsx

'use client';

import { useState } from 'react';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { ToolTemplate } from '@/components/tools/ToolTemplate';
import { useToolProcessor } from '@/hooks/useToolProcessor';

type ImageFormat = 'jpg' | 'png';
type ImageDpi = 72 | 150 | 300;

const FORMAT_OPTIONS: { value: ImageFormat; label: string; description: string }[] = [
  { value: 'jpg', label: 'JPG', description: 'Menor tamanho, ideal para web' },
  { value: 'png', label: 'PNG', description: 'Maior qualidade, suporta transparencia' },
];

const DPI_OPTIONS: { value: ImageDpi; label: string; description: string }[] = [
  { value: 72, label: '72 DPI', description: 'Web e telas' },
  { value: 150, label: '150 DPI', description: 'Uso geral (recomendado)' },
  { value: 300, label: '300 DPI', description: 'Alta qualidade para impressao' },
];

export function PdfToJpgTool() {
  const [format, setFormat] = useState<ImageFormat>('jpg');
  const [dpi, setDpi] = useState<ImageDpi>(150);

  const { uploadFile, processFiles, pollStatus } = useToolProcessor('pdf-to-image');

  const configPanel = (
    <div className="space-y-4">
      <div className="grid grid-cols-2 gap-4">
        <div className="space-y-2">
          <Label>Formato de saida</Label>
          <div className="grid grid-cols-2 gap-2">
            {FORMAT_OPTIONS.map((option) => (
              <button
                key={option.value}
                type="button"
                onClick={() => setFormat(option.value)}
                className={`
                  p-3 rounded-lg border-2 text-center transition-all
                  ${format === option.value
                    ? 'border-primary bg-primary/5'
                    : 'border-muted hover:border-muted-foreground/50'
                  }
                `}
              >
                <p className="font-bold">{option.label}</p>
                <p className="text-xs text-muted-foreground">{option.description}</p>
              </button>
            ))}
          </div>
        </div>

        <div className="space-y-2">
          <Label htmlFor="dpi-select">Qualidade (DPI)</Label>
          <Select value={dpi.toString()} onValueChange={(v) => setDpi(Number(v) as ImageDpi)}>
            <SelectTrigger id="dpi-select">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {DPI_OPTIONS.map((option) => (
                <SelectItem key={option.value} value={option.value.toString()}>
                  <span className="font-medium">{option.label}</span>
                  <span className="text-muted-foreground ml-2">- {option.description}</span>
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <p className="text-xs text-muted-foreground">
            Quanto maior o DPI, maior a qualidade e o tamanho do arquivo
          </p>
        </div>
      </div>
    </div>
  );

  const handleProcess = async (fileIds: string[]) => {
    return processFiles(fileIds, { imageFormat: format, imageDpi: dpi });
  };

  return (
    <ToolTemplate
      toolId="pdf-to-image"
      toolName="PDF para Imagem"
      toolDescription="Converta paginas do PDF em imagens"
      accept={{ 'application/pdf': ['.pdf'] }}
      maxFiles={1}
      minFiles={1}
      allowReorder={false}
      configPanel={configPanel}
      onUploadFile={uploadFile}
      onProcess={handleProcess}
      onPollStatus={pollStatus}
      labels={{
        uploadTitle: 'Arraste seu PDF aqui',
        uploadSubtitle: 'ou clique para selecionar',
        processButton: 'Converter para imagem',
        processingText: 'Convertendo...',
        successTitle: 'PDF convertido com sucesso!',
        successSubtitle: 'Suas imagens estao prontas',
        downloadButton: 'Baixar imagens (ZIP)',
        resetButton: 'Converter outro PDF',
      }}
    />
  );
}
