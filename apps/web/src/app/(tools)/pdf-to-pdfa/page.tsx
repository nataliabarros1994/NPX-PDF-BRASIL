'use client';

import { useState } from 'react';
import { Archive } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function PdfToPdfaPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);
  const [version, setVersion] = useState<'1b' | '2b' | '3b'>('2b');

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  const handleProcess = async () => {
    if (files.length === 0) return;
    const response = await api.pdfToPdfa(files[0].id, version);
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
      title="PDF para PDF/A"
      description="Converta para formato de arquivamento de longo prazo"
      icon={<Archive className="w-8 h-8" />}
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
                <label className="block text-sm font-medium text-gray-700 mb-2">Versão PDF/A</label>
                <div className="grid grid-cols-3 gap-3">
                  {[
                    { value: '1b', label: 'PDF/A-1b', desc: 'Compatibilidade máxima' },
                    { value: '2b', label: 'PDF/A-2b', desc: 'Recomendado' },
                    { value: '3b', label: 'PDF/A-3b', desc: 'Permite anexos' },
                  ].map((opt) => (
                    <button
                      key={opt.value}
                      onClick={() => setVersion(opt.value as typeof version)}
                      className={`p-4 rounded-lg border-2 text-center transition-colors ${
                        version === opt.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:border-gray-300'
                      }`}
                    >
                      <p className="font-medium">{opt.label}</p>
                      <p className="text-xs text-gray-500">{opt.desc}</p>
                    </button>
                  ))}
                </div>
              </div>

              <div className="p-4 bg-blue-50 border border-blue-200 rounded-lg">
                <p className="text-sm text-blue-800">
                  <strong>O que é PDF/A?</strong> É um formato ISO padronizado para arquivamento
                  digital de longo prazo. Garante que o documento será visualizado da mesma forma
                  no futuro, independente do software utilizado.
                </p>
              </div>

              <div className="p-4 bg-gray-50 border border-gray-200 rounded-lg">
                <p className="text-sm text-gray-600">
                  <strong>Quando usar:</strong>
                </p>
                <ul className="mt-2 text-sm text-gray-600 list-disc list-inside space-y-1">
                  <li>Documentos legais e contratos</li>
                  <li>Arquivos fiscais e contábeis</li>
                  <li>Documentos governamentais</li>
                  <li>Preservação histórica</li>
                </ul>
              </div>
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length === 0}
            loading={isProcessing}
            label="Converter para PDF/A"
            loadingLabel="Convertendo..."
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
