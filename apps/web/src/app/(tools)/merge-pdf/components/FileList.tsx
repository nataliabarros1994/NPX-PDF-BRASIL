// app/merge-pdf/components/FileList.tsx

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
  SortableContext,
  sortableKeyboardCoordinates,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { useMergePdf } from '@/lib/stores/useMergePdf';
import { FileItem } from './FileItem';

export function FileList() {
  const { files, removeFile, reorderFiles } = useMergePdf();

  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  const fileIds = useMemo(
    () => files.map((_, index) => `file-${index}`),
    [files]
  );

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;

    if (over && active.id !== over.id) {
      const oldIndex = parseInt(String(active.id).replace('file-', ''));
      const newIndex = parseInt(String(over.id).replace('file-', ''));
      reorderFiles(oldIndex, newIndex);
    }
  };

  if (files.length === 0) {
    return null;
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-3">
        <h3 className="font-medium">
          {files.length} arquivo{files.length > 1 ? 's' : ''} selecionado
          {files.length > 1 ? 's' : ''}
        </h3>
        {files.length > 1 && (
          <p className="text-sm text-muted-foreground">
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
              <FileItem
                key={`file-${index}`}
                file={file}
                index={index}
                onRemove={removeFile}
                showHandle={files.length > 1}
              />
            ))}
          </div>
        </SortableContext>
      </DndContext>
    </div>
  );
}
