// hooks/usePlan.ts
// Helper para obter o plano do usuário atual

import { useUserStore } from '@/store';
import type { UserPlan } from '@/lib/types/merge.types';

/**
 * Hook para obter o plano do usuário atual
 */
export function usePlan(): UserPlan {
  const { user } = useUserStore();
  return user?.isPremium ? 'premium' : 'free';
}

/**
 * Helper para obter o plano fora de componentes React
 */
export function getUserPlan(): UserPlan {
  const { user } = useUserStore.getState();
  return user?.isPremium ? 'premium' : 'free';
}
