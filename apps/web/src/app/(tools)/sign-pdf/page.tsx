'use client';

import { useState } from 'react';
import { PenTool } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function SignPdfPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  const [signatureType, setSignatureType] = useState<'draw' | 'text' | 'image'>('text');
  const [signatureText, setSignatureText] = useState('');
  const [position, setPosition] = useState<'bottom-right' | 'bottom-left' | 'bottom-center'>('bottom-right');
  const [page, setPage] = useState<'last' | 'first' | 'all'>('last');

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  const handleProcess = async () => {
    if (files.length === 0 || (signatureType === 'text' && !signatureText)) return;
    // Note: The API expects a signatureImageId. For text signatures,
    // the backend would need to generate an image from the text.
    // For now, we pass the signature text as a placeholder.
    const response = await api.signPdf(files[0].id, {
      signatureImageId: signatureText, // Backend should handle text-to-image conversion
      position,
      page: page === 'last' ? -1 : page === 'first' ? 1 : 0,
    });
    if (response.success && response.data) {
      setJobId(response.data.jobId);
    }
  };

  const handleReset = () => {
    clearFiles();
    setJobId(null);
    resetJob();
    setSignatureText('');
  };

  const isProcessing = isUploading || isPolling;
  const showResult = job?.status === 'completed' && job.downloadUrl;

  return (
    <ToolPageLayout
      title="Assinar PDF"
      description="Adicione sua assinatura eletrônica ao documento"
      icon={<PenTool className="w-8 h-8" />}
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
                <label className="block text-sm font-medium text-gray-700 mb-2">Tipo de assinatura</label>
                <div className="grid grid-cols-3 gap-3">
                  {[
                    { value: 'text', label: 'Texto', desc: 'Digite seu nome' },
                    { value: 'draw', label: 'Desenhar', desc: 'Em breve' },
                    { value: 'image', label: 'Imagem', desc: 'Em breve' },
                  ].map((opt) => (
                    <button
                      key={opt.value}
                      onClick={() => opt.value === 'text' && setSignatureType(opt.value as typeof signatureType)}
                      disabled={opt.value !== 'text'}
                      className={`p-4 rounded-lg border-2 text-center transition-colors ${
                        signatureType === opt.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200'
                      } ${opt.value !== 'text' ? 'opacity-50 cursor-not-allowed' : 'hover:border-gray-300'}`}
                    >
                      <p className="font-medium">{opt.label}</p>
                      <p className="text-xs text-gray-500">{opt.desc}</p>
                    </button>
                  ))}
                </div>
              </div>

              {signatureType === 'text' && (
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">Seu nome</label>
                  <input
                    type="text"
                    value={signatureText}
                    onChange={(e) => setSignatureText(e.target.value)}
                    placeholder="Digite seu nome completo"
                    className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                  {signatureText && (
                    <div className="mt-2 p-4 bg-gray-50 border rounded-lg">
                      <p className="text-xs text-gray-500 mb-1">Preview:</p>
                      <p className="font-signature text-2xl italic text-gray-800">{signatureText}</p>
                    </div>
                  )}
                </div>
              )}

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Posição</label>
                <select
                  value={position}
                  onChange={(e) => setPosition(e.target.value as typeof position)}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                >
                  <option value="bottom-right">Inferior direito</option>
                  <option value="bottom-center">Inferior centro</option>
                  <option value="bottom-left">Inferior esquerdo</option>
                </select>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Aplicar em</label>
                <select
                  value={page}
                  onChange={(e) => setPage(e.target.value as typeof page)}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                >
                  <option value="last">Última página</option>
                  <option value="first">Primeira página</option>
                  <option value="all">Todas as páginas</option>
                </select>
              </div>
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length === 0 || (signatureType === 'text' && !signatureText)}
            loading={isProcessing}
            label="Assinar PDF"
            loadingLabel="Assinando..."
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
