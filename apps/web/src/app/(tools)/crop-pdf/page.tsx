'use client';

import { useState } from 'react';
import { Crop } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function CropPdfPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  const [margins, setMargins] = useState({
    top: 0,
    right: 0,
    bottom: 0,
    left: 0,
  });

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  const handleProcess = async () => {
    if (files.length === 0) return;
    const response = await api.cropPdf(files[0].id, margins);
    if (response.success && response.data) {
      setJobId(response.data.jobId);
    }
  };

  const handleReset = () => {
    clearFiles();
    setJobId(null);
    resetJob();
    setMargins({ top: 0, right: 0, bottom: 0, left: 0 });
  };

  const isProcessing = isUploading || isPolling;
  const showResult = job?.status === 'completed' && job.downloadUrl;

  return (
    <ToolPageLayout
      title="Recortar PDF"
      description="Corte margens e ajuste o tamanho das páginas"
      icon={<Crop className="w-8 h-8" />}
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
              <label className="block text-sm font-medium text-gray-700 mb-2">
                Margens a remover (em milímetros)
              </label>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs text-gray-500 mb-1">Superior</label>
                  <input
                    type="number"
                    min={0}
                    value={margins.top}
                    onChange={(e) => setMargins({ ...margins, top: Number(e.target.value) })}
                    className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-xs text-gray-500 mb-1">Inferior</label>
                  <input
                    type="number"
                    min={0}
                    value={margins.bottom}
                    onChange={(e) => setMargins({ ...margins, bottom: Number(e.target.value) })}
                    className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-xs text-gray-500 mb-1">Esquerda</label>
                  <input
                    type="number"
                    min={0}
                    value={margins.left}
                    onChange={(e) => setMargins({ ...margins, left: Number(e.target.value) })}
                    className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-xs text-gray-500 mb-1">Direita</label>
                  <input
                    type="number"
                    min={0}
                    value={margins.right}
                    onChange={(e) => setMargins({ ...margins, right: Number(e.target.value) })}
                    className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              </div>

              <div className="p-4 bg-gray-50 border border-gray-200 rounded-lg">
                <p className="text-sm text-gray-600">
                  <strong>Dica:</strong> Use valores em milímetros. Por exemplo, 10mm de cada lado
                  irá remover as bordas do documento.
                </p>
              </div>
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length === 0}
            loading={isProcessing}
            label="Recortar PDF"
            loadingLabel="Recortando..."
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
