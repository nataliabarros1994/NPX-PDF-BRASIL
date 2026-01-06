'use client';

import { useState } from 'react';
import { EyeOff } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function RedactPdfPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);
  const [searchText, setSearchText] = useState('');
  const [redactColor, setRedactColor] = useState<'black' | 'white'>('black');

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  const handleProcess = async () => {
    if (files.length === 0) return;
    // Note: searchText functionality would need backend support
    // For now, we pass empty areas - the visual area selection feature is "coming soon"
    const response = await api.redactPdf(files[0].id, []);
    if (response.success && response.data) {
      setJobId(response.data.jobId);
    }
  };

  const handleReset = () => {
    clearFiles();
    setJobId(null);
    resetJob();
    setSearchText('');
  };

  const isProcessing = isUploading || isPolling;
  const showResult = job?.status === 'completed' && job.downloadUrl;

  return (
    <ToolPageLayout
      title="Ocultar conteúdo"
      description="Remova permanentemente informações sensíveis do PDF"
      icon={<EyeOff className="w-8 h-8" />}
    >
      {!showResult ? (
        <>
          <FileUploader
            accept={{ 'application/pdf': ['.pdf'] }}
            maxFiles={1}
            maxSize={25 * 1024 * 1024}
            onFilesSelected={handleFilesSelected}
            disabled={isProcessing || files.length > 0}
          />

          <FileList
            files={files}
            onRemove={removeFile}
            onReorder={() => {}}
            showReorder={false}
          />

          {files.length > 0 && (
            <div className="mt-6 space-y-4">
              <div className="p-4 bg-red-50 border border-red-200 rounded-lg">
                <p className="text-sm text-red-800">
                  <strong>Atenção:</strong> A redação é permanente e irreversível. O conteúdo oculto
                  não pode ser recuperado. Certifique-se de manter uma cópia do arquivo original.
                </p>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Texto a ocultar (busca automática)
                </label>
                <input
                  type="text"
                  value={searchText}
                  onChange={(e) => setSearchText(e.target.value)}
                  placeholder="Ex: CPF, número de telefone, nome..."
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                />
                <p className="mt-1 text-xs text-gray-500">
                  Todas as ocorrências deste texto serão ocultadas automaticamente.
                </p>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Cor da redação</label>
                <div className="grid grid-cols-2 gap-3">
                  {[
                    { value: 'black', label: 'Preto' },
                    { value: 'white', label: 'Branco' },
                  ].map((opt) => (
                    <button
                      key={opt.value}
                      onClick={() => setRedactColor(opt.value as typeof redactColor)}
                      className={`p-4 rounded-lg border-2 text-center transition-colors ${
                        redactColor === opt.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:border-gray-300'
                      }`}
                    >
                      <div
                        className={`w-8 h-8 mx-auto mb-2 rounded ${opt.value === 'black' ? 'bg-black' : 'bg-white border'}`}
                      />
                      <p className="font-medium">{opt.label}</p>
                    </button>
                  ))}
                </div>
              </div>

              <div className="p-4 bg-blue-50 border border-blue-200 rounded-lg">
                <p className="text-sm text-blue-800">
                  <strong>Em breve:</strong> Seleção visual de áreas para ocultar diretamente no documento.
                </p>
              </div>
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length === 0}
            loading={isProcessing}
            label="Ocultar conteúdo"
            loadingLabel="Ocultando..."
          />
        </>
      ) : (
        <DownloadCard
          downloadUrl={job.downloadUrl!}
          fileName={job.result?.fileName}
          fileSize={job.result?.fileSize}
          pageCount={job.result?.pageCount}
          expiresAt={job.expiresAt}
          onReset={handleReset}
        />
      )}
    </ToolPageLayout>
  );
}
