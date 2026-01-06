'use client';

import { useState, useRef, useEffect, useCallback } from 'react';
import { Edit3, Type, Image, Square, Circle, Trash2, Download, RotateCcw, ZoomIn, ZoomOut, ChevronLeft, ChevronRight } from 'lucide-react';
import { ToolPageLayout, FileUploader, ProcessButton, ProgressIndicator, DownloadCard } from '@/components/tools';
import { useFileStore } from '@/store';
import { useFileUpload, useJobPolling } from '@/hooks';
import { api } from '@/lib/api';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Slider } from '@/components/ui/slider';

interface Annotation {
  id: string;
  type: 'text' | 'image' | 'rectangle' | 'circle' | 'freehand';
  page: number;
  x: number;
  y: number;
  width?: number;
  height?: number;
  content?: string;
  color?: string;
  fontSize?: number;
  imageData?: string;
  points?: { x: number; y: number }[];
}

export default function EditPdfPage() {
  const { files, removeFile, clearFiles } = useFileStore();
  const { uploadFiles, isUploading } = useFileUpload();
  const [jobId, setJobId] = useState<string | null>(null);
  const { job, isPolling, reset: resetJob } = useJobPolling(jobId);

  // PDF state
  const [pdfDoc, setPdfDoc] = useState<any>(null);
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(0);
  const [scale, setScale] = useState(1.0);
  const [pdfUrl, setPdfUrl] = useState<string | null>(null);

  // Canvas refs
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const overlayRef = useRef<HTMLCanvasElement>(null);

  // Annotation state
  const [annotations, setAnnotations] = useState<Annotation[]>([]);
  const [selectedTool, setSelectedTool] = useState<'select' | 'text' | 'image' | 'rectangle' | 'circle' | 'freehand'>('select');
  const [currentColor, setCurrentColor] = useState('#000000');
  const [fontSize, setFontSize] = useState(16);
  const [isDrawing, setIsDrawing] = useState(false);
  const [currentPath, setCurrentPath] = useState<{ x: number; y: number }[]>([]);

  // Text input state
  const [textInput, setTextInput] = useState('');
  const [showTextInput, setShowTextInput] = useState(false);
  const [textPosition, setTextPosition] = useState({ x: 0, y: 0 });

  const handleFilesSelected = async (selectedFiles: File[]) => {
    await uploadFiles(selectedFiles.slice(0, 1));
  };

  // Load PDF when file is uploaded
  useEffect(() => {
    const loadPdf = async () => {
      if (files.length > 0 && files[0].file) {
        try {
          const pdfjsLib = await import('pdfjs-dist');
          pdfjsLib.GlobalWorkerOptions.workerSrc = `//cdnjs.cloudflare.com/ajax/libs/pdf.js/${pdfjsLib.version}/pdf.worker.min.js`;

          // Create blob URL from the file
          const fileUrl = URL.createObjectURL(files[0].file);
          const loadingTask = pdfjsLib.getDocument(fileUrl);
          const pdf = await loadingTask.promise;
          setPdfDoc(pdf);
          setTotalPages(pdf.numPages);
          setPdfUrl(fileUrl);
        } catch (error) {
          console.error('Error loading PDF:', error);
        }
      }
    };

    loadPdf();

    // Cleanup blob URL on unmount
    return () => {
      if (pdfUrl) {
        URL.revokeObjectURL(pdfUrl);
      }
    };
  }, [files]);

  // Render current page
  useEffect(() => {
    const renderPage = async () => {
      if (!pdfDoc || !canvasRef.current) return;

      const page = await pdfDoc.getPage(currentPage);
      const viewport = page.getViewport({ scale });
      const canvas = canvasRef.current;
      const context = canvas.getContext('2d');

      if (!context) return;

      canvas.height = viewport.height;
      canvas.width = viewport.width;

      // Also resize overlay canvas
      if (overlayRef.current) {
        overlayRef.current.height = viewport.height;
        overlayRef.current.width = viewport.width;
      }

      const renderContext = {
        canvasContext: context,
        viewport: viewport,
      };

      await page.render(renderContext).promise;
      renderAnnotations();
    };

    renderPage();
  }, [pdfDoc, currentPage, scale]);

  // Render annotations on overlay canvas
  const renderAnnotations = useCallback(() => {
    const overlay = overlayRef.current;
    if (!overlay) return;

    const ctx = overlay.getContext('2d');
    if (!ctx) return;

    ctx.clearRect(0, 0, overlay.width, overlay.height);

    const pageAnnotations = annotations.filter((a) => a.page === currentPage);

    pageAnnotations.forEach((annotation) => {
      ctx.fillStyle = annotation.color || '#000000';
      ctx.strokeStyle = annotation.color || '#000000';

      switch (annotation.type) {
        case 'text':
          ctx.font = `${annotation.fontSize || 16}px Arial`;
          ctx.fillText(annotation.content || '', annotation.x, annotation.y);
          break;

        case 'rectangle':
          ctx.strokeRect(
            annotation.x,
            annotation.y,
            annotation.width || 100,
            annotation.height || 50
          );
          break;

        case 'circle':
          ctx.beginPath();
          ctx.arc(
            annotation.x + (annotation.width || 50) / 2,
            annotation.y + (annotation.height || 50) / 2,
            Math.min(annotation.width || 50, annotation.height || 50) / 2,
            0,
            2 * Math.PI
          );
          ctx.stroke();
          break;

        case 'freehand':
          if (annotation.points && annotation.points.length > 0) {
            ctx.beginPath();
            ctx.moveTo(annotation.points[0].x, annotation.points[0].y);
            annotation.points.forEach((point) => {
              ctx.lineTo(point.x, point.y);
            });
            ctx.stroke();
          }
          break;
      }
    });
  }, [annotations, currentPage]);

  useEffect(() => {
    renderAnnotations();
  }, [renderAnnotations]);

  const handleCanvasClick = (e: React.MouseEvent<HTMLCanvasElement>) => {
    const canvas = overlayRef.current;
    if (!canvas) return;

    const rect = canvas.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;

    if (selectedTool === 'text') {
      setTextPosition({ x, y });
      setShowTextInput(true);
    } else if (selectedTool === 'rectangle') {
      addAnnotation({
        id: Date.now().toString(),
        type: 'rectangle',
        page: currentPage,
        x,
        y,
        width: 100,
        height: 50,
        color: currentColor,
      });
    } else if (selectedTool === 'circle') {
      addAnnotation({
        id: Date.now().toString(),
        type: 'circle',
        page: currentPage,
        x,
        y,
        width: 50,
        height: 50,
        color: currentColor,
      });
    }
  };

  const handleMouseDown = (e: React.MouseEvent<HTMLCanvasElement>) => {
    if (selectedTool !== 'freehand') return;

    const canvas = overlayRef.current;
    if (!canvas) return;

    const rect = canvas.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;

    setIsDrawing(true);
    setCurrentPath([{ x, y }]);
  };

  const handleMouseMove = (e: React.MouseEvent<HTMLCanvasElement>) => {
    if (!isDrawing || selectedTool !== 'freehand') return;

    const canvas = overlayRef.current;
    if (!canvas) return;

    const rect = canvas.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;

    setCurrentPath((prev) => [...prev, { x, y }]);

    // Draw current path
    const ctx = canvas.getContext('2d');
    if (ctx && currentPath.length > 0) {
      ctx.strokeStyle = currentColor;
      ctx.beginPath();
      ctx.moveTo(currentPath[currentPath.length - 1].x, currentPath[currentPath.length - 1].y);
      ctx.lineTo(x, y);
      ctx.stroke();
    }
  };

  const handleMouseUp = () => {
    if (!isDrawing || selectedTool !== 'freehand') return;

    if (currentPath.length > 1) {
      addAnnotation({
        id: Date.now().toString(),
        type: 'freehand',
        page: currentPage,
        x: 0,
        y: 0,
        color: currentColor,
        points: currentPath,
      });
    }

    setIsDrawing(false);
    setCurrentPath([]);
  };

  const addAnnotation = (annotation: Annotation) => {
    setAnnotations((prev) => [...prev, annotation]);
  };

  const handleAddText = () => {
    if (!textInput.trim()) return;

    addAnnotation({
      id: Date.now().toString(),
      type: 'text',
      page: currentPage,
      x: textPosition.x,
      y: textPosition.y,
      content: textInput,
      color: currentColor,
      fontSize,
    });

    setTextInput('');
    setShowTextInput(false);
  };

  const handleProcess = async () => {
    if (files.length === 0) return;

    // Convert annotations to the format expected by the API
    const annotationsData = annotations.map((a) => ({
      type: a.type,
      page: a.page,
      x: a.x,
      y: a.y,
      width: a.width,
      height: a.height,
      content: a.content,
      color: a.color,
      fontSize: a.fontSize,
      points: a.points,
    }));

    const response = await api.editPdf(files[0].id, annotationsData);
    if (response.success && response.data) {
      setJobId(response.data.jobId);
    }
  };

  const handleReset = () => {
    clearFiles();
    setJobId(null);
    resetJob();
    setPdfDoc(null);
    setAnnotations([]);
    setCurrentPage(1);
    setTotalPages(0);
    setScale(1.0);
  };

  const clearAnnotations = () => {
    setAnnotations([]);
    renderAnnotations();
  };

  const isProcessing = isUploading || isPolling;
  const showResult = job?.status === 'completed' && job.downloadUrl;
  const showEditor = files.length > 0 && pdfDoc && !showResult;

  const tools = [
    { id: 'select', icon: Edit3, label: 'Selecionar' },
    { id: 'text', icon: Type, label: 'Texto' },
    { id: 'rectangle', icon: Square, label: 'Retângulo' },
    { id: 'circle', icon: Circle, label: 'Círculo' },
    { id: 'freehand', icon: Edit3, label: 'Desenho livre' },
  ];

  return (
    <ToolPageLayout
      title="Editar PDF"
      description="Adicione texto, formas e anotações aos seus PDFs"
      icon={<Edit3 className="w-8 h-8" />}
    >
      {!showResult ? (
        <>
          {!showEditor ? (
            <FileUploader
              accept={{ 'application/pdf': ['.pdf'] }}
              maxFiles={1}
              maxSize={100 * 1024 * 1024}
              onFilesSelected={handleFilesSelected}
              disabled={isProcessing}
            />
          ) : (
            <div className="space-y-4">
              {/* Toolbar */}
              <div className="flex flex-wrap items-center gap-4 p-4 bg-gray-50 rounded-lg border">
                {/* Tool selection */}
                <div className="flex items-center gap-2">
                  {tools.map((tool) => (
                    <Button
                      key={tool.id}
                      variant={selectedTool === tool.id ? 'default' : 'outline'}
                      size="sm"
                      onClick={() => setSelectedTool(tool.id as typeof selectedTool)}
                      title={tool.label}
                    >
                      <tool.icon className="w-4 h-4" />
                    </Button>
                  ))}
                </div>

                <div className="h-6 w-px bg-gray-300" />

                {/* Color picker */}
                <div className="flex items-center gap-2">
                  <Label htmlFor="color" className="text-sm">Cor:</Label>
                  <input
                    type="color"
                    id="color"
                    value={currentColor}
                    onChange={(e) => setCurrentColor(e.target.value)}
                    className="w-8 h-8 rounded cursor-pointer"
                  />
                </div>

                {/* Font size */}
                {selectedTool === 'text' && (
                  <div className="flex items-center gap-2">
                    <Label htmlFor="fontSize" className="text-sm">Tamanho:</Label>
                    <Input
                      type="number"
                      id="fontSize"
                      value={fontSize}
                      onChange={(e) => setFontSize(parseInt(e.target.value) || 16)}
                      className="w-16 h-8"
                      min={8}
                      max={72}
                    />
                  </div>
                )}

                <div className="h-6 w-px bg-gray-300" />

                {/* Zoom controls */}
                <div className="flex items-center gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setScale((s) => Math.max(0.5, s - 0.25))}
                  >
                    <ZoomOut className="w-4 h-4" />
                  </Button>
                  <span className="text-sm w-12 text-center">{Math.round(scale * 100)}%</span>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setScale((s) => Math.min(2, s + 0.25))}
                  >
                    <ZoomIn className="w-4 h-4" />
                  </Button>
                </div>

                <div className="h-6 w-px bg-gray-300" />

                {/* Clear annotations */}
                <Button
                  variant="outline"
                  size="sm"
                  onClick={clearAnnotations}
                  className="text-red-600 hover:text-red-700"
                >
                  <Trash2 className="w-4 h-4 mr-1" />
                  Limpar
                </Button>
              </div>

              {/* Canvas container */}
              <div className="relative border rounded-lg overflow-auto bg-gray-100 max-h-[600px]">
                <div className="relative inline-block">
                  <canvas ref={canvasRef} className="block" />
                  <canvas
                    ref={overlayRef}
                    className="absolute top-0 left-0 cursor-crosshair"
                    onClick={handleCanvasClick}
                    onMouseDown={handleMouseDown}
                    onMouseMove={handleMouseMove}
                    onMouseUp={handleMouseUp}
                    onMouseLeave={handleMouseUp}
                  />
                </div>

                {/* Text input overlay */}
                {showTextInput && (
                  <div
                    className="absolute bg-white shadow-lg rounded p-2 z-10"
                    style={{ left: textPosition.x, top: textPosition.y }}
                  >
                    <Input
                      autoFocus
                      value={textInput}
                      onChange={(e) => setTextInput(e.target.value)}
                      onKeyDown={(e) => e.key === 'Enter' && handleAddText()}
                      placeholder="Digite o texto..."
                      className="w-48"
                    />
                    <div className="flex gap-2 mt-2">
                      <Button size="sm" onClick={handleAddText}>
                        Adicionar
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => setShowTextInput(false)}
                      >
                        Cancelar
                      </Button>
                    </div>
                  </div>
                )}
              </div>

              {/* Page navigation */}
              <div className="flex items-center justify-center gap-4">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={currentPage <= 1}
                  onClick={() => setCurrentPage((p) => p - 1)}
                >
                  <ChevronLeft className="w-4 h-4" />
                </Button>
                <span className="text-sm">
                  Página {currentPage} de {totalPages}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={currentPage >= totalPages}
                  onClick={() => setCurrentPage((p) => p + 1)}
                >
                  <ChevronRight className="w-4 h-4" />
                </Button>
              </div>

              {/* Annotations summary */}
              {annotations.length > 0 && (
                <div className="p-4 bg-blue-50 border border-blue-200 rounded-lg">
                  <p className="text-sm text-blue-800">
                    <strong>{annotations.length}</strong> anotação(ões) adicionada(s).
                    Clique em &quot;Aplicar Edições&quot; para salvar as alterações.
                  </p>
                </div>
              )}
            </div>
          )}

          {job && <ProgressIndicator job={job} />}

          {showEditor && (
            <ProcessButton
              onClick={handleProcess}
              disabled={annotations.length === 0}
              loading={isProcessing}
              label="Aplicar Edições"
              loadingLabel="Processando..."
            />
          )}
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
