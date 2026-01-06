'use client';

import { useState } from 'react';
import { Droplet } from 'lucide-react';
import { ToolPageLayout, FileUploader, FileList, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function WatermarkPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  const [type, setType] = useState<'text' | 'image'>('text');
  const [text, setText] = useState('');
  const [position, setPosition] = useState<'center' | 'diagonal' | 'top' | 'bottom'>('diagonal');
  const [opacity, setOpacity] = useState(30);

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  const handleProcess = async () => {
    if (files.length === 0 || (type === 'text' && !text)) return;
    const response = await api.addWatermark(files[0].id, {
      text: type === 'text' ? text : undefined,
      position,
      opacity: opacity / 100, // Convert percentage to decimal
    });
    if (response.success && response.data) {
      setJobId(response.data.jobId);
    }
  };

  const handleReset = () => {
    clearFiles();
    setJobId(null);
    resetJob();
    setText('');
  };

  const isProcessing = isUploading || isPolling;
  const showResult = job?.status === 'completed' && job.downloadUrl;

  return (
    <ToolPageLayout
      title="Marca d'água"
      description="Adicione marca d'água de texto ou imagem ao seu PDF"
      icon={<Droplet className="w-8 h-8" />}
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
                <label className="block text-sm font-medium text-gray-700 mb-2">Tipo de marca d'água</label>
                <div className="grid grid-cols-2 gap-3">
                  {[
                    { value: 'text', label: 'Texto' },
                    { value: 'image', label: 'Imagem' },
                  ].map((opt) => (
                    <button
                      key={opt.value}
                      onClick={() => setType(opt.value as typeof type)}
                      className={`p-4 rounded-lg border-2 text-center transition-colors ${
                        type === opt.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:border-gray-300'
                      }`}
                    >
                      <p className="font-medium">{opt.label}</p>
                    </button>
                  ))}
                </div>
              </div>

              {type === 'text' && (
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">Texto da marca d'água</label>
                  <input
                    type="text"
                    value={text}
                    onChange={(e) => setText(e.target.value)}
                    placeholder="Ex: CONFIDENCIAL, RASCUNHO..."
                    className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
              )}

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Posição</label>
                <select
                  value={position}
                  onChange={(e) => setPosition(e.target.value as typeof position)}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                >
                  <option value="diagonal">Diagonal</option>
                  <option value="center">Centro</option>
                  <option value="top">Superior</option>
                  <option value="bottom">Inferior</option>
                </select>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Opacidade: {opacity}%
                </label>
                <input
                  type="range"
                  min={10}
                  max={100}
                  value={opacity}
                  onChange={(e) => setOpacity(Number(e.target.value))}
                  className="w-full"
                />
              </div>
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={files.length === 0 || (type === 'text' && !text)}
            loading={isProcessing}
            label="Adicionar marca d'água"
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
