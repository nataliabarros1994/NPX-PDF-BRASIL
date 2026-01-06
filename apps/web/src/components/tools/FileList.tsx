'use client';

import { useMemo } from 'react';
import {
  DndContext,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  DragEndEvent,
} from '@dnd-kit/core';
import {
  arrayMove,
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { FileText, GripVertical, X, Loader2 } from 'lucide-react';
import { PDFFile } from '@/types';

interface FileListProps {
  files: PDFFile[];
  onRemove: (id: string) => void;
  onReorder: (files: PDFFile[]) => void;
  showReorder?: boolean;
}

interface SortableFileItemProps {
  file: PDFFile;
  index: number;
  onRemove: (id: string) => void;
  showHandle: boolean;
}

function SortableFileItem({ file, index, onRemove, showHandle }: SortableFileItemProps) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: file.id });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  };

  const formatFileSize = (bytes: number) => {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
  };

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={`
        flex items-center gap-3 p-3 bg-white border rounded-lg
        ${isDragging ? 'shadow-lg border-blue-300 z-10' : 'shadow-sm'}
        ${file.status === 'error' ? 'border-red-300 bg-red-50' : ''}
      `}
    >
      {/* Drag handle */}
      {showHandle && (
        <button
          {...attributes}
          {...listeners}
          className="p-1 text-gray-400 hover:text-gray-600 cursor-grab active:cursor-grabbing"
        >
          <GripVertical className="w-5 h-5" />
        </button>
      )}

      {/* Order number */}
      <div className="flex-shrink-0 w-7 h-7 rounded-full bg-blue-100 flex items-center justify-center">
        <span className="text-sm font-semibold text-blue-600">
          {index + 1}
        </span>
      </div>

      {/* File icon */}
      <div className="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center flex-shrink-0">
        {file.status === 'uploading' ? (
          <Loader2 className="w-5 h-5 text-blue-600 animate-spin" />
        ) : (
          <FileText className="w-5 h-5 text-blue-600" />
        )}
      </div>

      {/* File info */}
      <div className="flex-1 min-w-0">
        <p className="font-medium text-gray-900 truncate">{file.name}</p>
        <div className="flex items-center gap-2 text-sm text-gray-500">
          <span>{formatFileSize(file.size)}</span>
          {file.pageCount && (
            <>
              <span>•</span>
              <span>{file.pageCount} página{file.pageCount > 1 ? 's' : ''}</span>
            </>
          )}
          {file.status === 'uploading' && file.uploadProgress !== undefined && (
            <>
              <span>•</span>
              <span>{file.uploadProgress}%</span>
            </>
          )}
        </div>
        {file.errorMessage && (
          <p className="text-sm text-red-600 mt-1">{file.errorMessage}</p>
        )}
      </div>

      {/* Remove button */}
      <button
        onClick={() => onRemove(file.id)}
        className="p-2 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
        title="Remover arquivo"
      >
        <X className="w-5 h-5" />
      </button>
    </div>
  );
}

export function FileList({
  files,
  onRemove,
  onReorder,
  showReorder = true,
}: FileListProps) {
  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  const fileIds = useMemo(() => files.map(f => f.id), [files]);

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;

    if (over && active.id !== over.id) {
      const oldIndex = files.findIndex(f => f.id === active.id);
      const newIndex = files.findIndex(f => f.id === over.id);
      const newFiles = arrayMove(files, oldIndex, newIndex);
      onReorder(newFiles);
    }
  };

  if (files.length === 0) {
    return null;
  }

  return (
    <div className="mt-6">
      <div className="flex items-center justify-between mb-3">
        <h3 className="font-medium text-gray-900">
          {files.length} arquivo{files.length > 1 ? 's' : ''} selecionado{files.length > 1 ? 's' : ''}
        </h3>
        {showReorder && files.length > 1 && (
          <p className="text-sm text-gray-500">
            Arraste para reordenar
          </p>
        )}
      </div>

      <DndContext
        sensors={sensors}
        collisionDetection={closestCenter}
        onDragEnd={handleDragEnd}
      >
        <SortableContext items={fileIds} strategy={verticalListSortingStrategy}>
          <div className="space-y-2">
            {files.map((file, index) => (
              <SortableFileItem
                key={file.id}
                file={file}
                index={index}
                onRemove={onRemove}
                showHandle={showReorder && files.length > 1}
              />
            ))}
          </div>
        </SortableContext>
      </DndContext>
    </div>
  );
}
