// app/(tools)/split-pdf/components/SplitPdfTool.tsx

'use client';

import { useState } from 'react';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { ToolTemplate } from '@/components/tools/ToolTemplate';
import { useToolProcessor } from '@/hooks/useToolProcessor';

type SplitMode = 'pages' | 'ranges' | 'every';

export function SplitPdfTool() {
  const [mode, setMode] = useState<SplitMode>('pages');
  const [pages, setPages] = useState('');

  const { uploadFile, processFiles, pollStatus } = useToolProcessor('split');

  // Config panel com opcoes de divisao
  const configPanel = (
    <div className="space-y-4">
      <div className="space-y-2">
        <Label htmlFor="split-mode">Modo de divisao</Label>
        <Select value={mode} onValueChange={(v) => setMode(v as SplitMode)}>
          <SelectTrigger id="split-mode">
            <SelectValue placeholder="Selecione o modo" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="pages">Dividir em paginas individuais</SelectItem>
            <SelectItem value="ranges">Dividir por intervalos</SelectItem>
            <SelectItem value="every">Dividir a cada N paginas</SelectItem>
          </SelectContent>
        </Select>
        <p className="text-xs text-muted-foreground">
          {mode === 'pages' && 'Cada pagina se tornara um arquivo separado'}
          {mode === 'ranges' && 'Especifique intervalos como 1-3, 5, 7-10'}
          {mode === 'every' && 'Divida o PDF a cada N paginas'}
        </p>
      </div>

      {mode !== 'pages' && (
        <div className="space-y-2">
          <Label htmlFor="split-pages">
            {mode === 'ranges' ? 'Intervalos' : 'Numero de paginas'}
          </Label>
          <Input
            id="split-pages"
            type="text"
            value={pages}
            onChange={(e) => setPages(e.target.value)}
            placeholder={mode === 'ranges' ? '1-3, 5, 7-10' : '2'}
          />
          <p className="text-xs text-muted-foreground">
            {mode === 'ranges' && 'Use virgulas para separar intervalos. Ex: 1-3, 5, 7-10'}
            {mode === 'every' && 'Numero de paginas por arquivo. Ex: 2 = divide a cada 2 paginas'}
          </p>
        </div>
      )}
    </div>
  );

  // Handler de processamento com config
  const handleProcess = async (fileIds: string[]) => {
    return processFiles(fileIds, {
      splitMode: mode,
      splitPages: pages || undefined,
    });
  };

  return (
    <ToolTemplate
      toolId="split"
      toolName="Dividir PDF"
      toolDescription="Separe um PDF em multiplos arquivos"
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
        processButton: 'Dividir PDF',
        processingText: 'Dividindo...',
        successTitle: 'PDF dividido com sucesso!',
        successSubtitle: 'Seus arquivos estao prontos para download',
        downloadButton: 'Baixar arquivos',
        resetButton: 'Dividir outro PDF',
      }}
    />
  );
}
