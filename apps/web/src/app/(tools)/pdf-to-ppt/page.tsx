'use client';

import { useState } from 'react';
import { Monitor } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function PdfToPptPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  const handleProcess = async () => {
    if (files.length === 0) return;
    const response = await api.pdfToPowerpoint(files[0].id);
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
      title="PDF para PowerPoint"
      description="Converta PDF para apresentação PowerPoint editável (.pptx)"
      icon={<Monitor className="w-8 h-8" />}
    >
      {!showResult ? (
        <>
          <FileUploader
            accept={{ 'application/pdf': ['.pdf'] }}
            maxFiles={1}
            maxSize={50 * 1024 * 1024}
            onFilesSelected={handleFilesSelected}
            disabled={isProcessing || files.length > 0}
          />

          <FileList
            files={files}
            onRemove={removeFile}
            onReorder={() => {}}
            showReorder={false}
          />

          <div className="mt-4 p-4 bg-amber-50 border border-amber-200 rounded-lg">
            <p className="text-sm text-amber-800">
              <strong>Nota:</strong> Cada página do PDF será convertida em um slide.
              Elementos de texto serão editáveis quando possível.
            </p>
          </div>

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length === 0}
            loading={isProcessing}
            label="Converter para PowerPoint"
            loadingLabel="Convertendo..."
          />
        </>
      ) : (
        <DownloadCard
          downloadUrl={job.downloadUrl!}
          fileName={job.result?.fileName}
          fileSize={job.result?.fileSize}
          expiresAt={job.expiresAt}
          onReset={handleReset}
        />
      )}
    </ToolPageLayout>
  );
}
