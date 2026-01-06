'use client';

import { useEffect, useCallback } from 'react';
import { useUserStore } from '@/store';
import { api, User } from '@/lib/api';

interface UseAuthReturn {
  user: User | null;
  isLoading: boolean;
  isAuthenticated: boolean;
  login: (email: string, password: string) => Promise<{ success: boolean; error?: string }>;
  register: (email: string, password: string, name: string) => Promise<{ success: boolean; error?: string }>;
  logout: () => Promise<void>;
  refreshUser: () => Promise<void>;
}

export function useAuth(): UseAuthReturn {
  const { user, isLoading, setUser, setLoading, logout: clearUser } = useUserStore();

  const refreshUser = useCallback(async () => {
    setLoading(true);
    try {
      const response = await api.getCurrentUser();
      if (response.success && response.data) {
        setUser(response.data);
      } else {
        setUser(null);
      }
    } catch {
      setUser(null);
    } finally {
      setLoading(false);
    }
  }, [setUser, setLoading]);

  const login = useCallback(async (email: string, password: string) => {
    setLoading(true);
    try {
      const response = await api.login(email, password);
      if (response.success && response.data) {
        api.setAccessToken(response.data.accessToken);
        setUser(response.data.user);
        return { success: true };
      } else {
        return {
          success: false,
          error: response.error?.message || 'Erro ao fazer login'
        };
      }
    } catch {
      return { success: false, error: 'Erro de conexão' };
    } finally {
      setLoading(false);
    }
  }, [setUser, setLoading]);

  const register = useCallback(async (email: string, password: string, name: string) => {
    setLoading(true);
    try {
      const response = await api.register(email, password, name);
      if (response.success && response.data) {
        api.setAccessToken(response.data.accessToken);
        setUser(response.data.user);
        return { success: true };
      } else {
        return {
          success: false,
          error: response.error?.message || 'Erro ao criar conta'
        };
      }
    } catch {
      return { success: false, error: 'Erro de conexão' };
    } finally {
      setLoading(false);
    }
  }, [setUser, setLoading]);

  const logout = useCallback(async () => {
    try {
      await api.logout();
    } catch {
      // Ignore logout errors
    } finally {
      api.setAccessToken(null);
      clearUser();
    }
  }, [clearUser]);

  // Try to refresh token and get user on mount
  useEffect(() => {
    const initAuth = async () => {
      setLoading(true);
      try {
        // Try to refresh token first
        const refreshResponse = await api.refreshToken();
        if (refreshResponse.success && refreshResponse.data) {
          api.setAccessToken(refreshResponse.data.accessToken);
          // Then get user
          const userResponse = await api.getCurrentUser();
          if (userResponse.success && userResponse.data) {
            setUser(userResponse.data);
          }
        }
      } catch {
        // Not logged in
      } finally {
        setLoading(false);
      }
    };

    initAuth();
  }, [setUser, setLoading]);

  return {
    user,
    isLoading,
    isAuthenticated: !!user,
    login,
    register,
    logout,
    refreshUser,
  };
}
