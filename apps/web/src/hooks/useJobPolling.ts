'use client';

import { useState, useEffect, useCallback, useRef } from 'react';
import { api, Job } from '@/lib/api';
import { useJobStore } from '@/store';

interface UseJobPollingOptions {
  interval?: number;
  onComplete?: (job: Job) => void;
  onError?: (job: Job) => void;
}

interface UseJobPollingReturn {
  job: Job | null;
  isPolling: boolean;
  error: string | null;
  startPolling: (jobId: string) => void;
  stopPolling: () => void;
  reset: () => void;
}

export function useJobPolling(
  initialJobId?: string | null,
  options: UseJobPollingOptions = {}
): UseJobPollingReturn {
  const { interval = 1000, onComplete, onError } = options;

  const [job, setJob] = useState<Job | null>(null);
  const [isPolling, setIsPolling] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const intervalRef = useRef<NodeJS.Timeout | null>(null);
  const jobIdRef = useRef<string | null>(initialJobId || null);

  const { setCurrentJob, updateCurrentJob, addToHistory } = useJobStore();

  const stopPolling = useCallback(() => {
    if (intervalRef.current) {
      clearInterval(intervalRef.current);
      intervalRef.current = null;
    }
    setIsPolling(false);
  }, []);

  const poll = useCallback(async (jobId: string) => {
    try {
      const response = await api.getJobStatus(jobId);

      if (response.success && response.data) {
        const jobData = response.data;
        setJob(jobData);
        updateCurrentJob(jobData);

        // Check if job is complete or failed
        if (jobData.status === 'completed') {
          stopPolling();
          addToHistory(jobData);
          onComplete?.(jobData);
        } else if (jobData.status === 'failed') {
          stopPolling();
          addToHistory(jobData);
          setError(jobData.error || 'Erro ao processar');
          onError?.(jobData);
        }
      } else {
        setError(response.error?.message || 'Erro ao verificar status');
        stopPolling();
      }
    } catch {
      setError('Erro de conexão');
      stopPolling();
    }
  }, [stopPolling, updateCurrentJob, addToHistory, onComplete, onError]);

  const startPolling = useCallback((jobId: string) => {
    // Stop any existing polling
    stopPolling();

    // Reset state
    setError(null);
    jobIdRef.current = jobId;
    setIsPolling(true);

    // Initial poll
    poll(jobId);

    // Set up interval
    intervalRef.current = setInterval(() => {
      if (jobIdRef.current) {
        poll(jobIdRef.current);
      }
    }, interval);
  }, [poll, stopPolling, interval]);

  const reset = useCallback(() => {
    stopPolling();
    setJob(null);
    setError(null);
    jobIdRef.current = null;
    setCurrentJob(null);
  }, [stopPolling, setCurrentJob]);

  // Start polling if initialJobId is provided
  useEffect(() => {
    if (initialJobId) {
      startPolling(initialJobId);
    }

    return () => {
      stopPolling();
    };
  }, [initialJobId, startPolling, stopPolling]);

  return {
    job,
    isPolling,
    error,
    startPolling,
    stopPolling,
    reset,
  };
}
