'use client';

import { useState } from 'react';
import { Hash } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function PageNumbersPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  const [position, setPosition] = useState<'bottom-center' | 'bottom-left' | 'bottom-right' | 'top-center' | 'top-left' | 'top-right'>('bottom-center');
  const [format, setFormat] = useState<'number' | 'page-x-of-y' | 'x-of-y'>('number');
  const [startPage, setStartPage] = useState(1);

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  const handleProcess = async () => {
    if (files.length === 0) return;
    const response = await api.addPageNumbers(files[0].id, {
      position,
      format,
      startPage,
    });
    if (response.success && response.data) {
      setJobId(response.data.jobId);
    }
  };

  const handleReset = () => {
    clearFiles();
    setJobId(null);
    resetJob();
  };

  const isProcessing = isUploading || isPolling;
  const showResult = job?.status === 'completed' && job.downloadUrl;

  return (
    <ToolPageLayout
      title="Números de página"
      description="Adicione numeração às páginas do seu PDF"
      icon={<Hash className="w-8 h-8" />}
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
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Posição</label>
                <div className="grid grid-cols-3 gap-2">
                  {[
                    { value: 'top-left', label: '↖ Sup. Esq.' },
                    { value: 'top-center', label: '↑ Sup. Centro' },
                    { value: 'top-right', label: '↗ Sup. Dir.' },
                    { value: 'bottom-left', label: '↙ Inf. Esq.' },
                    { value: 'bottom-center', label: '↓ Inf. Centro' },
                    { value: 'bottom-right', label: '↘ Inf. Dir.' },
                  ].map((opt) => (
                    <button
                      key={opt.value}
                      onClick={() => setPosition(opt.value as typeof position)}
                      className={`p-3 rounded-lg border-2 text-center text-sm transition-colors ${
                        position === opt.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:border-gray-300'
                      }`}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Formato</label>
                <select
                  value={format}
                  onChange={(e) => setFormat(e.target.value as typeof format)}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                >
                  <option value="number">1, 2, 3...</option>
                  <option value="page-x-of-y">Página 1 de 10</option>
                  <option value="x-of-y">1 / 10</option>
                </select>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Começar em</label>
                <input
                  type="number"
                  min={1}
                  value={startPage}
                  onChange={(e) => setStartPage(Number(e.target.value))}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                />
              </div>
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length === 0}
            loading={isProcessing}
            label="Adicionar números"
            loadingLabel="Adicionando..."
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
