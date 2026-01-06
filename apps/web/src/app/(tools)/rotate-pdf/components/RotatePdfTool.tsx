// app/(tools)/rotate-pdf/components/RotatePdfTool.tsx

'use client';

import { useState } from 'react';
import { RotateCw, RotateCcw } from 'lucide-react';
import { Label } from '@/components/ui/label';
import { ToolTemplate } from '@/components/tools/ToolTemplate';
import { useToolProcessor } from '@/hooks/useToolProcessor';

type RotationAngle = 90 | 180 | 270;

const ROTATION_OPTIONS: { value: RotationAngle; label: string; icon: React.ReactNode; description: string }[] = [
  { value: 90, label: '90°', icon: <RotateCw className="w-5 h-5" />, description: 'Sentido horario' },
  { value: 180, label: '180°', icon: <RotateCw className="w-5 h-5" />, description: 'Inverter' },
  { value: 270, label: '270°', icon: <RotateCcw className="w-5 h-5" />, description: 'Anti-horario' },
];

export function RotatePdfTool() {
  const [angle, setAngle] = useState<RotationAngle>(90);

  const { uploadFile, processFiles, pollStatus } = useToolProcessor('rotate');

  const configPanel = (
    <div className="space-y-3">
      <Label>Angulo de rotacao</Label>
      <div className="grid grid-cols-3 gap-3">
        {ROTATION_OPTIONS.map((option) => (
          <button
            key={option.value}
            type="button"
            onClick={() => setAngle(option.value)}
            className={`
              p-4 rounded-lg border-2 text-center transition-all
              ${angle === option.value
                ? 'border-primary bg-primary/5'
                : 'border-muted hover:border-muted-foreground/50'
              }
            `}
          >
            <div className="flex justify-center mb-2">{option.icon}</div>
            <p className="font-bold text-xl">{option.label}</p>
            <p className="text-xs text-muted-foreground mt-1">{option.description}</p>
          </button>
        ))}
      </div>
    </div>
  );

  const handleProcess = async (fileIds: string[]) => {
    return processFiles(fileIds, { rotateAngle: angle });
  };

  return (
    <ToolTemplate
      toolId="rotate"
      toolName="Rotacionar PDF"
      toolDescription="Gire as paginas do seu PDF"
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
        processButton: 'Rotacionar PDF',
        processingText: 'Rotacionando...',
        successTitle: 'PDF rotacionado com sucesso!',
        successSubtitle: 'Seu arquivo esta pronto',
        downloadButton: 'Baixar PDF rotacionado',
        resetButton: 'Rotacionar outro PDF',
      }}
    />
  );
}
