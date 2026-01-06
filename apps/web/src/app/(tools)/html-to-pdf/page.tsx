'use client';

import { useState } from 'react';
import { Globe } from 'lucide-react';
import { ToolPageLayout, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useJobPolling } from '@/hooks';
import { api } from '@/lib/api';

export default function HtmlToPdfPage() {
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  const [inputType, setInputType] = useState<'url' | 'html'>('url');
  const [url, setUrl] = useState('');
  const [html, setHtml] = useState('');
  const [pageSize, setPageSize] = useState<'a4' | 'letter'>('a4');
  const [orientation, setOrientation] = useState<'portrait' | 'landscape'>('portrait');

  const handleProcess = async () => {
    if (inputType === 'url' && !url) return;
    if (inputType === 'html' && !html) return;

    const options = {
      pageSize,
      orientation,
    };

    const content = inputType === 'url' ? url : html;
    const response = await api.htmlToPdf(content, options);
    if (response.success && response.data) {
      setJobId(response.data.jobId);
    }
  };

  const handleReset = () => {
    setJobId(null);
    resetJob();
    setUrl('');
    setHtml('');
  };

  const showResult = job?.status === 'completed' && job.downloadUrl;
  const isValid = (inputType === 'url' && url) || (inputType === 'html' && html);

  return (
    <ToolPageLayout
      title="HTML para PDF"
      description="Converta páginas web ou código HTML em PDF"
      icon={<Globe className="w-8 h-8" />}
    >
      {!showResult ? (
        <>
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">Tipo de entrada</label>
              <div className="grid grid-cols-2 gap-3">
                {[
                  { value: 'url', label: 'URL', desc: 'Página web' },
                  { value: 'html', label: 'HTML', desc: 'Código HTML' },
                ].map((opt) => (
                  <button
                    key={opt.value}
                    onClick={() => setInputType(opt.value as typeof inputType)}
                    className={`p-4 rounded-lg border-2 text-center transition-colors ${
                      inputType === opt.value ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:border-gray-300'
                    }`}
                  >
                    <p className="font-medium">{opt.label}</p>
                    <p className="text-sm text-gray-500">{opt.desc}</p>
                  </button>
                ))}
              </div>
            </div>

            {inputType === 'url' ? (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">URL da página</label>
                <input
                  type="url"
                  value={url}
                  onChange={(e) => setUrl(e.target.value)}
                  placeholder="https://exemplo.com"
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                />
              </div>
            ) : (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Código HTML</label>
                <textarea
                  value={html}
                  onChange={(e) => setHtml(e.target.value)}
                  placeholder="<html><body><h1>Olá Mundo</h1></body></html>"
                  rows={8}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 font-mono text-sm"
                />
              </div>
            )}

            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Tamanho</label>
                <select
                  value={pageSize}
                  onChange={(e) => setPageSize(e.target.value as typeof pageSize)}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                >
                  <option value="a4">A4</option>
                  <option value="letter">Carta</option>
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">Orientação</label>
                <select
                  value={orientation}
                  onChange={(e) => setOrientation(e.target.value as typeof orientation)}
                  className="w-full p-3 border rounded-lg focus:ring-2 focus:ring-blue-500"
                >
                  <option value="portrait">Retrato</option>
                  <option value="landscape">Paisagem</option>
                </select>
              </div>
            </div>

            {inputType === 'url' && (
              <div className="p-4 bg-amber-50 border border-amber-200 rounded-lg">
                <p className="text-sm text-amber-800">
                  <strong>Nota:</strong> Algumas páginas podem bloquear a conversão. Páginas com
                  login ou conteúdo dinâmico podem não renderizar corretamente.
                </p>
              </div>
            )}
          </div>

          {job && <ProgressIndicator job={job} />}

          <ProcessButton
            onClick={handleProcess}
            disabled={!isValid}
            loading={isPolling}
            label="Converter para PDF"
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
