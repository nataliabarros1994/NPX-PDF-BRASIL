// hooks/useToolProcessor.ts
// Hook generico para processar arquivos com qualquer ferramenta PDF

import { useCallback } from 'react';
import { api, Job, UploadedFile } from '@/lib/api';

// Tipos de ferramentas suportadas
export type ToolType =
  // MVP
  | 'merge'
  | 'split'
  | 'compress'
  | 'rotate'
  | 'pdf-to-image'
  | 'image-to-pdf'
  // Office
  | 'word-to-pdf'
  | 'excel-to-pdf'
  | 'ppt-to-pdf'
  | 'pdf-to-word'
  | 'pdf-to-excel'
  | 'pdf-to-ppt'
  // Editing
  | 'watermark'
  | 'page-numbers'
  | 'organize'
  | 'crop'
  | 'edit'
  // Security
  | 'protect'
  | 'unlock'
  | 'sign'
  | 'redact'
  // Advanced
  | 'ocr'
  | 'pdfa'
  | 'repair'
  | 'compare'
  | 'html-to-pdf';

// Configuracoes especificas por ferramenta
export interface ToolConfig {
  // Split
  splitMode?: 'pages' | 'ranges' | 'every';
  splitPages?: string;

  // Compress
  compressLevel?: 'low' | 'medium' | 'high';

  // Rotate
  rotateAngle?: 90 | 180 | 270;
  rotatePages?: string;

  // PDF to Image
  imageFormat?: 'jpg' | 'png';
  imageDpi?: number;

  // Image to PDF
  pageSize?: 'a4' | 'letter' | 'original' | 'fit';
  orientation?: 'portrait' | 'landscape';

  // Watermark
  watermarkText?: string;
  watermarkImageId?: string;
  watermarkPosition?: 'center' | 'diagonal' | 'top' | 'bottom';
  watermarkOpacity?: number;

  // Page Numbers
  pageNumberFormat?: string;
  pageNumberPosition?: string;
  pageNumberStart?: number;

  // Protect
  userPassword?: string;
  ownerPassword?: string;
  permissions?: 'all' | 'print' | 'copy' | 'none';

  // Unlock
  password?: string;

  // Sign
  signatureImageId?: string;
  signaturePosition?: string;
  signatureReason?: string;
  signaturePage?: number;

  // Redact
  redactAreas?: Array<{
    page: number;
    x: number;
    y: number;
    width: number;
    height: number;
  }>;

  // OCR
  ocrLanguage?: string;

  // PDF/A
  pdfaVersion?: string;

  // Compare
  compareFileId?: string;

  // HTML to PDF
  htmlContent?: string;

  // Organize
  pageOrder?: number[];
  deletedPages?: number[];

  // Crop
  cropMargins?: { top?: number; left?: number; bottom?: number; right?: number };
  cropPages?: string;

  // Edit
  annotations?: Array<{
    type: 'text' | 'image' | 'rectangle' | 'circle' | 'freehand';
    page: number;
    x: number;
    y: number;
    width?: number;
    height?: number;
    content?: string;
    color?: string;
    fontSize?: number;
    points?: { x: number; y: number }[];
  }>;
}

interface UseToolProcessorReturn {
  uploadFile: (file: File) => Promise<{ id: string; pageCount?: number }>;
  processFiles: (fileIds: string[], config?: ToolConfig) => Promise<{ jobId: string }>;
  pollStatus: (jobId: string) => Promise<{
    status: 'queued' | 'processing' | 'completed' | 'failed';
    progress: number;
    downloadUrl?: string;
    fileName?: string;
    expiresAt?: string;
    error?: string;
  }>;
}

/**
 * Hook generico para processar arquivos com qualquer ferramenta PDF.
 * Fornece funcoes de upload, processamento e polling que podem ser
 * passadas diretamente para o ToolTemplate.
 *
 * @example
 * const { uploadFile, processFiles, pollStatus } = useToolProcessor('merge');
 *
 * <ToolTemplate
 *   onUploadFile={uploadFile}
 *   onProcess={processFiles}
 *   onPollStatus={pollStatus}
 * />
 */
export function useToolProcessor(toolType: ToolType): UseToolProcessorReturn {
  // Upload de arquivo
  const uploadFile = useCallback(async (file: File): Promise<{ id: string; pageCount?: number }> => {
    const response = await api.uploadFile(file);

    if (!response.success || !response.data) {
      throw new Error(response.error?.message || 'Falha no upload');
    }

    return {
      id: response.data.id,
      pageCount: response.data.pageCount,
    };
  }, []);

  // Processar arquivos baseado no tipo de ferramenta
  const processFiles = useCallback(
    async (fileIds: string[], config: ToolConfig = {}): Promise<{ jobId: string }> => {
      let response;

      switch (toolType) {
        // MVP Tools
        case 'merge':
          response = await api.mergePdfs(fileIds);
          break;

        case 'split':
          response = await api.splitPdf(
            fileIds[0],
            config.splitMode || 'pages',
            config.splitPages
          );
          break;

        case 'compress':
          response = await api.compressPdf(fileIds[0], config.compressLevel || 'medium');
          break;

        case 'rotate':
          response = await api.rotatePdf(
            fileIds[0],
            config.rotateAngle || 90,
            config.rotatePages || 'all'
          );
          break;

        case 'pdf-to-image':
          response = await api.pdfToImage(
            fileIds[0],
            config.imageFormat || 'jpg',
            config.imageDpi || 150
          );
          break;

        case 'image-to-pdf':
          response = await api.imageToPdf(
            fileIds,
            config.pageSize || 'a4',
            config.orientation || 'portrait'
          );
          break;

        // Office Conversion
        case 'word-to-pdf':
          response = await api.wordToPdf(fileIds[0]);
          break;

        case 'excel-to-pdf':
          response = await api.excelToPdf(fileIds[0]);
          break;

        case 'ppt-to-pdf':
          response = await api.powerpointToPdf(fileIds[0]);
          break;

        case 'pdf-to-word':
          response = await api.pdfToWord(fileIds[0]);
          break;

        case 'pdf-to-excel':
          response = await api.pdfToExcel(fileIds[0]);
          break;

        case 'pdf-to-ppt':
          response = await api.pdfToPowerpoint(fileIds[0]);
          break;

        // Editing & Organization
        case 'watermark':
          response = await api.addWatermark(fileIds[0], {
            text: config.watermarkText,
            imageFileId: config.watermarkImageId,
            position: config.watermarkPosition,
            opacity: config.watermarkOpacity,
          });
          break;

        case 'page-numbers':
          response = await api.addPageNumbers(fileIds[0], {
            format: config.pageNumberFormat,
            position: config.pageNumberPosition,
            startPage: config.pageNumberStart,
          });
          break;

        case 'organize':
          response = await api.organizePdf(
            fileIds[0],
            config.pageOrder,
            config.deletedPages
          );
          break;

        case 'crop':
          response = await api.cropPdf(
            fileIds[0],
            config.cropMargins || {},
            config.cropPages || 'all'
          );
          break;

        case 'edit':
          response = await api.editPdf(fileIds[0], config.annotations || []);
          break;

        // Security
        case 'protect':
          response = await api.protectPdf(fileIds[0], {
            userPassword: config.userPassword,
            ownerPassword: config.ownerPassword,
            permissions: config.permissions,
          });
          break;

        case 'unlock':
          response = await api.unlockPdf(fileIds[0], config.password || '');
          break;

        case 'sign':
          response = await api.signPdf(fileIds[0], {
            signatureImageId: config.signatureImageId || '',
            position: config.signaturePosition,
            reason: config.signatureReason,
            page: config.signaturePage,
          });
          break;

        case 'redact':
          response = await api.redactPdf(fileIds[0], config.redactAreas || []);
          break;

        // Advanced
        case 'ocr':
          response = await api.ocrPdf(fileIds[0], config.ocrLanguage || 'por');
          break;

        case 'pdfa':
          response = await api.pdfToPdfa(fileIds[0], config.pdfaVersion || '2b');
          break;

        case 'repair':
          response = await api.repairPdf(fileIds[0]);
          break;

        case 'compare':
          response = await api.comparePdf(fileIds[0], config.compareFileId || fileIds[1]);
          break;

        case 'html-to-pdf':
          response = await api.htmlToPdf(config.htmlContent || '', {
            pageSize: config.pageSize,
            orientation: config.orientation,
          });
          break;

        default:
          throw new Error(`Ferramenta nao suportada: ${toolType}`);
      }

      if (!response.success || !response.data) {
        throw new Error(response.error?.message || 'Falha ao processar');
      }

      return { jobId: response.data.jobId };
    },
    [toolType]
  );

  // Poll status do job
  const pollStatus = useCallback(
    async (jobId: string): Promise<{
      status: 'queued' | 'processing' | 'completed' | 'failed';
      progress: number;
      downloadUrl?: string;
      fileName?: string;
      expiresAt?: string;
      error?: string;
    }> => {
      const response = await api.getJobStatus(jobId);

      if (!response.success || !response.data) {
        throw new Error(response.error?.message || 'Falha ao verificar status');
      }

      const job = response.data;

      return {
        status: job.status,
        progress: job.progress || 0,
        downloadUrl: job.downloadUrl,
        fileName: job.result?.fileName,
        expiresAt: job.expiresAt,
        error: job.error,
      };
    },
    []
  );

  return {
    uploadFile,
    processFiles,
    pollStatus,
  };
}

export default useToolProcessor;
