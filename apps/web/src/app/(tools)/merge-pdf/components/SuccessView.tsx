// app/merge-pdf/components/SuccessView.tsx

'use client';

import { useState } from 'react';
import { Download, RefreshCw, Clock, FileText, CheckCircle, Loader2, Copy, Check } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { useMergePdf } from '@/lib/stores/useMergePdf';

export function SuccessView() {
  const { resultUrl, fileName, expiresAt, reset } = useMergePdf();
  const [isDownloading, setIsDownloading] = useState(false);
  const [copied, setCopied] = useState(false);

  const formatTimeRemaining = (expiresAt: string) => {
    const expires = new Date(expiresAt);
    const now = new Date();
    const diffMs = expires.getTime() - now.getTime();
    const diffMins = Math.floor(diffMs / 60000);

    if (diffMins <= 0) return 'expirado';
    if (diffMins < 60) return `${diffMins} minuto${diffMins !== 1 ? 's' : ''}`;
    const diffHours = Math.floor(diffMins / 60);
    return `${diffHours} hora${diffHours !== 1 ? 's' : ''}`;
  };

  const handleDownload = async () => {
    if (!resultUrl) return;

    setIsDownloading(true);
    try {
      // Fetch the file
      const response = await fetch(resultUrl, {
        credentials: 'include',
      });

      if (!response.ok) {
        throw new Error('Download failed');
      }

      // Create blob and trigger download
      const blob = await response.blob();
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = fileName || 'merged.pdf';
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.URL.revokeObjectURL(url);
    } catch (error) {
      console.error('Download error:', error);
      // Fallback: open in new tab
      window.open(resultUrl, '_blank');
    } finally {
      setIsDownloading(false);
    }
  };

  const handleCopyLink = async () => {
    if (!resultUrl) return;

    try {
      await navigator.clipboard.writeText(resultUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Fallback for older browsers
      const textArea = document.createElement('textarea');
      textArea.value = resultUrl;
      document.body.appendChild(textArea);
      textArea.select();
      document.execCommand('copy');
      document.body.removeChild(textArea);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  const isExpired = expiresAt ? new Date(expiresAt) <= new Date() : false;

  return (
    <Card className="max-w-4xl mx-auto border-green-200 bg-green-50/50">
      <CardContent className="pt-6">
        {/* Success header */}
        <div className="text-center mb-6">
          <div className="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <CheckCircle className="w-8 h-8 text-green-600" />
          </div>
          <h3 className="text-xl font-bold text-green-800">
            PDFs unidos com sucesso!
          </h3>
          <p className="text-green-600 mt-1">
            Seu arquivo está pronto para download
          </p>
        </div>

        {/* File info */}
        <div className="bg-white rounded-lg p-4 mb-4 shadow-sm">
          <div className="flex items-center gap-3">
            <div className="w-12 h-12 bg-red-50 rounded-lg flex items-center justify-center flex-shrink-0">
              <FileText className="w-6 h-6 text-red-600" />
            </div>
            <div className="flex-1 min-w-0">
              <p className="font-medium truncate">{fileName || 'merged.pdf'}</p>
              <p className="text-sm text-muted-foreground">PDF Unido</p>
            </div>
          </div>
        </div>

        {/* Expiration warning */}
        {expiresAt && (
          <div
            className={`flex items-center gap-2 text-sm rounded-lg p-3 mb-4 ${
              isExpired
                ? 'text-red-700 bg-red-50'
                : 'text-amber-700 bg-amber-50'
            }`}
          >
            <Clock className="w-4 h-4 flex-shrink-0" />
            <span>
              {isExpired
                ? 'Este link expirou. Una os arquivos novamente.'
                : `Este arquivo expira em ${formatTimeRemaining(expiresAt)}. Baixe agora!`}
            </span>
          </div>
        )}

        {/* Action buttons */}
        <div className="space-y-3">
          <Button
            onClick={handleDownload}
            disabled={isDownloading || isExpired}
            size="lg"
            className="w-full text-lg py-6 bg-green-600 hover:bg-green-700"
          >
            {isDownloading ? (
              <>
                <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                Baixando...
              </>
            ) : (
              <>
                <Download className="w-5 h-5 mr-2" />
                Baixar PDF Unido
              </>
            )}
          </Button>

          {/* Secondary actions */}
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="lg"
              onClick={handleCopyLink}
              disabled={isExpired}
              className="flex-1"
            >
              {copied ? (
                <>
                  <Check className="w-4 h-4 mr-2" />
                  Copiado!
                </>
              ) : (
                <>
                  <Copy className="w-4 h-4 mr-2" />
                  Copiar link
                </>
              )}
            </Button>

            <Button
              variant="outline"
              size="lg"
              onClick={reset}
              className="flex-1"
            >
              <RefreshCw className="w-4 h-4 mr-2" />
              Unir novos
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
