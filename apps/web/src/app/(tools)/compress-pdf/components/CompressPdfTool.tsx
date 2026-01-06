// app/(tools)/compress-pdf/components/CompressPdfTool.tsx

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

type CompressionLevel = 'low' | 'medium' | 'high';

const COMPRESSION_OPTIONS: { value: CompressionLevel; label: string; description: string }[] = [
  { value: 'low', label: 'Baixa compressao', description: 'Melhor qualidade, arquivo maior' },
  { value: 'medium', label: 'Media compressao', description: 'Equilibrio entre qualidade e tamanho' },
  { value: 'high', label: 'Alta compressao', description: 'Menor tamanho, qualidade reduzida' },
];

export function CompressPdfTool() {
  const [level, setLevel] = useState<CompressionLevel>('medium');

  const { uploadFile, processFiles, pollStatus } = useToolProcessor('compress');

  const configPanel = (
    <div className="space-y-3">
      <Label htmlFor="compression-level">Nivel de compressao</Label>
      <Select value={level} onValueChange={(v) => setLevel(v as CompressionLevel)}>
        <SelectTrigger id="compression-level">
          <SelectValue placeholder="Selecione o nivel" />
        </SelectTrigger>
        <SelectContent>
          {COMPRESSION_OPTIONS.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              <div>
                <span className="font-medium">{option.label}</span>
                <span className="text-muted-foreground ml-2 text-sm">
                  - {option.description}
                </span>
              </div>
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <p className="text-xs text-muted-foreground">
        {level === 'low' && 'Ideal para documentos que precisam manter alta qualidade de imagens'}
        {level === 'medium' && 'Recomendado para a maioria dos casos - bom equilibrio'}
        {level === 'high' && 'Ideal quando o tamanho do arquivo e prioridade maxima'}
      </p>
    </div>
  );

  const handleProcess = async (fileIds: string[]) => {
    return processFiles(fileIds, { compressLevel: level });
  };

  return (
    <ToolTemplate
      toolId="compress"
      toolName="Comprimir PDF"
      toolDescription="Reduza o tamanho do seu arquivo PDF"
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
        processButton: 'Comprimir PDF',
        processingText: 'Comprimindo...',
        successTitle: 'PDF comprimido com sucesso!',
        successSubtitle: 'Seu arquivo otimizado esta pronto',
        downloadButton: 'Baixar PDF comprimido',
        resetButton: 'Comprimir outro PDF',
      }}
    />
  );
}
