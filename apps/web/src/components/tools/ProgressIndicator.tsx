/**
 * Progress Indicator Component
 *
 * Displays job processing status with visual feedback.
 * Shows different states: queued, processing, completed, failed.
 *
 * Features:
 * - Status-specific icons and colors
 * - Animated spinner for active states
 * - Progress bar with percentage
 * - Error message display for failed jobs
 *
 * Status colors:
 * - Queued: Yellow (waiting in queue)
 * - Processing: Blue (actively processing)
 * - Completed: Green (success)
 * - Failed: Red (error)
 *
 * @example
 * <ProgressIndicator job={currentJob} />
 */
'use client';

import { Loader2, Clock, CheckCircle, XCircle } from 'lucide-react';
import { Job } from '@/lib/api';

/**
 * Props for ProgressIndicator component
 */
interface ProgressIndicatorProps {
  /** Current job status object */
  job: Job;
}

const STATUS_CONFIG = {
  queued: {
    icon: Clock,
    label: 'Na fila...',
    color: 'text-yellow-600',
    bgColor: 'bg-yellow-100',
  },
  processing: {
    icon: Loader2,
    label: 'Processando...',
    color: 'text-blue-600',
    bgColor: 'bg-blue-100',
  },
  completed: {
    icon: CheckCircle,
    label: 'Concluído!',
    color: 'text-green-600',
    bgColor: 'bg-green-100',
  },
  failed: {
    icon: XCircle,
    label: 'Erro',
    color: 'text-red-600',
    bgColor: 'bg-red-100',
  },
};

export function ProgressIndicator({ job }: ProgressIndicatorProps) {
  const config = STATUS_CONFIG[job.status];
  const Icon = config.icon;
  const isAnimated = job.status === 'processing' || job.status === 'queued';

  return (
    <div className="mt-6">
      <div className={`p-4 rounded-xl ${config.bgColor}`}>
        <div className="flex items-center gap-3">
          <Icon
            className={`w-6 h-6 ${config.color} ${isAnimated ? 'animate-spin' : ''}`}
          />
          <div className="flex-1">
            <p className={`font-medium ${config.color}`}>{config.label}</p>
            {job.status === 'failed' && job.error && (
              <p className="text-sm text-red-500 mt-1">{job.error}</p>
            )}
          </div>
          {(job.status === 'processing' || job.status === 'queued') && (
            <span className={`text-sm font-medium ${config.color}`}>
              {job.progress}%
            </span>
          )}
        </div>

        {/* Progress bar */}
        {(job.status === 'processing' || job.status === 'queued') && (
          <div className="mt-3">
            <div className="h-2 bg-white rounded-full overflow-hidden">
              <div
                className={`h-full ${job.status === 'queued' ? 'bg-yellow-500' : 'bg-blue-500'} transition-all duration-300`}
                style={{ width: `${job.progress}%` }}
              />
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
