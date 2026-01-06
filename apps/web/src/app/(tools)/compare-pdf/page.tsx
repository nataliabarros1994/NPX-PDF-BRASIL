'use client';

import { useState } from 'react';
import { GitCompare } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function ComparePdfPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  const handleFilesSelected = async (selectedFiles: File[]) => {
    const filesToUpload = selectedFiles.slice(0, 2 - files.length);
    await uploadFiles(filesToUpload);
  };

  const handleProcess = async () => {
    if (files.length !== 2) return;
    const response = await api.comparePdf(files[0].id, files[1].id);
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
      title="Comparar PDF"
      description="Compare dois PDFs e veja as diferenças"
      icon={<GitCompare className="w-8 h-8" />}
    >
      {!showResult ? (
        <>
          <div className="mb-4">
            <p className="text-sm text-gray-600">
              Faça upload de <strong>2 arquivos PDF</strong> para comparar.
            </p>
          </div>

          <FileUploader
            accept={{ 'application/pdf': ['.pdf'] }}
            maxFiles={2}
            maxSize={25 * 1024 * 1024}
            onFilesSelected={handleFilesSelected}
            disabled={isProcessing || files.length >= 2}
          />

          <FileList
            files={files}
            onRemove={removeFile}
            onReorder={() => {}}
            showReorder={false}
          />

          {files.length === 2 && (
            <div className="mt-6 space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="p-4 bg-gray-50 border border-gray-200 rounded-lg">
                  <p className="text-xs text-gray-500 mb-1">Documento original</p>
                  <p className="font-medium text-sm truncate">{files[0].name}</p>
                </div>
                <div className="p-4 bg-gray-50 border border-gray-200 rounded-lg">
                  <p className="text-xs text-gray-500 mb-1">Documento modificado</p>
                  <p className="font-medium text-sm truncate">{files[1].name}</p>
                </div>
              </div>

              <div className="p-4 bg-blue-50 border border-blue-200 rounded-lg">
                <p className="text-sm text-blue-800">
                  <strong>Resultado:</strong> Um PDF com as diferenças destacadas será gerado.
                  Texto adicionado aparecerá em verde, texto removido em vermelho.
                </p>
              </div>
            </div>
          )}

          {files.length === 1 && (
            <div className="mt-4 p-4 bg-amber-50 border border-amber-200 rounded-lg">
              <p className="text-sm text-amber-800">
                Adicione mais 1 arquivo para comparar.
              </p>
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length !== 2}
            loading={isProcessing}
            label="Comparar PDFs"
            loadingLabel="Comparando..."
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
